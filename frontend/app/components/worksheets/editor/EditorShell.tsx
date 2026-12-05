import React from "react";
import { Link } from "react-router";
import {
  DndContext,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core";
import {
  SortableContext,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable";
import { CSS } from "@dnd-kit/utilities";
import Button from "~/components/ui/Button";
import Input from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import { packs } from "~/lib/worksheets/grading/langpack";
import {
  editorChecklist,
  editorCommand,
  insertMenu,
  moveItem,
  pointTotal,
  worksheetLanguages,
  type EditorCommand,
  type EditorItem,
  type EditorSheet,
} from "~/lib/worksheets/editor";
import {
  EditorRequestError,
  useWorksheetEditorApi,
} from "~/services/worksheetEditorApi";
import { useUnsavedChangesGuard } from "~/hooks/useUnsavedChangesGuard";
import { pointLossMessage, useEditorDoc } from "./useEditorDoc";
import { attachMedia } from "~/lib/worksheets/mediaTools";
import { useWorksheetLibraryApi } from "~/services/worksheetLibraryApi";
import { ItemBody } from "../ItemBody";
import { ItemInspector } from "./ItemInspector";
import QuickEntryDialog from "./QuickEntryDialog";
import { starterLines } from "~/lib/worksheets/quickentry";
import { pendingStudents } from "~/lib/worksheets/review";
import type { StudentItem } from "~/types/worksheetStudent";

type Mode = "edit" | "preview" | "try";
type Pane = "outline" | "canvas" | "inspector";

export default function EditorShell({ worksheetId }: { worksheetId: number }) {
  const api = useWorksheetEditorApi();
  const library = useWorksheetLibraryApi();
  const editor = useEditorDoc(api, worksheetId);
  const {
    doc,
    status,
    conflict,
    error,
    setError,
    commit,
    adopt,
    patchSheet,
    patchItem: patchItemContent,
    reportError,
    run,
  } = editor;
  const [selected, setSelected] = React.useState<number | null>(null);
  const [mode, setMode] = React.useState<Mode>("edit");
  const [pane, setPane] = React.useState<Pane>("canvas");
  const [menu, setMenu] = React.useState(false);
  const [quick, setQuick] = React.useState(false);
  const [history, setHistory] = React.useState(false);
  const [revisions, setRevisions] = React.useState<
    { id: number; reason: string; savedBy?: string; savedAt: string }[]
  >([]);
  useUnsavedChangesGuard(editor.unsaved);

  // Answers waiting on the teacher: one indexed read, only once students
  // have started, and a failure just hides the count.
  const answered =
    doc?.worksheet.status === "published" && (doc?.started ?? 0) > 0;
  const [pendingReview, setPendingReview] = React.useState<number | null>(null);
  React.useEffect(() => {
    if (!answered) return;
    let live = true;
    api
      .reviewQueue(worksheetId)
      .then((queue) => live && setPendingReview(pendingStudents(queue.groups)))
      .catch(() => live && setPendingReview(null));
    return () => {
      live = false;
    };
  }, [api, worksheetId, answered]);

  function patchItem(id: number, patch: Partial<EditorItem>) {
    patchItemContent(id, patch);
    setSelected(id);
  }

  /** Insert an item after pending saves land; returns the new item. */
  async function insertItem(type: string): Promise<EditorItem | null> {
    setMenu(false);
    try {
      const item = await run(async (current) => {
        const parent = current.items.find((row) => row.id === selected);
        const parentId =
          parent?.type === "group" ? parent.id : parent?.parentId;
        const created = await api.insert(
          current.worksheet.id,
          current.worksheet.version,
          type,
          parentId,
        );
        commit((now) => ({
          ...now,
          worksheet: { ...now.worksheet, version: now.worksheet.version + 1 },
          items: [...now.items, created],
        }));
        return created;
      });
      setSelected(item.id);
      return item;
    } catch (err) {
      reportError(err);
      return null;
    }
  }

  async function insert(type: string) {
    await insertItem(type);
  }

  /** Ctrl+D: a new item carrying the selected item's content. */
  async function duplicate(source: EditorItem) {
    const copy = await insertItem(source.type);
    if (!copy) return;
    commit((now) => ({
      ...now,
      items: now.items.map((row) =>
        row.id === copy.id
          ? {
              ...row,
              config: structuredClone(source.config),
              answerKey: source.answerKey
                ? structuredClone(source.answerKey)
                : source.answerKey,
              points: source.points,
              grading: source.grading,
              gradedMarks: source.gradedMarks,
              passageId: source.passageId,
            }
          : row,
      ),
    }));
    editor.markItemDirty(copy.id);
  }

  async function reorder(parentId: number | null, itemIds: number[]) {
    try {
      await run(async (current) => {
        const version = await api.reorder(
          current.worksheet.id,
          current.worksheet.version,
          parentId,
          itemIds,
        );
        const rank = new Map(itemIds.map((id, index) => [id, index + 1]));
        commit((now) => ({
          ...now,
          worksheet: { ...now.worksheet, version: version.version },
          items: now.items.map((row) =>
            rank.has(row.id)
              ? { ...row, position: rank.get(row.id) ?? row.position }
              : row,
          ),
        }));
      });
    } catch (err) {
      reportError(err);
    }
  }

  async function onCommand(command: EditorCommand) {
    if (!doc) return;
    if (command === "insert") setMenu(true);
    if (command === "same" && selected != null) {
      const item = doc.items.find((row) => row.id === selected);
      if (item) await insert(item.type);
    }
    if (command === "duplicate" && selected != null) {
      const item = doc.items.find((row) => row.id === selected);
      if (item) await duplicate(item);
    }
    if (command === "undo") editor.undo();
    if ((command === "up" || command === "down") && selected != null) {
      const item = doc.items.find((row) => row.id === selected);
      if (!item) return;
      const siblings = doc.items
        .filter((row) => (row.parentId ?? null) === (item.parentId ?? null))
        .sort((a, b) => a.position - b.position)
        .map((row) => row.id);
      const next = moveItem(siblings, selected, command === "up" ? -1 : 1);
      if (next) await reorder(item.parentId ?? null, next);
    }
  }

  React.useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const command = editorCommand(event);
      if (!command) return;
      event.preventDefault();
      void onCommand(command);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  if (!doc) {
    return (
      <p className="p-4 text-sm text-slate-600">
        {error ?? "Loading worksheet"}
      </p>
    );
  }

  const top = doc.items
    .filter((row) => row.parentId == null)
    .sort((a, b) => a.position - b.position);
  const selectedItem = doc.items.find((row) => row.id === selected) ?? null;
  const live = editorChecklist(doc.worksheet, doc.items, doc.checklist);
  const editing = mode === "edit";

  return (
    <div className="flex min-h-[70vh] flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <h1 className="text-lg font-semibold">
          {doc.worksheet.code} {doc.worksheet.title}
        </h1>
        <span className="text-sm text-slate-500">{status}</span>
        <span className="text-sm text-slate-500">
          {pointTotal(doc.items)} pts
        </span>
        {doc.worksheet.status === "published" && doc.started > 0 && (
          <span className="text-sm text-amber-800">
            {doc.started} students have started this worksheet
          </span>
        )}
        <Button
          type="button"
          size="sm"
          variant={mode === "preview" ? "primary" : "outline"}
          onClick={() => setMode(mode === "preview" ? "edit" : "preview")}
        >
          Preview as student
        </Button>
        <Button
          type="button"
          size="sm"
          variant={mode === "try" ? "primary" : "outline"}
          onClick={() => setMode(mode === "try" ? "edit" : "try")}
        >
          Try it
        </Button>
        <Button
          type="button"
          size="sm"
          variant="secondary"
          onClick={() => void openHistory()}
        >
          History
        </Button>
        <Button type="button" size="sm" onClick={() => void publish()}>
          Publish
        </Button>
        <Link
          className="text-sm text-primary-700 underline"
          to={`/admin/worksheets/${worksheetId}/review`}
        >
          Review answers
          {pendingReview ? ` (${pendingReview} waiting)` : ""}
        </Link>
        {editing && (
          <Button
            type="button"
            size="sm"
            variant="secondary"
            onClick={() => setQuick(true)}
          >
            Quick entry
          </Button>
        )}
        {editing && selectedItem && (
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => void saveItemTemplate(selectedItem)}
          >
            Save item template
          </Button>
        )}
        {editing && (
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => void copyThisSheet()}
          >
            Copy worksheet
          </Button>
        )}
      </div>
      {conflict && (
        <div className="flex flex-wrap items-center gap-2 rounded-md border border-amber-300 bg-amber-50 p-3 text-sm">
          <span>{conflict}</span>
          <Button
            type="button"
            size="sm"
            variant="secondary"
            onClick={() => void editor.load().catch(reportError)}
          >
            Reload
          </Button>
          <Button
            type="button"
            size="sm"
            onClick={() => void editor.keepMine()}
          >
            Keep mine
          </Button>
        </div>
      )}
      {editor.pointLoss && (
        <div
          role="alert"
          className="flex flex-wrap items-center gap-2 rounded-md border border-amber-300 bg-amber-50 p-3 text-sm"
        >
          <span>
            {pointLossMessage(editor.pointLoss.losses)} Students who already
            answered would be regraded lower.
          </span>
          <Button
            type="button"
            size="sm"
            onClick={() => void editor.confirmPointLoss()}
          >
            Save and regrade
          </Button>
          <Button
            type="button"
            size="sm"
            variant="secondary"
            onClick={() => void editor.load().catch(reportError)}
          >
            Discard my change
          </Button>
        </div>
      )}
      {error && <p className="text-sm text-rose-700">{error}</p>}
      <div className="flex gap-2 md:hidden">
        {(["outline", "canvas", "inspector"] as Pane[]).map((name) => (
          <Button
            key={name}
            type="button"
            size="sm"
            variant={pane === name ? "primary" : "ghost"}
            onClick={() => setPane(name)}
          >
            {name}
          </Button>
        ))}
      </div>
      <div className="grid flex-1 gap-3 md:grid-cols-[16rem_1fr_18rem]">
        <section className={pane === "outline" ? "block" : "hidden md:block"}>
          <Outline
            items={top}
            all={doc.items}
            selected={selected}
            onSelect={(id) => {
              setSelected(id);
              setPane("inspector");
            }}
            onDrag={(ids) => void reorder(null, ids)}
          />
          {editing && (
            <Button
              type="button"
              size="sm"
              variant="secondary"
              onClick={() => setMenu(true)}
            >
              Insert
            </Button>
          )}
        </section>
        <section className={pane === "canvas" ? "block" : "hidden md:block"}>
          <div className="flex flex-col gap-3">
            {top.map((item) => (
              <div
                key={item.id}
                className={
                  selected === item.id
                    ? "rounded-md ring-2 ring-primary-400"
                    : ""
                }
                onClick={() => editing && setSelected(item.id)}
                onDragOver={(event) => {
                  if (editing && event.dataTransfer.types.includes("Files")) {
                    event.preventDefault();
                  }
                }}
                onDrop={(event) => {
                  const file = event.dataTransfer.files[0];
                  if (!editing || !file) return;
                  event.preventDefault();
                  void dropFile(item, file);
                }}
              >
                <ItemBody
                  item={asStudent(item)}
                  languageCode={doc.worksheet.languageCode}
                  value={{}}
                  onChange={() => undefined}
                  locked={mode !== "try"}
                  passages={[]}
                  childItems={doc.items
                    .filter((row) => row.parentId === item.id)
                    .map((row) => asStudent(row))}
                  renderChild={(child) => (
                    <ItemBody
                      item={child}
                      languageCode={doc.worksheet.languageCode}
                      value={{}}
                      onChange={() => undefined}
                      locked={mode !== "try"}
                      passages={[]}
                    />
                  )}
                />
              </div>
            ))}
          </div>
        </section>
        <section className={pane === "inspector" ? "block" : "hidden md:block"}>
          {editing &&
            (selectedItem ? (
              <ItemInspector
                item={selectedItem}
                sheet={doc.worksheet}
                onChange={(patch) => patchItem(selectedItem.id, patch)}
                onDelete={() => void remove(selectedItem.id)}
              />
            ) : (
              <SheetInspector
                sheet={doc.worksheet}
                started={doc.started}
                onChange={patchSheet}
              />
            ))}
          <ChecklistView errors={live.errors} warnings={live.warnings} />
        </section>
      </div>
      {quick && (
        <QuickEntryDialog
          onClose={() => setQuick(false)}
          onConfirm={async (text) => {
            const next = await run((current) =>
              api.quickEntry(
                current.worksheet.id,
                current.worksheet.version,
                text,
              ),
            );
            adopt(next);
          }}
        />
      )}
      {menu && (
        <div
          className="fixed inset-0 z-20 flex items-start justify-center bg-black/20 p-8"
          onClick={() => setMenu(false)}
        >
          <div
            className="w-full max-w-sm rounded-lg bg-white p-3 shadow"
            onClick={(event) => event.stopPropagation()}
          >
            {insertMenu.map((entry) => (
              <Button
                key={entry.type}
                type="button"
                variant="ghost"
                className="w-full justify-start"
                onClick={() => void insert(entry.type)}
              >
                {entry.label}
              </Button>
            ))}
            {doc.worksheet.languageCode === "he" && (
              <p className="px-3 pt-2 text-xs font-medium text-slate-500">
                Hebrew starters
              </p>
            )}
            {(doc.worksheet.languageCode === "he" ? starterLines : []).map(
              (starter) => (
                <Button
                  key={starter.label}
                  type="button"
                  variant="ghost"
                  className="w-full justify-start"
                  onClick={() => void pasteStarter(starter.text)}
                >
                  {starter.label}
                </Button>
              ),
            )}
          </div>
        </div>
      )}
      {history && (
        <div className="fixed inset-y-0 right-0 z-20 w-80 overflow-auto border-l border-slate-200 bg-white p-4 shadow">
          <div className="mb-3 flex items-center justify-between">
            <span className="font-medium">History</span>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={() => setHistory(false)}
            >
              Close
            </Button>
          </div>
          <ul className="flex flex-col gap-2 text-sm">
            {revisions.map((rev) => (
              <li
                key={rev.id}
                className="flex items-center justify-between gap-2"
              >
                <span>
                  {rev.reason} {new Date(rev.savedAt).toLocaleString()}
                </span>
                <Button
                  type="button"
                  size="sm"
                  variant="secondary"
                  onClick={() => void restore(rev.id)}
                >
                  Restore
                </Button>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );

  async function openHistory() {
    if (!doc) return;
    try {
      const page = await api.revisions(doc.worksheet.id);
      setRevisions(page.revisions);
      setHistory(true);
    } catch (err) {
      reportError(err);
    }
  }

  async function restore(id: number, confirmPointLoss = false) {
    try {
      const next = await run((current) =>
        api.restore(
          current.worksheet.id,
          id,
          current.worksheet.version,
          confirmPointLoss,
        ),
      );
      adopt(next);
      setHistory(false);
    } catch (err) {
      if (
        err instanceof EditorRequestError &&
        err.pointLoss &&
        !confirmPointLoss &&
        window.confirm(
          `${pointLossMessage(err.pointLoss)} Restore this version anyway?`,
        )
      ) {
        await restore(id, true);
        return;
      }
      reportError(err);
    }
  }

  async function pasteStarter(text: string) {
    setMenu(false);
    try {
      const next = await run((current) =>
        api.quickEntry(current.worksheet.id, current.worksheet.version, text),
      );
      adopt(next);
    } catch (err) {
      reportError(err);
    }
  }

  async function copyThisSheet() {
    if (!doc) return;
    const code = window.prompt("Code for the copy");
    if (!code?.trim()) return;
    try {
      const copied = await run((current) =>
        api.copySheet(
          current.worksheet.id,
          code.trim(),
          current.worksheet.courseId,
        ),
      );
      window.location.assign(`/admin/worksheets/${copied.id}`);
    } catch (err) {
      reportError(err);
    }
  }

  async function saveItemTemplate(item: EditorItem) {
    if (!doc) return;
    const name = window.prompt("Template name");
    if (!name?.trim()) return;
    try {
      await api.saveTemplate(doc.worksheet.courseId, name.trim(), {
        type: item.type,
        points: item.points,
        grading: item.grading,
        config: item.config,
        answerKey: item.answerKey ?? null,
      });
    } catch (err) {
      reportError(err);
    }
  }

  async function publish() {
    try {
      const next = await run((current) =>
        api.publish(current.worksheet.id, current.worksheet.version),
      );
      adopt(next);
      setError(null);
    } catch (err) {
      if (err instanceof EditorRequestError && err.checklist) {
        const checklist = err.checklist;
        // Keep the server's checklist so its server-only checks show below.
        commit((now) => ({ ...now, checklist }));
        setError(checklist.errors.map((issue) => issue.message).join("; "));
        return;
      }
      reportError(err);
    }
  }

  async function dropFile(item: EditorItem, file: File) {
    if (!doc) return;
    setSelected(item.id);
    try {
      const saved = await library.uploadFile(doc.worksheet.courseId, file);
      const latest =
        editor.latest()?.items.find((row) => row.id === item.id) ?? item;
      patchItem(item.id, {
        config: attachMedia(latest.type, latest.config, {
          id: saved.id,
          kind: saved.kind,
          name: saved.name,
          url: saved.url,
        }),
      });
    } catch (err) {
      reportError(err);
    }
  }

  async function remove(id: number) {
    try {
      await run(async (current) => {
        const result = await api.removeItem(
          current.worksheet.id,
          id,
          current.worksheet.version,
        );
        commit((now) => ({
          ...now,
          worksheet: { ...now.worksheet, version: result.version },
          items: now.items.filter(
            (row) => row.id !== id && row.parentId !== id,
          ),
        }));
      });
      setSelected(null);
    } catch (err) {
      reportError(err);
    }
  }
}

function asStudent(item: EditorItem): StudentItem {
  return {
    id: item.id,
    worksheetId: 0,
    parentId: item.parentId ?? undefined,
    position: item.position,
    type: item.type,
    schemaVersion: 1,
    config: item.config,
    points: item.points,
    grading: item.grading,
    gradedMarks: item.gradedMarks ?? [],
    passageId: item.passageId ?? undefined,
  };
}

function Outline({
  items,
  all,
  selected,
  onSelect,
  onDrag,
}: {
  items: EditorItem[];
  all: EditorItem[];
  selected: number | null;
  onSelect: (id: number) => void;
  onDrag: (ids: number[]) => void;
}) {
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 6 } }),
  );
  const ids = items.map((item) => item.id);
  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      onDragEnd={(event: DragEndEvent) => {
        const over = event.over?.id;
        if (over == null || event.active.id === over) return;
        const next = ids.slice();
        const from = next.indexOf(Number(event.active.id));
        const to = next.indexOf(Number(over));
        if (from < 0 || to < 0) return;
        next.splice(from, 1);
        next.splice(to, 0, Number(event.active.id));
        onDrag(next);
      }}
    >
      <SortableContext items={ids} strategy={verticalListSortingStrategy}>
        <ul className="mb-2 flex flex-col gap-1">
          {items.map((item) => (
            <OutlineRow
              key={item.id}
              item={item}
              selected={selected === item.id}
              onSelect={onSelect}
            >
              {all
                .filter((row) => row.parentId === item.id)
                .sort((a, b) => a.position - b.position)
                .map((child) => (
                  <button
                    key={child.id}
                    type="button"
                    data-outline-item={String(child.id)}
                    className="block w-full truncate ps-4 text-left text-xs text-slate-600"
                    onClick={(event) => {
                      event.stopPropagation();
                      onSelect(child.id);
                    }}
                  >
                    {child.type} · {child.points}
                  </button>
                ))}
            </OutlineRow>
          ))}
        </ul>
      </SortableContext>
    </DndContext>
  );
}

function OutlineRow({
  item,
  selected,
  onSelect,
  children,
}: {
  item: EditorItem;
  selected: boolean;
  onSelect: (id: number) => void;
  children?: React.ReactNode;
}) {
  const { attributes, listeners, setNodeRef, transform, transition } =
    useSortable({ id: item.id });
  return (
    <li
      ref={setNodeRef}
      style={{ transform: CSS.Transform.toString(transform), transition }}
      className={selected ? "rounded-md bg-slate-100" : ""}
    >
      <button
        type="button"
        data-outline-item={String(item.id)}
        className="flex w-full items-center justify-between gap-2 px-2 py-1 text-left text-sm"
        onClick={() => onSelect(item.id)}
        {...attributes}
        {...listeners}
      >
        <span>{item.type}</span>
        <span>{item.points}</span>
      </button>
      {children}
    </li>
  );
}

function SheetInspector({
  sheet,
  started,
  onChange,
}: {
  sheet: EditorSheet;
  started: number;
  onChange: (patch: Partial<EditorSheet>) => void;
}) {
  const settings = sheet.settings ?? {};
  const marks = packs[sheet.languageCode]?.markCategories ?? [];
  const graded = Array.isArray(settings.graded_marks)
    ? (settings.graded_marks as string[])
    : [];
  return (
    <div className="flex flex-col gap-3 text-sm">
      <div>
        <Label htmlFor="sheet-title">Title</Label>
        <Input
          id="sheet-title"
          value={sheet.title ?? ""}
          onChange={(event) => onChange({ title: event.target.value })}
        />
      </div>
      <div>
        <Label htmlFor="sheet-language">Language</Label>
        <select
          id="sheet-language"
          className="w-full rounded-md border border-slate-300 px-2 py-1"
          value={sheet.languageCode}
          disabled={started > 0}
          onChange={(event) =>
            onChange({
              languageCode: event.target.value,
              // Mark categories belong to one language.
              settings: { ...settings, graded_marks: [] },
            })
          }
        >
          {worksheetLanguages.map((row) => (
            <option key={row.code} value={row.code}>
              {row.label}
            </option>
          ))}
        </select>
        {started > 0 && (
          <p className="mt-1 text-xs text-slate-600">
            Students have answers, so the language is fixed.
          </p>
        )}
      </div>
      <div>
        <Label htmlFor="sheet-feedback">Feedback</Label>
        <select
          id="sheet-feedback"
          className="w-full rounded-md border border-slate-300 px-2 py-1"
          value={String(settings.feedback ?? "per_item")}
          onChange={(event) =>
            onChange({
              settings: { ...settings, feedback: event.target.value },
            })
          }
        >
          <option value="per_item">Per item</option>
          <option value="on_submit">On submit</option>
        </select>
      </div>
      <div>
        <Label htmlFor="sheet-checks">Checks per item</Label>
        <Input
          id="sheet-checks"
          type="number"
          value={Number(settings.checks_per_item ?? 1)}
          onChange={(event) =>
            onChange({
              settings: {
                ...settings,
                checks_per_item: Number(event.target.value),
              },
            })
          }
        />
      </div>
      <div>
        <Label htmlFor="sheet-points">Expected points</Label>
        <Input
          id="sheet-points"
          type="number"
          value={sheet.expectedPoints ?? 0}
          onChange={(event) =>
            onChange({ expectedPoints: Number(event.target.value) })
          }
        />
      </div>
      <fieldset className="flex flex-col gap-1">
        <legend className="text-sm font-medium">Graded marks</legend>
        {marks.map((mark) => (
          <label key={mark} className="flex items-center gap-2">
            <input
              type="checkbox"
              checked={graded.includes(mark)}
              onChange={(event) => {
                const next = event.target.checked
                  ? [...graded, mark]
                  : graded.filter((row) => row !== mark);
                onChange({ settings: { ...settings, graded_marks: next } });
              }}
            />
            {mark}
          </label>
        ))}
      </fieldset>
    </div>
  );
}

function ChecklistView({
  errors,
  warnings,
}: {
  errors: { message: string }[];
  warnings: { message: string }[];
}) {
  if (errors.length === 0 && warnings.length === 0) return null;
  return (
    <ul className="mt-4 flex flex-col gap-1 text-sm">
      {errors.map((issue, index) => (
        <li key={`e${index}`} className="text-rose-700">
          {issue.message}
        </li>
      ))}
      {warnings.map((issue, index) => (
        <li key={`w${index}`} className="text-amber-800">
          {issue.message}
        </li>
      ))}
    </ul>
  );
}

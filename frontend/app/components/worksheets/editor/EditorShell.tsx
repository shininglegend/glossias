import { cn } from "~/lib/cn";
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
  itemTitle,
  moveItem,
  pointTotal,
  worksheetLanguages,
  type EditorCommand,
  type EditorIssue,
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
import { FieldIssues, type FieldIssueSet } from "./FieldIssues";
import { ItemInspector } from "./ItemInspector";
import { PublishButton } from "./PublishButton";
import { IssueSummary } from "./IssueSummary";
import QuickEntryDialog from "./QuickEntryDialog";
import { SheetTitle } from "./SheetTitle";
import { starterLines } from "~/lib/worksheets/quickentry";
import { pendingStudents } from "~/lib/worksheets/review";
import type { StudentItem } from "~/types/worksheetStudent";

type Mode = "edit" | "preview" | "try";
type Pane = "outline" | "editor";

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
  // The worksheet's own settings, opened from the top of the outline.
  const [sheetView, setSheetView] = React.useState(false);
  const [mode, setMode] = React.useState<Mode>("edit");
  const [pane, setPane] = React.useState<Pane>("editor");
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
        // Groups and sections only live at the top level.
        const parentId =
          type === "group" || type === "section"
            ? undefined
            : parent?.type === "group"
              ? parent.id
              : parent?.parentId;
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
    if (command === "redo") editor.redo();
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

  // The outline is the navigation, so an item is always open: the first one
  // by default, and the next one when the open item is deleted.
  const firstItemId = doc
    ? (doc.items
        .filter((row) => row.parentId == null)
        .sort((a, b) => a.position - b.position)[0]?.id ?? null)
    : null;
  const selectionExists =
    selected != null && !!doc?.items.some((row) => row.id === selected);
  React.useEffect(() => {
    if (!sheetView && !selectionExists && firstItemId != null) {
      setSelected(firstItemId);
    }
  }, [sheetView, selectionExists, firstItemId]);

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
  // Editing shows one item at a time (a child shows inside its group); the
  // student previews show the whole worksheet.
  const openTop = selectedItem
    ? (top.find(
        (row) => row.id === (selectedItem.parentId ?? selectedItem.id),
      ) ?? null)
    : null;
  const canvasItems = editing ? (openTop ? [openTop] : []) : top;
  const issuesByItem = new Map<number, ItemIssues>();
  const addIssues = (list: EditorIssue[], kind: keyof ItemIssues) => {
    for (const issue of list) {
      if (issue.itemId == null) continue;
      const entry = issuesByItem.get(issue.itemId) ?? {
        errors: [],
        warnings: [],
      };
      entry[kind].push(issue.message);
      issuesByItem.set(issue.itemId, entry);
    }
  };
  addIssues(live.errors, "errors");
  addIssues(live.warnings, "warnings");

  return (
    <div className="flex min-h-[70vh] flex-col gap-3">
      <div className="flex flex-wrap items-center gap-2">
        <SheetTitle
          sheet={doc.worksheet}
          editable={editing}
          codeTaken={async (code) => {
            const { worksheets } = await api.list(doc.worksheet.courseId);
            return worksheets.some(
              (row) => row.code === code && row.id !== doc.worksheet.id,
            );
          }}
          onRename={patchSheet}
        />
        <span className="text-sm text-slate-500">{status}</span>
        <span className="text-sm text-slate-500">
          {pointTotal(doc.items)} pts
        </span>
        {editing && (
          <span className="flex gap-1" role="group" aria-label="History">
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={!editor.canUndo}
              onClick={editor.undo}
              title="Undo (Cmd/Ctrl+Z)"
            >
              Undo
            </Button>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={!editor.canRedo}
              onClick={editor.redo}
              title="Redo (Cmd/Ctrl+Shift+Z)"
            >
              Redo
            </Button>
          </span>
        )}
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
        <PublishButton onPublish={publish} />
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
      {mode === "preview" && (
        <div
          role="status"
          className="flex items-center justify-between gap-3 rounded-md border border-amber-300 bg-amber-50 px-3 py-2 text-sm text-amber-900"
        >
          <span>
            <strong>Student Preview Mode</strong> — this is what students see.
            Nothing is saved.
          </span>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => setMode("edit")}
          >
            Back to editing
          </Button>
        </div>
      )}
      {error && <p className="text-sm text-rose-700">{error}</p>}
      <div className="flex gap-2 md:hidden">
        {(["outline", "editor"] as Pane[]).map((name) => (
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
      <div className="grid flex-1 gap-3 md:grid-cols-[16rem_minmax(0,1fr)]">
        <section className={pane === "outline" ? "block" : "hidden md:block"}>
          <Outline
            items={top}
            all={doc.items}
            issues={issuesByItem}
            selected={sheetView ? null : selected}
            sheetActive={sheetView}
            onSheet={() => {
              setSheetView(true);
              setSelected(null);
              setPane("editor");
            }}
            onSelect={(id) => {
              setSheetView(false);
              setSelected(id);
              setPane("editor");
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
          <IssueSummary
            errors={live.errors}
            warnings={live.warnings}
            items={doc.items}
            onItem={(id) => {
              setSheetView(false);
              setSelected(id);
              setPane("editor");
            }}
            onSheet={() => {
              setSheetView(true);
              setSelected(null);
              setPane("editor");
            }}
          />
        </section>
        <section className={pane === "editor" ? "block" : "hidden md:block"}>
          <div
            className={
              editing ? "rounded-md border border-slate-200 bg-white p-3" : ""
            }
          >
            {editing && openTop && (
              <p className="mb-2 text-xs font-medium uppercase tracking-wide text-slate-500">
                Student view
              </p>
            )}
            <div className="flex flex-col gap-3">
              {canvasItems.length === 0 && editing && (
                <p className="text-sm text-slate-500">
                  {sheetView
                    ? "Worksheet settings are below. Pick an item on the left to edit it."
                    : "No items yet. Use Insert to add one."}
                </p>
              )}
              {canvasItems.map((item) => (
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
          </div>
          {editing && (
            <div className="mt-3 max-w-3xl">
              {editing &&
                (selectedItem ? (
                  <ItemInspector
                    item={selectedItem}
                    sheet={doc.worksheet}
                    issues={{
                      errors: live.errors.filter(
                        (issue) => issue.itemId === selectedItem.id,
                      ),
                      warnings: live.warnings.filter(
                        (issue) => issue.itemId === selectedItem.id,
                      ),
                    }}
                    onChange={(patch) => patchItem(selectedItem.id, patch)}
                    onDelete={() => void remove(selectedItem.id)}
                  />
                ) : (
                  <SheetInspector
                    sheet={doc.worksheet}
                    started={doc.started}
                    issues={{
                      errors: live.errors.filter(
                        (issue) => issue.itemId == null,
                      ),
                      warnings: live.warnings.filter(
                        (issue) => issue.itemId == null,
                      ),
                    }}
                    onChange={patchSheet}
                  />
                ))}
            </div>
          )}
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

  async function publish(): Promise<boolean> {
    try {
      const next = await run((current) =>
        api.publish(current.worksheet.id, current.worksheet.version),
      );
      adopt(next);
      setError(null);
      return true;
    } catch (err) {
      if (err instanceof EditorRequestError && err.checklist) {
        const checklist = err.checklist;
        // Keep the server's checklist so its server-only checks show below.
        commit((now) => ({ ...now, checklist }));
        setError(
          `Not published: ${checklist.errors.map((issue) => issue.message).join("; ")}`,
        );
        return false;
      }
      reportError(err);
      return false;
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
  issues,
  selected,
  sheetActive,
  onSheet,
  onSelect,
  onDrag,
}: {
  items: EditorItem[];
  all: EditorItem[];
  issues: Map<number, ItemIssues>;
  sheetActive: boolean;
  onSheet: () => void;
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
        <button
          type="button"
          aria-pressed={sheetActive}
          className={`mb-2 flex w-full items-center justify-between gap-2 rounded-md border px-3 py-1.5 text-left text-sm font-medium shadow-sm transition-colors ${
            sheetActive
              ? "border-primary-500 bg-primary-50 text-primary-800"
              : "border-slate-300 bg-white text-slate-700 hover:bg-slate-50"
          }`}
          onClick={onSheet}
        >
          <span>
            <span aria-hidden="true">⚙ </span>
            Worksheet settings
          </span>
          <span aria-hidden="true" className="text-slate-400">
            ›
          </span>
        </button>
        <ul className="mb-2 flex flex-col gap-1">
          {items.map((item, index) => (
            <OutlineRow
              key={item.id}
              item={item}
              number={index + 1}
              issues={issues.get(item.id)}
              selected={selected === item.id}
              onSelect={onSelect}
            >
              {all
                .filter((row) => row.parentId === item.id)
                .sort((a, b) => a.position - b.position)
                .map((child, childIndex) => (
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
                    {childIndex + 1}.{" "}
                    <span dir="auto">{itemTitle(child, 24) || child.type}</span>{" "}
                    · {child.points}
                    <IssueMark issues={issues.get(child.id)} />
                  </button>
                ))}
            </OutlineRow>
          ))}
        </ul>
      </SortableContext>
    </DndContext>
  );
}

type ItemIssues = { errors: string[]; warnings: string[] };

/**
 * Markers on an outline row. A red ✖ is an error that blocks publishing; an
 * amber ⚠ is a warning that does not. Both show when an item has both.
 */
function IssueMark({ issues }: { issues?: ItemIssues }) {
  if (!issues) return null;
  const { errors, warnings } = issues;
  return (
    <>
      {errors.length > 0 && (
        <span
          className="ms-1 font-bold text-rose-700"
          title={`Blocks publishing:\n${errors.join("\n")}`}
          aria-label={`${errors.length} ${errors.length === 1 ? "error" : "errors"}, blocks publishing`}
        >
          ✖
        </span>
      )}
      {warnings.length > 0 && (
        <span
          className="ms-1 text-amber-700"
          title={`Warning:\n${warnings.join("\n")}`}
          aria-label={`${warnings.length} ${warnings.length === 1 ? "warning" : "warnings"}`}
        >
          ⚠
        </span>
      )}
    </>
  );
}

function OutlineRow({
  item,
  number,
  issues,
  selected,
  onSelect,
  children,
}: {
  item: EditorItem;
  number: number;
  issues?: ItemIssues;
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
      className={cn(
        selected && "rounded-md bg-slate-100",
        // A section heads the rows after it.
        item.type === "section" && "mt-2 border-t border-slate-200 pt-1",
      )}
    >
      <button
        type="button"
        data-outline-item={String(item.id)}
        className={cn(
          "flex w-full items-center justify-between gap-2 px-2 py-1 text-left text-sm",
          item.type === "section" && "font-semibold text-primary-800",
        )}
        onClick={() => onSelect(item.id)}
        {...attributes}
        {...listeners}
      >
        <span className="min-w-0">
          <span className="block truncate">
            <span className="text-slate-500">{number}. </span>
            <span dir="auto">{itemTitle(item) || item.type}</span>
            <IssueMark issues={issues} />
          </span>
          <span className="block text-xs text-slate-500">{item.type}</span>
        </span>
        <span>{item.points}</span>
      </button>
      {children}
    </li>
  );
}

function SheetInspector({
  sheet,
  started,
  issues,
  onChange,
}: {
  sheet: EditorSheet;
  started: number;
  /** Worksheet-level issues: the point-total mismatch shows under its field. */
  issues: FieldIssueSet;
  onChange: (patch: Partial<EditorSheet>) => void;
}) {
  const settings = sheet.settings ?? {};
  const marks = packs[sheet.languageCode]?.markCategories ?? [];
  const graded = Array.isArray(settings.graded_marks)
    ? (settings.graded_marks as string[])
    : [];
  return (
    <div className="flex flex-col gap-3 text-sm">
      <FieldIssues issues={issues} slot="top" />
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
        <FieldIssues issues={issues} slot="points" />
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

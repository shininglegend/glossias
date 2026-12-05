import React from "react";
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
  checklistFor,
  editorCommand,
  insertMenu,
  moveItem,
  pointTotal,
  type EditorCommand,
  type EditorItem,
  type EditorSheet,
} from "~/lib/worksheets/editor";
import {
  EditorRequestError,
  useWorksheetEditorApi,
  type EditorDoc,
} from "~/services/worksheetEditorApi";
import { ItemBody } from "../ItemBody";
import QuickEntryDialog from "./QuickEntryDialog";
import { starterLines } from "~/lib/worksheets/quickentry";
import type { StudentItem } from "~/types/worksheetStudent";

type Mode = "edit" | "preview" | "try";
type Pane = "outline" | "canvas" | "inspector";

export default function EditorShell({ worksheetId }: { worksheetId: number }) {
  const api = useWorksheetEditorApi();
  const [doc, setDoc] = React.useState<EditorDoc | null>(null);
  const [selected, setSelected] = React.useState<number | null>(null);
  const [mode, setMode] = React.useState<Mode>("edit");
  const [pane, setPane] = React.useState<Pane>("canvas");
  const [menu, setMenu] = React.useState(false);
  const [quick, setQuick] = React.useState(false);
  const [history, setHistory] = React.useState(false);
  const [revisions, setRevisions] = React.useState<
    { id: number; reason: string; savedBy?: string; savedAt: string }[]
  >([]);
  const [status, setStatus] = React.useState("saved");
  const [conflict, setConflict] = React.useState<string | null>(null);
  const [error, setError] = React.useState<string | null>(null);
  const undo = React.useRef<EditorDoc[]>([]);
  const dirty = React.useRef<"sheet" | "item" | null>(null);
  const timer = React.useRef<number>(0);
  const docRef = React.useRef(doc);
  const selectedRef = React.useRef(selected);
  docRef.current = doc;
  selectedRef.current = selected;

  const load = React.useCallback(async () => {
    const next = await api.load(worksheetId);
    setDoc(next);
    setConflict(null);
    dirty.current = null;
    setStatus("saved");
  }, [api, worksheetId]);

  React.useEffect(() => {
    load().catch((err: unknown) => setError(message(err)));
  }, [load]);

  function remember() {
    const current = docRef.current;
    if (!current) return;
    undo.current = [...undo.current.slice(-29), structuredClone(current)];
  }

  function schedule(kind: "sheet" | "item") {
    dirty.current = kind;
    setStatus("saving");
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => {
      void flush();
    }, 700);
  }

  async function flush() {
    const current = docRef.current;
    if (!current || !dirty.current) return;
    const kind = dirty.current;
    const itemId = selectedRef.current;
    try {
      if (kind === "sheet") {
        const saved = await api.saveSheet(current.worksheet);
        setDoc(
          (docNow) =>
            docNow && {
              ...docNow,
              worksheet: {
                ...docNow.worksheet,
                ...saved,
                settings: saved.settings ?? docNow.worksheet.settings,
              },
            },
        );
      } else if (itemId != null) {
        const item = current.items.find((row) => row.id === itemId);
        if (!item) return;
        const saved = await api.saveItem(
          current.worksheet.id,
          current.worksheet.version,
          item,
        );
        setDoc(
          (docNow) =>
            docNow && {
              ...docNow,
              worksheet: {
                ...docNow.worksheet,
                version: docNow.worksheet.version + 1,
              },
              items: docNow.items.map((row) =>
                row.id === saved.id ? { ...row, ...saved } : row,
              ),
            },
        );
      }
      dirty.current = null;
      setStatus("saved");
    } catch (err) {
      if (err instanceof EditorRequestError && err.status === 409) {
        setConflict(err.conflict?.title || "Someone else saved this worksheet");
        setStatus("conflict");
        return;
      }
      setStatus("error");
      setError(message(err));
    }
  }

  function patchSheet(patch: Partial<EditorSheet>) {
    remember();
    setDoc(
      (current) =>
        current && {
          ...current,
          worksheet: { ...current.worksheet, ...patch },
        },
    );
    schedule("sheet");
  }

  function patchItem(id: number, patch: Partial<EditorItem>) {
    remember();
    setDoc(
      (current) =>
        current && {
          ...current,
          items: current.items.map((row) =>
            row.id === id ? { ...row, ...patch } : row,
          ),
        },
    );
    setSelected(id);
    schedule("item");
  }

  async function insert(type: string) {
    if (!doc) return;
    setMenu(false);
    const parent = doc.items.find((row) => row.id === selected);
    const parentId = parent?.type === "group" ? parent.id : parent?.parentId;
    try {
      const item = await api.insert(
        doc.worksheet.id,
        doc.worksheet.version,
        type,
        parentId,
      );
      setDoc(
        (current) =>
          current && {
            ...current,
            worksheet: {
              ...current.worksheet,
              version: current.worksheet.version + 1,
            },
            items: [...current.items, item],
          },
      );
      setSelected(item.id);
      setStatus("saved");
    } catch (err) {
      setError(message(err));
    }
  }

  async function reorder(parentId: number | null, itemIds: number[]) {
    if (!doc) return;
    const version = await api.reorder(
      doc.worksheet.id,
      doc.worksheet.version,
      parentId,
      itemIds,
    );
    setDoc((current) => {
      if (!current) return current;
      const rank = new Map(itemIds.map((id, index) => [id, index + 1]));
      return {
        ...current,
        worksheet: { ...current.worksheet, version: version.version },
        items: current.items.map((row) =>
          rank.has(row.id)
            ? { ...row, position: rank.get(row.id) ?? row.position }
            : row,
        ),
      };
    });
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
      if (item) await insert(item.type);
    }
    if (command === "undo") {
      const previous = undo.current.pop();
      if (previous) {
        setDoc(previous);
        schedule("sheet");
      }
    }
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
  const live = checklistFor(doc.worksheet, doc.items);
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
          <span>{conflict} changed this worksheet.</span>
          <Button
            type="button"
            size="sm"
            variant="secondary"
            onClick={() => void load()}
          >
            Reload
          </Button>
          <Button type="button" size="sm" onClick={() => void keepMine()}>
            Keep mine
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
                onChange={(patch) => patchItem(selectedItem.id, patch)}
                onDelete={() => void remove(selectedItem.id)}
              />
            ) : (
              <SheetInspector sheet={doc.worksheet} onChange={patchSheet} />
            ))}
          <ChecklistView errors={live.errors} warnings={live.warnings} />
        </section>
      </div>
      {quick && (
        <QuickEntryDialog
          onClose={() => setQuick(false)}
          onConfirm={async (text) => {
            const next = await api.quickEntry(
              doc.worksheet.id,
              doc.worksheet.version,
              text,
            );
            setDoc(next);
            setStatus("saved");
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
            <p className="px-3 pt-2 text-xs font-medium text-slate-500">
              Hebrew starters
            </p>
            {starterLines.map((starter) => (
              <Button
                key={starter.label}
                type="button"
                variant="ghost"
                className="w-full justify-start"
                onClick={() => void pasteStarter(starter.text)}
              >
                {starter.label}
              </Button>
            ))}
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
    const page = await api.revisions(doc.worksheet.id);
    setRevisions(page.revisions);
    setHistory(true);
  }

  async function restore(id: number) {
    if (!doc) return;
    const next = await api.restore(doc.worksheet.id, id, doc.worksheet.version);
    setDoc(next);
    setHistory(false);
  }

  async function pasteStarter(text: string) {
    if (!doc) return;
    setMenu(false);
    try {
      const next = await api.quickEntry(doc.worksheet.id, doc.worksheet.version, text);
      setDoc(next);
      setStatus("saved");
    } catch (err) {
      setError(message(err));
    }
  }

  async function copyThisSheet() {
    if (!doc) return;
    const code = window.prompt("Code for the copy");
    if (!code?.trim()) return;
    try {
      const copied = await api.copySheet(
        doc.worksheet.id,
        code.trim(),
        doc.worksheet.courseId,
      );
      window.location.assign(`/admin/worksheets/${copied.id}`);
    } catch (err) {
      setError(message(err));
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
      setStatus("saved");
    } catch (err) {
      setError(message(err));
    }
  }

  async function publish() {
    if (!doc) return;
    try {
      const next = await api.publish(doc.worksheet.id, doc.worksheet.version);
      setDoc(next);
      setError(null);
    } catch (err) {
      setError(
        err instanceof EditorRequestError && err.checklist
          ? err.checklist.errors.map((issue) => issue.message).join("; ")
          : message(err),
      );
    }
  }

  async function remove(id: number) {
    if (!doc) return;
    const result = await api.removeItem(
      doc.worksheet.id,
      id,
      doc.worksheet.version,
    );
    setDoc(
      (current) =>
        current && {
          ...current,
          worksheet: { ...current.worksheet, version: result.version },
          items: current.items.filter(
            (row) => row.id !== id && row.parentId !== id,
          ),
        },
    );
    setSelected(null);
  }

  async function keepMine() {
    if (!doc || !conflict) return;
    const reloaded = await api.load(doc.worksheet.id);
    const mine = doc;
    setDoc({
      ...mine,
      worksheet: { ...mine.worksheet, version: reloaded.worksheet.version },
    });
    setConflict(null);
    schedule("sheet");
  }
}

function message(err: unknown): string {
  return err instanceof Error ? err.message : "Could not save";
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
  onChange,
}: {
  sheet: EditorSheet;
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

function ItemInspector({
  item,
  onChange,
  onDelete,
}: {
  item: EditorItem;
  onChange: (patch: Partial<EditorItem>) => void;
  onDelete: () => void;
}) {
  return (
    <div className="flex flex-col gap-3 text-sm">
      <div>
        <Label htmlFor="item-type">Type</Label>
        <Input id="item-type" value={item.type} readOnly />
      </div>
      <div>
        <Label htmlFor="item-points">Points</Label>
        <Input
          id="item-points"
          type="number"
          value={item.points}
          onChange={(event) => onChange({ points: Number(event.target.value) })}
        />
      </div>
      <div>
        <Label htmlFor="item-grading">Grading</Label>
        <select
          id="item-grading"
          className="w-full rounded-md border border-slate-300 px-2 py-1"
          value={item.grading}
          onChange={(event) => onChange({ grading: event.target.value })}
        >
          {["auto", "auto_then_ai", "ai", "teacher", "completion", "none"].map(
            (mode) => (
              <option key={mode} value={mode}>
                {mode}
              </option>
            ),
          )}
        </select>
      </div>
      <Button type="button" size="sm" variant="danger" onClick={onDelete}>
        Delete
      </Button>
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

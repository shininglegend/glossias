// Type-specific answer and structure fields for the item inspector. Text
// inputs keep the raw text locally and only parse it into the item, so a
// trailing space, a comma or a half-typed line is never erased by the
// round trip through the config.
import { useState } from "react";
import Button from "~/components/ui/Button";
import Input, { type InputProps } from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import { docText, textDoc } from "~/lib/worksheets/itemForms";
import { passageLines, unitsFor } from "~/lib/worksheets/student/passage";
import { asDoc, type RichDoc } from "~/lib/worksheets/student/richText";
import { RichTextEditor } from "./RichTextEditor";
import type { LibraryPassage } from "~/services/worksheetLibraryApi";

type Patch = (patch: Record<string, unknown>) => void;
type Row = Record<string, unknown>;

function rows(value: unknown): Row[] {
  return Array.isArray(value)
    ? value.filter((row): row is Row => !!row && typeof row === "object")
    : [];
}

function record<T>(value: unknown): Record<string, T> {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, T>)
    : {};
}

/** A new id from `prefix` plus the first free number. */
export function freshId(prefix: string, taken: Iterable<string>): string {
  const used = new Set(taken);
  for (let n = 1; ; n++) {
    const id = `${prefix}${n}`;
    if (!used.has(id)) return id;
  }
}

/** The next unused letter id (a, b, c...), for choice options. */
export function nextLetterId(taken: Iterable<string>): string {
  const used = new Set(taken);
  for (let code = 97; code <= 122; code++) {
    const id = String.fromCharCode(code);
    if (!used.has(id)) return id;
  }
  return freshId("o", used);
}

/**
 * An input whose text stays as typed. The item only receives the parsed
 * value; the text is reset from `value` only when the item changes in a way
 * the typed text does not already account for (undo, reload, another field).
 */
export function DraftInput({
  value,
  onValue,
  same = (a, b) => a.trim() === b.trim(),
  ...props
}: Omit<InputProps, "value" | "onChange"> & {
  value: string;
  onValue: (text: string) => void;
  same?: (typed: string, value: string) => boolean;
}) {
  const [text, setText] = useState(value);
  const [previous, setPrevious] = useState(value);
  if (value !== previous) {
    setPrevious(value);
    if (!same(text, value)) setText(value);
  }
  return (
    <Input
      {...props}
      value={text}
      onChange={(event) => {
        setText(event.target.value);
        onValue(event.target.value);
      }}
    />
  );
}

/** A one-line rich-text editor for short content such as an option or a heading. */
function DocInput({
  doc,
  onDoc,
  languageCode,
  "aria-label": label,
  className,
}: {
  doc: unknown;
  onDoc: (doc: RichDoc) => void;
  languageCode: string;
  "aria-label": string;
  className?: string;
  placeholder?: string;
  fullWidth?: boolean;
}) {
  return (
    <div className={className ?? "min-w-0 flex-1"}>
      <RichTextEditor
        compact
        label={label}
        value={asDoc(doc)}
        languageCode={languageCode}
        onChange={onDoc}
      />
    </div>
  );
}

function cleanList(values: string[]): string[] {
  return values.map((value) => value.trim()).filter(Boolean);
}

/**
 * One input per accepted alternative. Blank rows stay on screen but are
 * never sent: the answer-key schemas require non-empty strings.
 */
export function AlternativeList({
  label,
  values,
  onChange,
  hint,
}: {
  label: string;
  values: string[];
  onChange: (next: string[]) => void;
  hint?: (answer: string) => React.ReactNode;
}) {
  const [draft, setDraft] = useState<string[]>(values.length ? values : [""]);
  const [previous, setPrevious] = useState(values);
  if (JSON.stringify(values) !== JSON.stringify(previous)) {
    setPrevious(values);
    if (JSON.stringify(cleanList(draft)) !== JSON.stringify(values)) {
      setDraft(values.length ? values : [""]);
    }
  }
  const emit = (next: string[]) => {
    setDraft(next);
    onChange(cleanList(next));
  };
  return (
    <div className="flex flex-col gap-1">
      {draft.map((answer, index) => (
        <div key={index} className="grid grid-cols-[1fr_auto] gap-2">
          <Input
            aria-label={`${label} ${index + 1}`}
            value={answer}
            onChange={(event) => {
              const next = [...draft];
              next[index] = event.target.value;
              emit(next);
            }}
          />
          {hint ? (
            <span className="self-center text-xs text-slate-500">
              {hint(answer)}
            </span>
          ) : (
            <Button
              type="button"
              size="sm"
              variant="ghost"
              aria-label={`Remove ${label} ${index + 1}`}
              onClick={() =>
                emit(
                  draft.length > 1 ? draft.filter((_, i) => i !== index) : [""],
                )
              }
            >
              ×
            </Button>
          )}
        </div>
      ))}
      <Button
        type="button"
        size="sm"
        variant="outline"
        onClick={() => setDraft([...draft, ""])}
      >
        + alternative
      </Button>
    </div>
  );
}

/** Set or remove one entry of an `{id: {accepted}}` key map. */
function withAccepted(
  map: Record<string, { accepted?: string[] }>,
  id: string,
  accepted: string[],
) {
  const next = { ...map };
  if (accepted.length) next[id] = { accepted };
  else delete next[id];
  return next;
}

function RemoveButton({
  label,
  disabled,
  onClick,
}: {
  label: string;
  disabled?: boolean;
  onClick: () => void;
}) {
  return (
    <Button
      type="button"
      size="sm"
      variant="ghost"
      aria-label={label}
      disabled={disabled}
      onClick={onClick}
    >
      ×
    </Button>
  );
}

export function TaskFields({
  config,
  languageCode,
  onConfig,
}: {
  config: Row;
  languageCode: string;
  onConfig: Patch;
}) {
  const checks = rows(config.checks);
  const save = (next: Row[]) => onConfig({ checks: next, boxes: next.length });
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="font-medium">Checkboxes</legend>
      {checks.map((check, index) => (
        <div key={String(check.id ?? index)} className="flex gap-2">
          <div className="min-w-0 flex-1">
            <RichTextEditor
              compact
              value={asDoc(check.label)}
              languageCode={languageCode}
              onChange={(label) =>
                save(
                  checks.map((row, i) =>
                    i === index ? { ...row, label } : row,
                  ),
                )
              }
            />
          </div>
          <RemoveButton
            label={`Remove checkbox ${index + 1}`}
            disabled={checks.length <= 1}
            onClick={() => save(checks.filter((_, i) => i !== index))}
          />
        </div>
      ))}
      <Button
        type="button"
        size="sm"
        variant="outline"
        onClick={() =>
          save([
            ...checks,
            {
              id: freshId(
                "check",
                checks.map((row) => String(row.id)),
              ),
              label: textDoc(""),
            },
          ])
        }
      >
        + checkbox
      </Button>
    </fieldset>
  );
}

export function ChoiceFields({
  config,
  languageCode,
  correct,
  onConfig,
  onKey,
}: {
  config: Row;
  languageCode: string;
  correct: string[];
  onConfig: Patch;
  onKey: Patch;
}) {
  const options = rows(config.options);
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="font-medium">Options</legend>
      <label className="flex items-center gap-2">
        <input
          type="checkbox"
          checked={config.multi === true}
          onChange={(event) => onConfig({ multi: event.target.checked })}
        />
        More than one answer
      </label>
      {options.map((option, index) => {
        const id = String(option.id ?? index);
        return (
          <div key={id} className="flex items-center gap-2">
            <input
              type="checkbox"
              aria-label={`Option ${id} is correct`}
              checked={correct.includes(id)}
              onChange={(event) => {
                const next = event.target.checked
                  ? [...correct, id]
                  : correct.filter((value) => value !== id);
                onKey({ correct: next });
              }}
            />
            <DocInput
              languageCode={languageCode}
              aria-label={`Option ${id}`}
              doc={option.content}
              onDoc={(content) =>
                onConfig({
                  options: options.map((row, i) =>
                    i === index ? { ...row, content } : row,
                  ),
                })
              }
            />
            <RemoveButton
              label={`Remove option ${id}`}
              disabled={options.length <= 2}
              onClick={() => {
                onConfig({ options: options.filter((_, i) => i !== index) });
                if (correct.includes(id)) {
                  onKey({ correct: correct.filter((value) => value !== id) });
                }
              }}
            />
          </div>
        );
      })}
      <Button
        type="button"
        size="sm"
        variant="outline"
        onClick={() =>
          onConfig({
            options: [
              ...options,
              {
                id: nextLetterId(options.map((row) => String(row.id))),
                content: textDoc(""),
              },
            ],
          })
        }
      >
        + option
      </Button>
    </fieldset>
  );
}

export function ClozeFields({
  ids,
  blanks,
  onKey,
}: {
  ids: string[];
  blanks: unknown;
  onKey: Patch;
}) {
  const map = record<{ accepted?: string[] }>(blanks);
  const keys = ids.length ? ids : Object.keys(map);
  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="font-medium">Blanks</legend>
      {keys.map((id) => (
        <div key={id}>
          <p className="text-xs text-slate-600">Blank {id}</p>
          <AlternativeList
            label={`Blank ${id}`}
            values={map[id]?.accepted ?? []}
            onChange={(accepted) =>
              onKey({ blanks: withAccepted(map, id, accepted) })
            }
          />
        </div>
      ))}
    </fieldset>
  );
}

interface MatchColumn {
  id: string;
  label?: unknown;
  entries: Row[];
}

function matchColumns(value: unknown): MatchColumn[] {
  return rows(value).map((column) => ({
    ...column,
    id: String(column.id ?? ""),
    entries: rows(column.entries),
  }));
}

/**
 * Columns, their entries, and the key: each entry in a column except the
 * last links to an entry in the next column.
 */
export function MatchFields({
  config,
  languageCode,
  pairs,
  onConfig,
  onKey,
}: {
  config: Row;
  languageCode: string;
  pairs: unknown;
  onConfig: Patch;
  onKey: Patch;
}) {
  const columns = matchColumns(config.columns);
  const links = record<string>(pairs);
  const allIds = () =>
    columns.flatMap((column) => column.entries.map((row) => String(row.id)));
  const saveColumns = (next: MatchColumn[]) => {
    onConfig({ columns: next });
    const kept = new Set(
      next.flatMap((column) => column.entries.map((row) => String(row.id))),
    );
    const cleaned = Object.fromEntries(
      Object.entries(links).filter(
        ([left, right]) => kept.has(left) && kept.has(right),
      ),
    );
    if (Object.keys(cleaned).length !== Object.keys(links).length) {
      onKey({ pairs: cleaned });
    }
  };
  const setColumn = (index: number, column: MatchColumn) =>
    saveColumns(columns.map((row, i) => (i === index ? column : row)));
  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="font-medium">Columns</legend>
      {columns.map((column, index) => {
        const next = columns[index + 1];
        return (
          <div
            key={column.id || index}
            className="flex flex-col gap-2 rounded-md border border-slate-200 p-2"
          >
            <div className="flex gap-2">
              <DocInput
                languageCode={languageCode}
                aria-label={`Column ${index + 1} heading`}
                placeholder="Heading"
                doc={column.label}
                onDoc={(label) => setColumn(index, { ...column, label })}
              />
              <RemoveButton
                label={`Remove column ${index + 1}`}
                disabled={columns.length <= 2}
                onClick={() =>
                  saveColumns(columns.filter((_, i) => i !== index))
                }
              />
            </div>
            {column.entries.map((entry, entryIndex) => {
              const id = String(entry.id);
              return (
                <div key={id} className="flex flex-wrap items-center gap-2">
                  <DocInput
                    languageCode={languageCode}
                    className="min-w-0 flex-1"
                    fullWidth={false}
                    aria-label={`Column ${index + 1} entry ${entryIndex + 1}`}
                    doc={entry.content}
                    onDoc={(content) =>
                      setColumn(index, {
                        ...column,
                        entries: column.entries.map((row, i) =>
                          i === entryIndex ? { ...row, content } : row,
                        ),
                      })
                    }
                  />
                  {next && (
                    <select
                      aria-label={`Match for column ${index + 1} entry ${entryIndex + 1}`}
                      className="rounded-md border border-slate-300 px-2 py-1"
                      value={links[id] ?? ""}
                      onChange={(event) => {
                        const nextPairs = { ...links };
                        if (event.target.value) {
                          nextPairs[id] = event.target.value;
                        } else {
                          delete nextPairs[id];
                        }
                        onKey({ pairs: nextPairs });
                      }}
                    >
                      <option value="">No match</option>
                      {next.entries.map((target, targetIndex) => (
                        <option
                          key={String(target.id)}
                          value={String(target.id)}
                        >
                          {docText(target.content) ||
                            `Entry ${targetIndex + 1}`}
                        </option>
                      ))}
                    </select>
                  )}
                  <RemoveButton
                    label={`Remove column ${index + 1} entry ${entryIndex + 1}`}
                    disabled={column.entries.length <= 1}
                    onClick={() =>
                      setColumn(index, {
                        ...column,
                        entries: column.entries.filter(
                          (_, i) => i !== entryIndex,
                        ),
                      })
                    }
                  />
                </div>
              );
            })}
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() =>
                setColumn(index, {
                  ...column,
                  entries: [
                    ...column.entries,
                    {
                      id: freshId(column.id || `col${index + 1}`, allIds()),
                      content: textDoc(""),
                    },
                  ],
                })
              }
            >
              + entry
            </Button>
          </div>
        );
      })}
      {columns.length < 3 && (
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => {
            const id = freshId(
              "col",
              columns.map((column) => column.id),
            );
            saveColumns([
              ...columns,
              {
                id,
                label: textDoc(""),
                entries: [{ id: freshId(id, allIds()), content: textDoc("") }],
              },
            ]);
          }}
        >
          + column
        </Button>
      )}
    </fieldset>
  );
}

interface GridHeader {
  id: string;
  label?: unknown;
}

function headers(value: unknown): GridHeader[] {
  return rows(value).map((row) => ({ ...row, id: String(row.id ?? "") }));
}

/** Rows, columns, and each cell's state, given text or accepted answers. */
export function GridFields({
  config,
  languageCode,
  cells,
  onConfig,
  onKey,
}: {
  config: Row;
  languageCode: string;
  cells: unknown;
  onConfig: Patch;
  onKey: Patch;
}) {
  if (config.chart_ref) {
    return (
      <p className="text-xs text-slate-600">
        This table comes from a chart; edit it in the chart builder.
      </p>
    );
  }
  const gridRows = headers(config.rows);
  const gridColumns = headers(config.columns);
  const cellConfig = record<Row>(config.cells);
  const keyCells = record<{ accepted?: string[] }>(cells);

  const saveShape = (nextRows: GridHeader[], nextColumns: GridHeader[]) => {
    const valid = new Set(
      nextRows.flatMap((row) =>
        nextColumns.map((column) => `${row.id}/${column.id}`),
      ),
    );
    const nextCells: Record<string, Row> = {};
    for (const id of valid)
      nextCells[id] = cellConfig[id] ?? { state: "blank" };
    onConfig({ rows: nextRows, columns: nextColumns, cells: nextCells });
    const keptKey = Object.fromEntries(
      Object.entries(keyCells).filter(([id]) => valid.has(id)),
    );
    if (Object.keys(keptKey).length !== Object.keys(keyCells).length) {
      onKey({ cells: keptKey });
    }
  };

  const setCell = (id: string, cell: Row) =>
    onConfig({ cells: { ...cellConfig, [id]: cell } });

  const headerList = (
    kind: "Row" | "Column",
    list: GridHeader[],
    save: (next: GridHeader[]) => void,
  ) => (
    <fieldset className="flex flex-col gap-1">
      <legend className="font-medium">{kind}s</legend>
      {list.map((header, index) => (
        <div key={header.id} className="flex gap-2">
          <DocInput
            languageCode={languageCode}
            aria-label={`${kind} ${index + 1} heading`}
            doc={header.label}
            onDoc={(label) =>
              save(
                list.map((row, i) => (i === index ? { ...row, label } : row)),
              )
            }
          />
          <RemoveButton
            label={`Remove ${kind.toLowerCase()} ${index + 1}`}
            disabled={list.length <= 1}
            onClick={() => save(list.filter((_, i) => i !== index))}
          />
        </div>
      ))}
      <Button
        type="button"
        size="sm"
        variant="outline"
        onClick={() =>
          save([
            ...list,
            {
              id: freshId(
                kind === "Row" ? "r" : "c",
                list.map((row) => row.id),
              ),
              label: textDoc(""),
            },
          ])
        }
      >
        + {kind.toLowerCase()}
      </Button>
    </fieldset>
  );

  return (
    <div className="flex flex-col gap-3">
      {headerList("Row", gridRows, (next) => saveShape(next, gridColumns))}
      {headerList("Column", gridColumns, (next) => saveShape(gridRows, next))}
      <fieldset className="flex flex-col gap-2">
        <legend className="font-medium">Cells</legend>
        {gridRows.flatMap((row, rowIndex) =>
          gridColumns.map((column, columnIndex) => {
            const id = `${row.id}/${column.id}`;
            const cell = cellConfig[id] ?? { state: "blank" };
            const state = String(cell.state ?? "blank");
            const name = `${docText(row.label) || `Row ${rowIndex + 1}`} · ${
              docText(column.label) || `Column ${columnIndex + 1}`
            }`;
            return (
              <div
                key={id}
                className="flex flex-col gap-1 rounded-md border border-slate-200 p-2"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs text-slate-600">{name}</span>
                  <select
                    aria-label={`${name} state`}
                    className="rounded-md border border-slate-300 px-2 py-1"
                    value={state}
                    onChange={(event) => {
                      const nextState = event.target.value;
                      const next: Row = { ...cell, state: nextState };
                      if (nextState === "given") {
                        next.text = cell.text ?? textDoc("");
                      } else {
                        delete next.text;
                      }
                      setCell(id, next);
                      if (nextState !== "blank" && keyCells[id]) {
                        onKey({ cells: withAccepted(keyCells, id, []) });
                      }
                    }}
                  >
                    <option value="blank">Blank</option>
                    <option value="given">Given</option>
                    <option value="disabled">Disabled</option>
                  </select>
                </div>
                {state === "given" && (
                  <DocInput
                    languageCode={languageCode}
                    aria-label={`${name} text`}
                    doc={cell.text}
                    onDoc={(text) => setCell(id, { ...cell, text })}
                  />
                )}
                {state === "blank" && (
                  <AlternativeList
                    label={`${name} answer`}
                    values={keyCells[id]?.accepted ?? []}
                    onChange={(accepted) =>
                      onKey({ cells: withAccepted(keyCells, id, accepted) })
                    }
                  />
                )}
              </div>
            );
          }),
        )}
      </fieldset>
    </div>
  );
}

interface SelectTarget {
  label?: string;
  units: number[];
  text: string;
}

function selectTargets(value: unknown): SelectTarget[] {
  return rows(value).map((row) => ({
    label: typeof row.label === "string" ? row.label : "",
    units: Array.isArray(row.units)
      ? row.units.filter((unit): unit is number => Number.isInteger(unit))
      : [],
    text: typeof row.text === "string" ? row.text : "",
  }));
}

function complete(target: SelectTarget): boolean {
  return target.units.length > 0 && target.text.trim().length > 0;
}

function parseUnits(text: string): number[] {
  return text
    .split(/[\s,]+/)
    .filter(Boolean)
    .map(Number)
    .filter((unit) => Number.isInteger(unit) && unit >= 0);
}

/**
 * The passage, then one row per thing to find. Every target needs its text
 * (select.answer_key.schema.json): it is filled from the passage when the
 * passage is known, and can be typed otherwise.
 */
export function SelectFields({
  config,
  targets,
  passageId,
  passages,
  onConfig,
  onKey,
  onPassage,
}: {
  config: Row;
  targets: unknown;
  passageId: number | null;
  passages: LibraryPassage[];
  onConfig: Patch;
  onKey: Patch;
  onPassage: (id: number | null) => void;
}) {
  const stored = selectTargets(targets);
  // Unfinished targets (no units or text yet) stay on screen but are not
  // sent: the key schema requires both.
  const [list, setList] = useState(stored);
  const [previous, setPrevious] = useState(stored);
  if (JSON.stringify(stored) !== JSON.stringify(previous)) {
    setPrevious(stored);
    if (JSON.stringify(stored) !== JSON.stringify(list.filter(complete))) {
      setList(stored);
    }
  }
  const labels = rows(config.labels).map((row) => ({
    id: String(row.id ?? ""),
    name: String(row.name ?? ""),
  }));
  const unit = (["word", "phrase", "line"] as const).find(
    (name) => name === config.unit,
  );
  const passage = passages.find((row) => row.id === passageId);
  const units = passage
    ? unitsFor(passageLines(passage.lines), unit === "line" ? "line" : "word")
    : [];
  const textFor = (picked: number[]) =>
    picked
      .map((index) => units.find((row) => row.index === index)?.text ?? "")
      .filter(Boolean)
      .join(" ");
  const save = (next: SelectTarget[]) => {
    setList(next);
    onKey({
      targets: next.filter(complete).map((target) => ({
        label: target.label ?? "",
        units: target.units,
        text: target.text,
      })),
    });
  };
  const setTarget = (index: number, target: SelectTarget) =>
    save(list.map((row, i) => (i === index ? target : row)));
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="font-medium">Passage selection</legend>
      <div>
        <Label htmlFor="select-passage">Passage</Label>
        <select
          id="select-passage"
          className="w-full rounded-md border border-slate-300 px-2 py-1"
          value={passageId ?? ""}
          onChange={(event) =>
            onPassage(event.target.value ? Number(event.target.value) : null)
          }
        >
          <option value="">No passage</option>
          {passages.map((row) => (
            <option key={row.id} value={row.id}>
              {row.name}
            </option>
          ))}
        </select>
      </div>
      <div className="grid grid-cols-2 gap-2">
        <select
          aria-label="Selection unit"
          className="rounded-md border border-slate-300 px-2 py-1"
          value={unit ?? "word"}
          onChange={(event) => onConfig({ unit: event.target.value })}
        >
          <option value="word">word</option>
          <option value="phrase">phrase</option>
          <option value="line">line</option>
        </select>
        <DraftInput
          aria-label="Most selections"
          type="number"
          value={String(config.max_selections ?? "")}
          onValue={(text) => {
            const max = Number(text);
            onConfig({
              max_selections:
                Number.isInteger(max) && max > 0 ? max : undefined,
            });
          }}
        />
      </div>
      {list.map((target, index) => (
        <div
          key={index}
          className="flex flex-col gap-1 rounded-md border border-slate-200 p-2"
        >
          <div className="flex gap-2">
            {labels.length > 0 && (
              <select
                aria-label={`Target ${index + 1} label`}
                className="rounded-md border border-slate-300 px-2 py-1"
                value={target.label ?? ""}
                onChange={(event) =>
                  setTarget(index, { ...target, label: event.target.value })
                }
              >
                <option value="">No label</option>
                {labels.map((label) => (
                  <option key={label.id} value={label.id}>
                    {label.name}
                  </option>
                ))}
              </select>
            )}
            <DraftInput
              aria-label={`Target ${index + 1} units`}
              placeholder="0-based unit numbers"
              value={target.units.join(" ")}
              same={(typed, value) =>
                parseUnits(typed).join(" ") === value.trim()
              }
              onValue={(text) => {
                const picked = parseUnits(text);
                setTarget(index, {
                  ...target,
                  units: picked,
                  text: textFor(picked) || target.text,
                });
              }}
            />
            <RemoveButton
              label={`Remove target ${index + 1}`}
              onClick={() => save(list.filter((_, i) => i !== index))}
            />
          </div>
          <DraftInput
            aria-label={`Target ${index + 1} text`}
            placeholder="Text of the selected units"
            value={target.text}
            same={(typed, value) => typed === value}
            onValue={(text) => setTarget(index, { ...target, text })}
          />
        </div>
      ))}
      <Button
        type="button"
        size="sm"
        variant="outline"
        onClick={() => setList([...list, { label: "", units: [], text: "" }])}
      >
        + target
      </Button>
    </fieldset>
  );
}

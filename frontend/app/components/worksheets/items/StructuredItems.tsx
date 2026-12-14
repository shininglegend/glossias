import type { ReactNode } from "react";
import { useEffect, useMemo, useState } from "react";
import { cn } from "~/lib/cn";
import { sameAnswer, stableShuffle } from "~/lib/worksheets/student/answers";
import {
  choiceConfig,
  gridFromCharts,
  groupConfig,
  matchConfig,
  savedChartCells,
  selectConfig,
  type GridCell,
  type GridConfig,
} from "~/lib/worksheets/student/config";
import { plainText } from "~/lib/worksheets/student/richText";
import type {
  AnswerValue,
  StudentItem,
  StudentPassage,
} from "~/types/worksheetStudent";
import { fieldDirection } from "~/lib/worksheets/student/direction";
import { LanguageField, VowelHint } from "../LanguageField";
import {
  PassageView,
  labelColorMap,
  type PassageSelection,
} from "../PassageView";
import { PersonCueBadge, RichText } from "../RichText";
import type { ItemBodyProps } from "../itemProps";

function selectedIds(value: AnswerValue): string[] {
  return Array.isArray(value.selected)
    ? value.selected.filter((id): id is string => typeof id === "string")
    : [];
}

export function ChoiceItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
}: ItemBodyProps) {
  const config = choiceConfig(item.config);
  const selected = selectedIds(value);
  const options = useMemo(
    () =>
      config.shuffle
        ? stableShuffle(config.options, String(item.id), (option) => option.id)
        : config.options,
    [config.options, config.shuffle, item.id],
  );

  const pick = (id: string) => {
    if (locked) return;
    if (!config.multi) {
      onChange({ selected: [id] });
      return;
    }
    onChange({
      selected: selected.includes(id)
        ? selected.filter((itemId) => itemId !== id)
        : [...selected, id],
    });
  };

  return (
    <div className="space-y-3">
      <RichText value={config.prompt} languageCode={languageCode} />
      <div
        className={cn(
          config.layout === "grid" && "grid grid-cols-2 gap-2 sm:grid-cols-3",
          config.layout === "toggle" && "flex flex-wrap gap-2",
          config.layout === "list" && "space-y-2",
        )}
        role={config.multi ? "group" : "radiogroup"}
      >
        {options.map((option) => {
          const on = selected.includes(option.id);
          if (config.layout === "list") {
            return (
              <label key={option.id} className="flex items-start gap-2">
                <input
                  type={config.multi ? "checkbox" : "radio"}
                  name={`choice-${item.id}`}
                  className="mt-1 h-4 w-4"
                  checked={on}
                  disabled={locked}
                  onChange={() => pick(option.id)}
                />
                <RichText value={option.content} languageCode={languageCode} />
              </label>
            );
          }
          return (
            <button
              key={option.id}
              type="button"
              aria-pressed={on}
              disabled={locked}
              onClick={() => pick(option.id)}
              className={cn(
                "rounded-md border px-3 py-2 text-start",
                on
                  ? "border-primary-500 bg-primary-50"
                  : "border-slate-300 bg-white",
              )}
            >
              <RichText value={option.content} languageCode={languageCode} />
            </button>
          );
        })}
      </div>
    </div>
  );
}

export function MatchItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
}: ItemBodyProps) {
  const config = matchConfig(item.config);
  const pairs =
    value.pairs && typeof value.pairs === "object"
      ? (value.pairs as Record<string, string>)
      : {};
  const [pending, setPending] = useState<{ column: number; id: string } | null>(
    null,
  );
  const columns = useMemo(
    () =>
      config.columns.map((column) => ({
        ...column,
        entries: config.shuffle.includes(column.id)
          ? stableShuffle(
              column.entries,
              `${item.id}:${column.id}`,
              (entry) => entry.id,
            )
          : column.entries,
      })),
    [config.columns, config.shuffle, item.id],
  );
  const marks = chainMarks(pairs);

  const click = (columnIndex: number, entryId: string) => {
    if (locked) return;
    if (pending && pending.column === columnIndex - 1) {
      const next = { ...pairs };
      for (const [from, to] of Object.entries(next)) {
        if (to === entryId) delete next[from];
      }
      next[pending.id] = entryId;
      onChange({ pairs: next });
      setPending(null);
      return;
    }
    if (pending?.id === entryId) {
      const next = { ...pairs };
      delete next[entryId];
      onChange({ pairs: next });
      setPending(null);
      return;
    }
    if (columnIndex === columns.length - 1) {
      // The last column cannot start a pair; clicking a matched entry there
      // removes its pair.
      const next = Object.fromEntries(
        Object.entries(pairs).filter(([, to]) => to !== entryId),
      );
      if (Object.keys(next).length !== Object.keys(pairs).length) {
        onChange({ pairs: next });
      }
      setPending(null);
      return;
    }
    if (columnIndex < columns.length - 1) {
      setPending({ column: columnIndex, id: entryId });
    }
  };

  return (
    <div className="space-y-3">
      <RichText value={config.prompt} languageCode={languageCode} />
      <div
        className={cn(
          "grid grid-cols-1 gap-3",
          columns.length === 2 && "md:grid-cols-2",
          columns.length >= 3 && "md:grid-cols-3",
        )}
      >
        {columns.map((column, columnIndex) => (
          <div key={column.id} className="min-w-0 space-y-2">
            {column.label && (
              <RichText
                value={column.label}
                languageCode={languageCode}
                className="text-sm text-slate-500"
              />
            )}
            {column.entries.map((entry) => {
              const active = pending?.id === entry.id;
              return (
                <button
                  key={entry.id}
                  type="button"
                  disabled={locked}
                  aria-pressed={active}
                  onClick={() => click(columnIndex, entry.id)}
                  className={cn(
                    "flex w-full items-center gap-2 rounded-md border px-2 py-1 text-start",
                    active
                      ? "border-primary-500 bg-primary-50"
                      : "border-slate-300 bg-white",
                  )}
                >
                  {marks.has(entry.id) && (
                    <span
                      aria-hidden="true"
                      className="w-5 shrink-0 text-xs text-slate-500"
                    >
                      {marks.get(entry.id)}
                    </span>
                  )}
                  <RichText value={entry.content} languageCode={languageCode} />
                  {marks.has(entry.id) && (
                    <span className="sr-only">
                      , matched, pair {marks.get(entry.id)}
                    </span>
                  )}
                </button>
              );
            })}
          </div>
        ))}
      </div>
    </div>
  );
}

/**
 * One number per chain of pairs, counted from the chain's first entry, so a
 * three-column chain (a→x, x→p) shows the same number on all three.
 */
export function chainMarks(pairs: Record<string, string>): Map<string, number> {
  const parent = new Map<string, string>();
  for (const [from, to] of Object.entries(pairs)) parent.set(to, from);
  const rootOf = (id: string) => {
    const seen = new Set<string>();
    let current = id;
    while (parent.has(current) && !seen.has(current)) {
      seen.add(current);
      current = parent.get(current)!;
    }
    return current;
  };
  const numbers = new Map<string, number>();
  const marks = new Map<string, number>();
  for (const [from, to] of Object.entries(pairs)) {
    const root = rootOf(from);
    if (!numbers.has(root)) numbers.set(root, numbers.size + 1);
    marks.set(from, numbers.get(root)!);
    marks.set(to, numbers.get(root)!);
  }
  return marks;
}

function cellMap(value: AnswerValue): Record<string, string> {
  const cells = value.cells;
  if (!cells || typeof cells !== "object") return {};
  const out: Record<string, string> = {};
  for (const [id, text] of Object.entries(cells as Record<string, unknown>)) {
    out[id] = String(text ?? "");
  }
  return out;
}

function withChartValues(
  stored: Record<string, string>,
  saved: Record<string, string>,
  config: GridConfig,
): Record<string, string> {
  const out = { ...stored };
  for (const [id, text] of Object.entries(saved)) {
    if (config.cells[id]?.state !== "blank" || id in out) continue;
    out[id] = text;
  }
  return out;
}

export function GridItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
  charts,
}: ItemBodyProps) {
  const config = useMemo(
    () => gridFromCharts(item.config, charts),
    [item.config, charts],
  );
  const saved = useMemo(
    () => savedChartCells(item.config, charts),
    [item.config, charts],
  );
  const stored = cellMap(value);
  const cells = withChartValues(stored, saved, config);
  const storedKey = JSON.stringify(stored);
  const savedKey = JSON.stringify(saved);

  useEffect(() => {
    if (locked) return;
    const shown = withChartValues(cellMap(value), saved, config);
    if (sameAnswer({ cells: cellMap(value) }, { cells: shown })) return;
    onChange({ ...value, cells: shown });
    // Seed chart cells the student already filled on another worksheet.
    // storedKey/savedKey re-run this once the sheet arrives, then stop.
  }, [locked, storedKey, savedKey, config, onChange, value, saved]);

  const write = (id: string, text: string) =>
    onChange({ cells: { ...cells, [id]: text } });

  // One tag for the chart rather than one under every cell.
  const vowelHint = !locked && fieldDirection(languageCode, "target").vowelHint;

  return (
    <div className="space-y-3">
      <RichText value={config.prompt} languageCode={languageCode} />
      {vowelHint && <VowelHint />}
      {config.columns.length > 0 && config.rows.length > 0 ? (
        <div className="flex flex-col gap-3 lg:flex-row">
          <div className="max-w-full min-w-0 overflow-x-auto">
            <table className="border-collapse text-sm">
              <thead>
                <tr>
                  <th className="border border-slate-200 bg-slate-50 p-2" />
                  {config.columns.map((column) => (
                    <th
                      key={column.id}
                      id={`grid-${item.id}-col-${column.id}`}
                      className="border border-slate-200 bg-slate-50 p-2 font-medium"
                    >
                      <RichText
                        value={column.label}
                        languageCode={languageCode}
                      />
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {config.rows.map((row) => (
                  <tr key={row.id}>
                    <th
                      id={`grid-${item.id}-row-${row.id}`}
                      className="border border-slate-200 bg-slate-50 p-2 text-start font-medium"
                    >
                      <RichText value={row.label} languageCode={languageCode} />
                    </th>
                    {config.columns.map((column) => {
                      const id = `${row.id}/${column.id}`;
                      return (
                        <td
                          key={id}
                          className="border border-slate-200 p-1 align-top"
                        >
                          <GridInput
                            id={id}
                            labelledBy={`grid-${item.id}-row-${row.id} grid-${item.id}-col-${column.id}`}
                            cell={config.cells[id]}
                            value={cells[id] ?? ""}
                            languageCode={languageCode}
                            fallbackLanguage={config.language}
                            locked={locked}
                            onChange={write}
                          />
                        </td>
                      );
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {(config.reference || config.notes.length > 0) && (
            <div className="min-w-0 space-y-2 lg:w-56">
              {config.reference && (
                <RichText
                  value={config.reference}
                  languageCode={languageCode}
                />
              )}
              {config.notes.map((note, index) => (
                <RichText
                  key={index}
                  value={note}
                  languageCode={languageCode}
                />
              ))}
            </div>
          )}
        </div>
      ) : (
        <CellList
          cells={config.cells}
          values={cells}
          languageCode={languageCode}
          fallbackLanguage={config.language}
          locked={locked}
          onChange={write}
          reference={config.reference}
        />
      )}
    </div>
  );
}

function CellList({
  cells,
  values,
  languageCode,
  fallbackLanguage,
  locked,
  onChange,
  reference,
}: {
  cells: Record<string, GridCell>;
  values: Record<string, string>;
  languageCode: string;
  fallbackLanguage: string;
  locked?: boolean;
  onChange: (id: string, text: string) => void;
  reference: GridConfig["reference"];
}) {
  const ids = Object.keys(cells);
  if (ids.length === 0 && !reference) return null;
  return (
    <div className="space-y-2">
      {ids.map((id) => (
        <label key={id} className="block text-sm">
          <span className="text-slate-500">{id}</span>
          <GridInput
            id={id}
            cell={cells[id]}
            value={values[id] ?? ""}
            languageCode={languageCode}
            fallbackLanguage={fallbackLanguage}
            locked={locked}
            onChange={onChange}
          />
        </label>
      ))}
      {reference && <RichText value={reference} languageCode={languageCode} />}
    </div>
  );
}

function GridInput({
  id,
  labelledBy,
  cell,
  value,
  languageCode,
  fallbackLanguage,
  locked,
  onChange,
}: {
  id: string;
  labelledBy?: string;
  cell: GridCell | undefined;
  value: string;
  languageCode: string;
  fallbackLanguage: string;
  locked?: boolean;
  onChange: (id: string, text: string) => void;
}) {
  if (!cell || cell.state === "disabled") {
    return <span className="block h-8 bg-slate-100" />;
  }
  if (cell.state === "given") {
    return <RichText value={cell.text} languageCode={languageCode} />;
  }
  if (cell.input === "dropdown") {
    return (
      <select
        className="w-full min-w-24 rounded-md border border-slate-300 bg-white px-2 py-1"
        aria-labelledby={labelledBy}
        value={value}
        disabled={locked}
        onChange={(event) => onChange(id, event.target.value)}
      >
        <option value="" />
        {cell.options.map((option) => (
          <option key={option.id} value={option.id}>
            {plainText(option.text)}
          </option>
        ))}
      </select>
    );
  }
  return (
    <LanguageField
      languageCode={languageCode}
      answerLanguage={cell.language || fallbackLanguage}
      value={value}
      labelledBy={labelledBy}
      locked={locked}
      onChange={(text) => onChange(id, text)}
    />
  );
}

function asSelections(value: AnswerValue): PassageSelection[] {
  if (!Array.isArray(value.selections)) return [];
  return value.selections.flatMap((selection) => {
    if (!selection || typeof selection !== "object") return [];
    const row = selection as { label?: unknown; unit?: unknown };
    if (typeof row.unit !== "number") return [];
    return [
      { label: typeof row.label === "string" ? row.label : "", unit: row.unit },
    ];
  });
}

function toggleSelection(
  current: PassageSelection[],
  label: string,
  unit: number,
  max?: number,
): PassageSelection[] {
  const same = current.findIndex(
    (selection) => selection.unit === unit && selection.label === label,
  );
  if (same >= 0) return current.filter((_, index) => index !== same);
  const without = current.filter((selection) => selection.unit !== unit);
  if (max && without.length >= max) return current;
  return [...without, { label, unit }];
}

export function SelectItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
  passages,
}: ItemBodyProps) {
  const config = selectConfig(item.config);
  const passageId = config.passageId ?? item.passageId;
  const passage = passages.find((itemPassage) => itemPassage.id === passageId);
  const selections = asSelections(value);
  const colors = labelColorMap(config.labels);
  const [label, setLabel] = useState(config.labels[0]?.id ?? "");

  return (
    <div className="space-y-3">
      <RichText value={config.prompt} languageCode={languageCode} />
      {config.labels.length > 0 && (
        <div className="flex flex-wrap items-center gap-2">
          {config.labels.map((itemLabel) => (
            <button
              key={itemLabel.id}
              type="button"
              aria-pressed={label === itemLabel.id}
              className={cn(
                "rounded px-2 py-1 text-sm",
                colors[itemLabel.id],
                label === itemLabel.id && "ring-2 ring-slate-700",
              )}
              onClick={() => setLabel(itemLabel.id)}
            >
              {itemLabel.name}
            </button>
          ))}
          {config.maxSelections && (
            <span className="text-sm text-slate-500">
              {selections.length}/{config.maxSelections}
            </span>
          )}
        </div>
      )}
      {passage ? (
        <PassageView
          passage={passage}
          unit={config.unit}
          selections={selections}
          labelColors={colors}
          labelNames={Object.fromEntries(
            config.labels.map((itemLabel) => [itemLabel.id, itemLabel.name]),
          )}
          maxSelections={config.maxSelections}
          locked={locked}
          onToggle={(unit) =>
            onChange({
              selections: toggleSelection(
                selections,
                label,
                unit,
                config.maxSelections,
              ),
            })
          }
          id={`passage-${passage.id}-item-${item.id}`}
        />
      ) : null}
    </div>
  );
}

function passageFor(
  passages: StudentPassage[],
  id: number | undefined,
): StudentPassage | undefined {
  if (!id) return undefined;
  return passages.find((passage) => passage.id === id);
}

function childUsesPassage(
  children: StudentItem[] | undefined,
  passageId?: number,
) {
  if (!passageId) return false;
  return (children ?? []).some((child) => {
    if (child.type !== "select") return false;
    return (
      (selectConfig(child.config).passageId ?? child.passageId) === passageId
    );
  });
}

export function GroupItem({
  item,
  languageCode,
  passages,
  childItems,
  renderChild,
}: ItemBodyProps) {
  const config = groupConfig(item.config);
  const passageId = config.passageId ?? item.passageId;
  const passage = passageFor(passages, passageId);
  const showPassage = passage && !childUsesPassage(childItems, passageId);
  return (
    <div>
      <div
        className={cn(
          "rounded-lg border border-slate-200 bg-slate-50 p-4",
          // Below the nav and the progress bar.
          config.layout === "sticky" &&
            "sticky top-[calc(var(--app-header-height,4rem)+4rem)] z-10",
        )}
        aria-label={config.pictureFacts}
      >
        {config.personCue && <PersonCueBadge cue={config.personCue} />}
        <RichText
          value={config.stimulus}
          languageCode={languageCode}
          imageAltFallback={config.pictureFacts}
        />
        {config.legend.length > 0 && (
          <ul className="mt-3 flex flex-wrap gap-3">
            {config.legend.map((entry) => (
              <li key={entry.name} className="flex items-center gap-2 text-sm">
                <span className="rounded border border-slate-200 bg-white px-1.5">
                  {entry.name}
                </span>
                <RichText value={entry.label} languageCode={languageCode} />
              </li>
            ))}
          </ul>
        )}
        {showPassage && (
          <div className="mt-3">
            <PassageView passage={passage} id={`passage-${passage.id}-group`} />
          </div>
        )}
      </div>
      <div
        className={cn(
          "mt-4 flex flex-col gap-4",
          config.layout === "columns" && "md:grid md:grid-cols-2",
        )}
      >
        {(childItems ?? []).map((child) => (
          <div key={child.id} className="min-w-0">
            {renderChild?.(child)}
          </div>
        ))}
      </div>
    </div>
  );
}

export function renderStructured(props: ItemBodyProps): ReactNode | undefined {
  switch (props.item.type) {
    case "choice":
      return <ChoiceItem {...props} />;
    case "match":
      return <MatchItem {...props} />;
    case "grid":
      return <GridItem {...props} />;
    case "select":
      return <SelectItem {...props} />;
    case "group":
      return <GroupItem {...props} />;
    default:
      return undefined;
  }
}

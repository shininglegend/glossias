import { useMemo, useState } from "react";
import Button from "~/components/ui/Button";
import { cn } from "~/lib/cn";
import { worksheetDirection } from "~/lib/worksheets/student/direction";
import {
  hideVowels,
  passageLines,
  unitsFor,
  type SelectionUnit,
} from "~/lib/worksheets/student/passage";
import type { StudentPassage } from "~/types/worksheetStudent";

const LABEL_COLORS = [
  "bg-amber-200",
  "bg-sky-200",
  "bg-emerald-200",
  "bg-rose-200",
  "bg-violet-200",
  "bg-orange-200",
];

export interface PassageSelection {
  label: string;
  unit: number;
}

interface PassageViewProps {
  passage: StudentPassage;
  unit?: SelectionUnit;
  selections?: PassageSelection[];
  activeLabel?: string;
  labelColors?: Record<string, string>;
  maxSelections?: number;
  locked?: boolean;
  onToggle?: (unit: number) => void;
  id?: string;
}

/** Numbered passage. Select items toggle words or lines; other views are read-only. */
export function PassageView({
  passage,
  unit = "word",
  selections = [],
  activeLabel = "",
  labelColors,
  maxSelections,
  locked,
  onToggle,
  id,
}: PassageViewProps) {
  const [vowels, setVowels] = useState(true);
  const lines = useMemo(() => passageLines(passage.lines), [passage.lines]);
  const units = useMemo(() => unitsFor(lines, unit), [lines, unit]);
  const dir = worksheetDirection(passage.languageCode || "he");
  const interactive = !!onToggle && !locked;
  const show = (text: string) => (vowels ? text : hideVowels(text));

  const selected = (unitIndex: number) =>
    selections.find(
      (selection) =>
        selection.unit === unitIndex && selection.label === activeLabel,
    );

  const colorFor = (unitIndex: number) => {
    const hit = selections.find((selection) => selection.unit === unitIndex);
    if (!hit) return undefined;
    return labelColors?.[hit.label] ?? "bg-amber-200";
  };

  return (
    <section
      id={id}
      className="min-w-0 rounded-lg border border-slate-200 bg-white p-3"
      aria-label={passage.name}
    >
      <div className="mb-2 flex items-center justify-between gap-2">
        <h3 className="text-sm font-medium text-slate-700">{passage.name}</h3>
        <Button
          type="button"
          size="sm"
          variant={vowels ? "secondary" : "outline"}
          aria-pressed={vowels}
          onClick={() => setVowels((on) => !on)}
        >
          Vowels
        </Button>
      </div>
      {passage.storyId && lines.length === 0 ? (
        <p className="text-sm text-slate-600">
          This passage follows the linked story.
        </p>
      ) : (
        <div dir={dir} lang={passage.languageCode} className="space-y-1">
          {lines.map((line, lineIndex) => (
            <div key={line.label + lineIndex} className="flex gap-3">
              <span className="w-8 shrink-0 text-sm text-slate-400">
                {line.label}
              </span>
              <span className="min-w-0">
                {unit === "line" ? (
                  <UnitButton
                    text={show(line.text || line.tokens.join(" "))}
                    selected={!!selected(lineIndex)}
                    color={colorFor(lineIndex)}
                    disabled={
                      !interactive ||
                      atMax(selections, maxSelections, !!selected(lineIndex))
                    }
                    onClick={
                      interactive ? () => onToggle?.(lineIndex) : undefined
                    }
                  />
                ) : (
                  units
                    .filter((item) => item.lineIndex === lineIndex)
                    .map((item) => (
                      <UnitButton
                        key={item.index}
                        text={show(item.text)}
                        selected={!!selected(item.index)}
                        color={colorFor(item.index)}
                        disabled={
                          !interactive ||
                          atMax(
                            selections,
                            maxSelections,
                            !!selected(item.index),
                          )
                        }
                        onClick={
                          interactive ? () => onToggle?.(item.index) : undefined
                        }
                      />
                    ))
                )}
              </span>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}

function atMax(
  selections: PassageSelection[],
  max: number | undefined,
  already: boolean,
): boolean {
  if (already || !max) return false;
  return selections.length >= max;
}

function UnitButton({
  text,
  selected,
  color,
  disabled,
  onClick,
}: {
  text: string;
  selected: boolean;
  color?: string;
  disabled: boolean;
  onClick?: () => void;
}) {
  if (!onClick) {
    return <span className="mx-0.5">{text} </span>;
  }
  return (
    <button
      type="button"
      disabled={disabled && !selected}
      aria-pressed={selected}
      onClick={onClick}
      className={cn(
        "mx-0.5 rounded px-0.5 hover:bg-slate-100 disabled:hover:bg-transparent",
        selected && (color ?? "bg-amber-200"),
      )}
    >
      {text}
    </button>
  );
}

export function labelColorMap(
  labels: { id: string }[],
): Record<string, string> {
  const colors: Record<string, string> = { "": LABEL_COLORS[0] };
  labels.forEach((label, index) => {
    colors[label.id] = LABEL_COLORS[index % LABEL_COLORS.length];
  });
  return colors;
}

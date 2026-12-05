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
  labelColors?: Record<string, string>;
  /** Label id to name, so a selected unit announces its label. */
  labelNames?: Record<string, string>;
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
  labelColors,
  labelNames,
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

  // A unit chosen under any label counts as selected: it is shown in that
  // label's colour, announced as pressed with the label's name, and stays
  // clickable at the limit (clicking relabels it to the active label).
  const hitFor = (unitIndex: number) =>
    selections.find((selection) => selection.unit === unitIndex);

  const unitProps = (unitIndex: number) => {
    const hit = hitFor(unitIndex);
    return {
      selected: !!hit,
      color: hit ? (labelColors?.[hit.label] ?? "bg-amber-200") : undefined,
      labelName: hit && hit.label ? labelNames?.[hit.label] : undefined,
      disabled: !interactive || atMax(selections, maxSelections, !!hit),
      onClick: interactive ? () => onToggle?.(unitIndex) : undefined,
    };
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
                    {...unitProps(lineIndex)}
                  />
                ) : (
                  units
                    .filter((item) => item.lineIndex === lineIndex)
                    .map((item) => (
                      <UnitButton
                        key={item.index}
                        text={show(item.text)}
                        {...unitProps(item.index)}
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
  labelName,
  disabled,
  onClick,
}: {
  text: string;
  selected: boolean;
  color?: string;
  labelName?: string;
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
      aria-label={labelName ? `${text}, ${labelName}` : undefined}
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

import type { ReactNode } from "react";
import { cn } from "~/lib/cn";
import Button from "~/components/ui/Button";
import {
  formatPoints,
  hasAnswer,
  isCheckable,
  isItemLocked,
  isSubmitted,
  responseFor,
} from "~/lib/worksheets/student/answers";
import type {
  AnswerValue,
  ItemOutcome,
  StudentItem,
  StudentPassage,
  StudentSheet,
} from "~/types/worksheetStudent";
import { ItemBody } from "./ItemBody";
import { ItemFeedback } from "./ItemFeedback";

interface ItemCardProps {
  item: StudentItem;
  sheet: StudentSheet;
  value: AnswerValue;
  outcome?: ItemOutcome;
  checking: boolean;
  passages: StudentPassage[];
  childItems?: StudentItem[];
  onChange: (itemId: number, value: AnswerValue) => void;
  onCheck: (itemId: number) => void;
  renderChild: (item: StudentItem) => ReactNode;
}

function borderFor(state: string | undefined): string {
  switch (state) {
    case "correct":
      return "border-emerald-300";
    case "partial":
      return "border-amber-300";
    case "incorrect":
      return "border-rose-300";
    default:
      return "border-slate-200";
  }
}

export function ItemCard({
  item,
  sheet,
  value,
  outcome,
  checking,
  passages,
  childItems,
  onChange,
  onCheck,
  renderChild,
}: ItemCardProps) {
  const response = responseFor(sheet.responses, item.id);
  const locked = isItemLocked(
    item,
    response,
    sheet.settings,
    sheet.score,
    sheet.window,
  );
  const body = (
    <ItemBody
      item={item}
      languageCode={sheet.worksheet.languageCode}
      value={value}
      onChange={(next) => onChange(item.id, next)}
      locked={locked}
      passages={passages}
      charts={sheet.charts}
      childItems={childItems}
      renderChild={renderChild}
    />
  );

  if (item.type === "group") {
    return <section id={`item-${item.id}`}>{body}</section>;
  }

  const perItem =
    sheet.settings.feedback === "per_item" &&
    isCheckable(item) &&
    !isSubmitted(sheet.score) &&
    !sheet.window.closed;
  const state = outcome?.state ?? response?.state;
  const checksLeft =
    outcome?.checksLeft ??
    Math.max(0, sheet.settings.checksPerItem - (response?.checksUsed ?? 0));
  const pointLabel =
    item.points > 0
      ? `${formatPoints(item.points)} ${item.points === 1 ? "pt" : "pts"}`
      : null;

  return (
    <article
      id={`item-${item.id}`}
      className={cn(
        "min-w-0 rounded-lg border bg-white p-4",
        borderFor(state === "saved" ? undefined : state),
      )}
    >
      <header className="mb-3 flex items-center justify-between gap-2">
        {pointLabel && (
          <span className="text-sm text-slate-500">{pointLabel}</span>
        )}
        <span className="ms-auto flex items-center gap-2">
          {perItem && (response?.checksUsed ?? 0) > 0 && (
            <span className="text-xs text-slate-500">
              {checksLeft} {checksLeft === 1 ? "check" : "checks"} left
            </span>
          )}
          {perItem && (
            <Button
              type="button"
              size="sm"
              disabled={locked || checking || !hasAnswer(item.type, value)}
              onClick={() => onCheck(item.id)}
            >
              {checking ? "Checking…" : "Check"}
            </Button>
          )}
        </span>
      </header>
      {body}
      <ItemFeedback
        item={item}
        response={response}
        outcome={outcome}
        languageCode={sheet.worksheet.languageCode}
      />
    </article>
  );
}

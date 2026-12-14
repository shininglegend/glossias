import type { KeyboardEvent, ReactNode } from "react";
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
import { checkHint } from "~/lib/worksheets/student/progress";
import { responseConfig } from "~/lib/worksheets/student/config";
import { answerDirection } from "~/lib/worksheets/student/direction";
import { ItemBody } from "./ItemBody";
import { ItemFeedback } from "./ItemFeedback";
import { StepBadge } from "./Progress";

interface ItemCardProps {
  item: StudentItem;
  sheet: StudentSheet;
  value: AnswerValue;
  outcome?: ItemOutcome;
  checking: boolean;
  /** The item's number among the sheet's activities. */
  step?: number;
  /** Whether the item has an answer. */
  answered?: boolean;
  passages: StudentPassage[];
  childItems?: StudentItem[];
  onChange: (itemId: number, value: AnswerValue) => void;
  onCheck: (itemId: number) => void;
  renderChild: (item: StudentItem) => ReactNode;
  className?: string;
}

/** A soft surface tint for a graded state; the feedback panel names it. */
const SURFACE: Record<string, string> = {
  correct: "bg-emerald-50/40 ring-emerald-900/10",
  partial: "bg-amber-50/40 ring-amber-900/10",
};
const DEFAULT_SURFACE = "bg-white ring-slate-900/5";

export function ItemCard({
  item,
  sheet,
  value,
  outcome,
  checking,
  step,
  answered = false,
  passages,
  childItems,
  onChange,
  onCheck,
  renderChild,
  className,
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
    return (
      <section id={`item-${item.id}`} className={className}>
        {body}
      </section>
    );
  }
  // Instructions lead into the steps after them: text on the page, no card.
  if (item.type === "instruction") {
    return (
      <div
        id={`item-${item.id}`}
        className={cn("px-1 pt-2 text-slate-700", className)}
      >
        {body}
      </div>
    );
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

  const checkNote =
    perItem && (response?.checksUsed ?? 0) > 0
      ? checksLeft === 0
        ? "No checks left"
        : `${checksLeft} ${checksLeft === 1 ? "check" : "checks"} left`
      : null;
  const showCheck = perItem && checksLeft > 0;

  const answerReady = hasAnswer(item.type, value);
  const wrong = state === "partial" || state === "incorrect";
  // A correct check finishes a step; elsewhere an answer does.
  const done = state === "correct" || (answered && !perItem && !wrong);
  const hintId = `item-${item.id}-check-hint`;
  const showFooter = showCheck || checkNote || pointLabel;
  const canCheck = showCheck && !locked && !checking && answerReady;
  // A Hebrew answer reads from the right, so its Check sits there too.
  const footerDir = answerDirection(item, sheet.worksheet.languageCode);
  const multiline =
    item.type === "response" &&
    ["sentence", "paragraph"].includes(responseConfig(item.config).size);
  const shortcut = multiline ? `${modKey()} Enter` : "Enter";

  const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
    if (event.key !== "Enter" || event.nativeEvent.isComposing) return;
    const target = event.target as HTMLElement;
    const field = isTextField(target);
    const withMod = event.metaKey || event.ctrlKey;
    // Enter in a one-line box, or Cmd/Ctrl+Enter anywhere in the card.
    // A plain Enter in a textarea is a new line.
    if (!(field === "line" && !event.shiftKey) && !withMod) return;
    const card = event.currentTarget;
    const boxes = editableFields(card);
    const index = boxes.indexOf(target);
    // Enter walks through a card's blanks; the last one checks.
    if (!withMod && index >= 0 && index < boxes.length - 1) {
      event.preventDefault();
      boxes[index + 1].focus();
      return;
    }
    if (canCheck) {
      event.preventDefault();
      onCheck(item.id);
      return;
    }
    // A finished step: Enter moves on to the next one.
    if (locked || !showCheck) {
      const next = nextEditableField(card);
      if (next) {
        event.preventDefault();
        next.focus();
        next.scrollIntoView({ behavior: "smooth", block: "center" });
      }
    }
  };

  return (
    <article
      id={`item-${item.id}`}
      className={cn(
        "flex min-w-0 scroll-mt-32 gap-4 rounded-xl p-5 shadow-sm ring-1 transition-colors duration-300",
        (state && SURFACE[state]) || DEFAULT_SURFACE,
        className,
      )}
      onKeyDown={onKeyDown}
    >
      {/* The step number runs down a rail beside the work. */}
      {step != null && (
        <div className="pt-0.5">
          <StepBadge step={step} done={done} />
        </div>
      )}
      <div className="min-w-0 flex-1">
        {body}
        {/* Check (or why it is not ready), the checks left, the points and
            the verdict share one line under the answer. */}
        {showFooter && (
          <div
            dir={footerDir}
            className="mt-4 flex flex-wrap items-center gap-x-3 gap-y-2 text-xs text-slate-500"
          >
            {showCheck && (
              <Button
                type="button"
                size="sm"
                // Slate until there is an answer: the primary blue is kept
                // for a Check that will do something.
                variant={answerReady ? "primary" : "secondary"}
                className="px-4 transition-[background-color,box-shadow,transform] enabled:hover:shadow-md enabled:active:translate-y-px"
                aria-describedby={hintId}
                aria-keyshortcuts={
                  multiline ? "Meta+Enter Control+Enter" : "Enter"
                }
                disabled={!canCheck}
                onClick={() => onCheck(item.id)}
              >
                {checking ? "Checking…" : "Check"}
              </Button>
            )}
            {showCheck && !locked && (
              <span id={hintId} dir="ltr">
                {answerReady ? (
                  <>
                    or press{" "}
                    <kbd className="rounded border border-slate-300 bg-white px-1.5 py-0.5 font-sans text-[0.7rem] font-medium text-slate-600 shadow-[0_1px_0_rgb(0_0_0/0.08)]">
                      {shortcut}
                    </kbd>
                  </>
                ) : (
                  checkHint(item.type)
                )}
              </span>
            )}
            {checkNote && <span dir="ltr">{checkNote}</span>}
            {pointLabel && (
              <span className="ms-auto font-medium tabular-nums">
                <bdi dir="ltr">{pointLabel}</bdi>
              </span>
            )}
          </div>
        )}
        <ItemFeedback
          item={item}
          response={response}
          outcome={outcome}
          languageCode={sheet.worksheet.languageCode}
        />
      </div>
    </article>
  );
}

const TEXT_INPUTS = new Set(["text", "search", "number", ""]);

function isTextField(element: HTMLElement): "line" | "area" | null {
  if (element instanceof HTMLTextAreaElement) return "area";
  if (element instanceof HTMLInputElement && TEXT_INPUTS.has(element.type)) {
    return "line";
  }
  return null;
}

/** A card's answer boxes a student can still type in, in page order. */
function editableFields(card: HTMLElement): HTMLElement[] {
  return Array.from(
    card.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>(
      "input, textarea",
    ),
  ).filter((box) => isTextField(box) && !box.readOnly && !box.disabled);
}

/** The first open answer box in a later card. */
function nextEditableField(card: HTMLElement): HTMLElement | undefined {
  const cards = Array.from(
    document.querySelectorAll<HTMLElement>("article[id^='item-']"),
  );
  for (const later of cards.slice(cards.indexOf(card) + 1)) {
    const box = editableFields(later)[0];
    if (box) return box;
  }
  return undefined;
}

function modKey(): string {
  return typeof navigator !== "undefined" &&
    /Mac|iPhone|iPad/.test(navigator.userAgent)
    ? "⌘"
    : "Ctrl";
}

import { cn } from "~/lib/cn";
import { formatPoints } from "~/lib/worksheets/student/answers";
import { scriptDirection } from "~/lib/worksheets/student/direction";
import {
  feedbackLines,
  keyLines,
  verdictLabel,
} from "~/lib/worksheets/student/feedback";
import type {
  ItemOutcome,
  StoredResponse,
  StudentItem,
} from "~/types/worksheetStudent";

interface ItemFeedbackProps {
  item: StudentItem;
  response?: StoredResponse;
  outcome?: ItemOutcome;
  languageCode: string;
}

/** Right/wrong, the fully marked answer, slips, and any AI or teacher comment. */
export function ItemFeedback({
  item,
  response,
  outcome,
  languageCode,
}: ItemFeedbackProps) {
  const state = outcome?.state ?? response?.state;
  const label = verdictLabel(state, response?.verdictSource);
  if (!label) return null;
  const pending = state === "pending_ai" || state === "pending_teacher";
  const points = outcome?.points ?? response?.pointsAwarded;
  const lines = feedbackLines(outcome?.parts, outcome?.reason);
  const answers = keyLines(item.type, item.answerKey, item.config);
  const comment = response?.feedback?.trim();
  const tone =
    state === "correct"
      ? "bg-emerald-100/50 text-emerald-950"
      : state === "partial"
        ? "bg-amber-100/50 text-amber-950"
        : state === "incorrect"
          ? "bg-rose-50/80 text-slate-800"
          : "bg-slate-100/70 text-slate-700";

  return (
    <div
      className={cn(
        "mt-4 rounded-lg px-3.5 py-2.5 text-sm motion-safe:animate-rise-in",
        tone,
      )}
    >
      <p className="font-medium">
        {label}
        {!pending && typeof points === "number" && (
          <span className="ms-2 font-normal">
            {formatPoints(points)} / {formatPoints(item.points)}
          </span>
        )}
      </p>
      {lines.length > 0 && (
        <ul className="mt-1 list-disc ps-4">
          {lines.map((line) => (
            <li key={line}>{line}</li>
          ))}
        </ul>
      )}
      {answers.length > 0 && state !== "correct" && (
        <p className="mt-2 text-xs font-medium uppercase tracking-wide opacity-70">
          {answers.length === 1 ? "Answer" : "Answers"}
        </p>
      )}
      {answers.length > 0 && (
        <ul className={cn("space-y-1", state === "correct" && "mt-2")}>
          {answers.map((answer) => (
            <li key={answer}>
              <bdi
                dir={scriptDirection(
                  answer,
                  languageCode === "he" ? "rtl" : "ltr",
                )}
                lang={languageCode}
                className={languageCode === "he" ? "text-[1.2em]" : undefined}
              >
                {answer}
              </bdi>
            </li>
          ))}
        </ul>
      )}
      {comment && <p className="mt-2">{comment}</p>}
    </div>
  );
}

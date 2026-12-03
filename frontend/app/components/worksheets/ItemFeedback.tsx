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
      ? "border-emerald-200 bg-emerald-50 text-emerald-900"
      : state === "partial"
        ? "border-amber-200 bg-amber-50 text-amber-950"
        : state === "incorrect"
          ? "border-rose-200 bg-rose-50 text-rose-950"
          : "border-slate-200 bg-slate-50 text-slate-700";

  return (
    <div className={cn("mt-3 rounded-md border px-3 py-2 text-sm", tone)}>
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
      {answers.length > 0 && (
        <ul className="mt-2 space-y-1">
          {answers.map((answer) => (
            <li key={answer}>
              <bdi
                dir={scriptDirection(
                  answer,
                  languageCode === "he" ? "rtl" : "ltr",
                )}
                lang={languageCode}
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

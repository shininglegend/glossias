import { useCallback, useEffect, useId, useState } from "react";
import { Link } from "react-router";
import Badge from "~/components/ui/Badge";
import Button from "~/components/ui/Button";
import { Card, CardContent } from "~/components/ui/Card";
import Input from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import Textarea from "~/components/ui/Textarea";
import { pointLossMessage } from "~/components/worksheets/editor/useEditorDoc";
import {
  acceptedAnswers,
  answerLanguageOf,
  answerLines,
  canPromote,
  confidenceLabel,
  reviewRows,
  studentLabels,
  type ReviewRow,
} from "~/lib/worksheets/review";
import { promptOf } from "~/lib/worksheets/student/config";
import { fieldDirection } from "~/lib/worksheets/student/direction";
import {
  EditorRequestError,
  useWorksheetEditorApi,
  type ReviewGroup,
  type ReviewQueue as Queue,
  type ReviewVerdict,
} from "~/services/worksheetEditorApi";
import { requestErrorMessage } from "~/services/worksheetRequest";
import { RichText } from "./RichText";

/**
 * The teacher review queue (W7): every answer waiting on the teacher,
 * grouped by item so one question is graded across the class at once.
 */
export default function ReviewQueue({ worksheetId }: { worksheetId: number }) {
  const api = useWorksheetEditorApi();
  const [queue, setQueue] = useState<Queue | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setQueue(await api.reviewQueue(worksheetId));
      setError(null);
    } catch (err) {
      setError(requestErrorMessage(err, "Could not load the review queue"));
    }
  }, [api, worksheetId]);

  useEffect(() => {
    void load();
  }, [load]);

  async function submit(
    itemId: number,
    verdict: ReviewVerdict,
    confirmPointLoss = false,
  ): Promise<boolean> {
    try {
      const applied = await api.applyReview(
        itemId,
        [verdict],
        confirmPointLoss,
      );
      setError(null);
      setNotice(
        applied.promoted
          ? `Added to the accepted answers and regraded ${applied.graded} ${applied.graded === 1 ? "answer" : "answers"}.`
          : "Grade saved.",
      );
      // A promoted answer can settle other students' answers too.
      await load();
      return true;
    } catch (err) {
      if (
        err instanceof EditorRequestError &&
        err.pointLoss &&
        !confirmPointLoss &&
        window.confirm(
          `${pointLossMessage(err.pointLoss)} Save this grade anyway?`,
        )
      ) {
        return submit(itemId, verdict, true);
      }
      setNotice(null);
      setError(requestErrorMessage(err, "Could not save the grade"));
      return false;
    }
  }

  const header = (
    <div className="flex flex-wrap items-center gap-2">
      <h1 className="text-lg font-semibold">
        Review queue
        {queue && (
          <span className="ml-2 font-normal text-slate-600">
            {queue.code} {queue.title}
          </span>
        )}
      </h1>
      <Link
        className="text-sm text-primary-700 underline"
        to={`/admin/worksheets/${worksheetId}`}
      >
        Back to the editor
      </Link>
    </div>
  );

  if (!queue) {
    return (
      <div className="flex flex-col gap-3">
        {header}
        {error ? (
          <div role="alert" className="flex items-center gap-2 text-sm">
            <span className="text-rose-700">{error}</span>
            <Button
              type="button"
              size="sm"
              variant="secondary"
              onClick={() => void load()}
            >
              Retry
            </Button>
          </div>
        ) : (
          <p className="text-sm text-slate-600">Loading review queue</p>
        )}
      </div>
    );
  }

  const labels = studentLabels(queue.groups);

  return (
    <div className="flex flex-col gap-3">
      {header}
      {error && (
        <p role="alert" className="text-sm text-rose-700">
          {error}
        </p>
      )}
      {notice && (
        <p role="status" className="text-sm text-emerald-700">
          {notice}
        </p>
      )}
      {queue.groups.length === 0 ? (
        <p className="text-sm text-slate-600">
          Nothing is waiting for review. Answers the AI is unsure of and
          teacher-graded items appear here.
        </p>
      ) : (
        queue.groups.map((group) => (
          <ReviewItemCard
            key={group.itemId}
            group={group}
            languageCode={queue.languageCode}
            labels={labels}
            onVerdict={(verdict) => submit(group.itemId, verdict)}
          />
        ))
      )}
    </div>
  );
}

function ReviewItemCard({
  group,
  languageCode,
  labels,
  onVerdict,
}: {
  group: ReviewGroup;
  languageCode: string;
  labels: Map<string, string>;
  onVerdict: (verdict: ReviewVerdict) => Promise<boolean>;
}) {
  const rows = reviewRows(group);
  const accepted = acceptedAnswers(group.type, group.answerKey).filter(Boolean);
  const field = fieldDirection(
    languageCode,
    answerLanguageOf(group.type, group.config),
  );
  return (
    <Card>
      <CardContent className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <span className="font-semibold">Item {group.position + 1}</span>
          <Badge>{group.type}</Badge>
          <span className="text-slate-600">
            {group.points} {group.points === 1 ? "pt" : "pts"}
          </span>
          <span className="text-slate-600">{rows.length} waiting</span>
        </div>
        <RichText value={promptOf(group.config)} languageCode={languageCode} />
        {accepted.length > 0 && (
          <p className="text-sm text-slate-600">
            Accepted:{" "}
            <span dir={field.dir} lang={field.lang}>
              {accepted.join(" · ")}
            </span>
          </p>
        )}
        <ul className="flex flex-col gap-3">
          {rows.map((row) => (
            <ReviewAnswerRow
              key={row.userId}
              group={group}
              row={row}
              label={labels.get(row.userId) ?? row.userId}
              dir={field.dir}
              lang={field.lang}
              onVerdict={onVerdict}
            />
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}

function ReviewAnswerRow({
  group,
  row,
  label,
  dir,
  lang,
  onVerdict,
}: {
  group: ReviewGroup;
  row: ReviewRow;
  label: string;
  dir: "rtl" | "ltr";
  lang: string;
  onVerdict: (verdict: ReviewVerdict) => Promise<boolean>;
}) {
  const id = useId();
  const [feedback, setFeedback] = useState("");
  const [points, setPoints] = useState("");
  const [promote, setPromote] = useState(false);
  const [busy, setBusy] = useState(false);
  const { answer } = row;
  const lines = answerLines(group.type, group.config, answer.value);
  const written = group.type === "response" || group.type === "cloze";
  const promotable = canPromote(group.type, answer.value);
  const partial = Number(points);
  const partialValid =
    points.trim() !== "" &&
    Number.isFinite(partial) &&
    partial >= 0 &&
    partial <= group.points;

  async function send(verdict: ReviewVerdict["verdict"]) {
    setBusy(true);
    await onVerdict({
      userId: row.userId,
      verdict,
      feedback: feedback.trim() || undefined,
      points: verdict === "partial" ? partial : undefined,
      promote: verdict === "accept" && promote ? true : undefined,
    });
    // On success the row usually leaves the queue; on failure the inputs stay.
    setBusy(false);
  }

  return (
    <li
      className="flex flex-col gap-2 rounded-md border border-slate-200 p-3"
      aria-label={`${label}'s answer`}
    >
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span className="font-medium" title={row.userId}>
          {label}
        </span>
        {answer.state === "pending_ai" ? (
          <Badge variant="warning">AI grading did not finish</Badge>
        ) : answer.aiConfidence != null ? (
          <Badge variant="warning">
            AI unsure ({confidenceLabel(answer.aiConfidence)} confident)
          </Badge>
        ) : (
          <Badge variant="muted">Needs a teacher grade</Badge>
        )}
      </div>
      <div
        className="rounded bg-slate-50 px-3 py-2 text-base"
        dir={written ? dir : "auto"}
        lang={written ? lang : undefined}
      >
        {lines.some(Boolean) ? (
          lines.map((line, index) => <p key={index}>{line || "—"}</p>)
        ) : (
          <p className="text-slate-500">(blank)</p>
        )}
      </div>
      {answer.feedback && (
        <p className="text-sm text-slate-700">
          <span className="font-medium">AI feedback:</span> {answer.feedback}
        </p>
      )}
      <div>
        <Label htmlFor={`${id}-feedback`}>Feedback to the student</Label>
        <Textarea
          id={`${id}-feedback`}
          rows={2}
          maxLength={2000}
          value={feedback}
          onChange={(event) => setFeedback(event.target.value)}
        />
      </div>
      <div className="flex flex-wrap items-end gap-2">
        <Button
          type="button"
          size="sm"
          disabled={busy}
          onClick={() => void send("accept")}
        >
          Accept
        </Button>
        <div className="flex items-end gap-1">
          <div className="w-24">
            <Label htmlFor={`${id}-points`}>Points</Label>
            <Input
              id={`${id}-points`}
              type="number"
              min={0}
              max={group.points}
              step="any"
              value={points}
              onChange={(event) => setPoints(event.target.value)}
            />
          </div>
          <Button
            type="button"
            size="sm"
            variant="secondary"
            disabled={busy || !partialValid}
            onClick={() => void send("partial")}
          >
            Partial
          </Button>
        </div>
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={busy}
          onClick={() => void send("reject")}
        >
          Reject
        </Button>
        {promotable && (
          <label className="flex items-center gap-1 text-sm">
            <input
              type="checkbox"
              checked={promote}
              onChange={(event) => setPromote(event.target.checked)}
            />
            Add as accepted answer (on accept)
          </label>
        )}
      </div>
    </li>
  );
}

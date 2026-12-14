import { useEffect, useRef, useState } from "react";
import Button from "~/components/ui/Button";
import Input from "~/components/ui/Input";
import {
  clozeLanguage,
  personCueOf,
  printConfig,
  promptOf,
  responseConfig,
  taskConfig,
} from "~/lib/worksheets/student/config";
import { withoutWritingLine } from "~/lib/worksheets/student/richText";
import type { AnswerValue } from "~/types/worksheetStudent";
import { fieldDirection } from "~/lib/worksheets/student/direction";
import { LanguageField, VowelHint } from "../LanguageField";
import { PersonCueBadge, RichText } from "../RichText";
import type { ItemBodyProps } from "../itemProps";

function strings(value: unknown): string[] {
  return Array.isArray(value) ? value.map((item) => String(item ?? "")) : [];
}

function blanksOf(value: AnswerValue): Record<string, string> {
  const blanks = value.blanks;
  if (!blanks || typeof blanks !== "object") return {};
  const out: Record<string, string> = {};
  for (const [id, text] of Object.entries(blanks as Record<string, unknown>)) {
    out[id] = String(text ?? "");
  }
  return out;
}

export function InstructionItem({ item, languageCode }: ItemBodyProps) {
  return <RichText value={promptOf(item.config)} languageCode={languageCode} />;
}

export function TaskItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
}: ItemBodyProps) {
  const config = taskConfig(item.config);
  const checked = Array.isArray(value.checked)
    ? value.checked.map((box) => box === true)
    : [];

  const setBox = (index: number, next: boolean) => {
    const boxes = config.checks.map((_, i) =>
      i === index ? next : !!checked[i],
    );
    onChange({ checked: boxes });
  };

  return (
    <ul className="space-y-3">
      {config.checks.map((check, index) => (
        <li key={check.id} className="flex items-start gap-3">
          <input
            type="checkbox"
            className="mt-2 h-4 w-4"
            aria-labelledby={`task-${item.id}-${check.id}`}
            checked={!!checked[index]}
            disabled={locked}
            onChange={(event) => setBox(index, event.target.checked)}
          />
          <div id={`task-${item.id}-${check.id}`} className="min-w-0 flex-1">
            <RichText
              value={check.label}
              languageCode={languageCode}
              onMediaEnded={() => {
                if (!locked) setBox(index, true);
              }}
            />
          </div>
        </li>
      ))}
    </ul>
  );
}

export function DurationItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
}: ItemBodyProps) {
  const minutes = value.minutes == null ? "" : String(value.minutes);
  const seconds = value.seconds == null ? "" : String(value.seconds);

  const commit = (nextMinutes: string, nextSeconds: string) => {
    const answer: AnswerValue = {};
    if (nextMinutes !== "") answer.minutes = Number(nextMinutes);
    if (nextSeconds !== "") answer.seconds = Number(nextSeconds);
    onChange(answer);
  };

  return (
    <div className="space-y-3">
      <RichText value={promptOf(item.config)} languageCode={languageCode} />
      <div className="flex flex-wrap items-end gap-3">
        <label className="text-sm text-slate-600">
          min
          <Input
            type="number"
            min={0}
            inputMode="numeric"
            className="mt-1 w-20"
            fullWidth={false}
            value={minutes}
            readOnly={locked}
            onChange={(event) => commit(event.target.value, seconds)}
          />
        </label>
        <label className="text-sm text-slate-600">
          sec
          <Input
            type="number"
            min={0}
            max={59}
            inputMode="numeric"
            className="mt-1 w-20"
            fullWidth={false}
            value={seconds}
            readOnly={locked}
            onChange={(event) => commit(minutes, event.target.value)}
          />
        </label>
        {!locked && (
          <Stopwatch
            onStop={(nextMinutes, nextSeconds) =>
              commit(String(nextMinutes), String(nextSeconds))
            }
          />
        )}
      </div>
    </div>
  );
}

function Stopwatch({
  onStop,
}: {
  onStop: (minutes: number, seconds: number) => void;
}) {
  const [running, setRunning] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const elapsedRef = useRef(0);

  useEffect(() => {
    if (!running) return;
    const origin = Date.now() - elapsedRef.current;
    const id = window.setInterval(() => {
      const next = Date.now() - origin;
      elapsedRef.current = next;
      setElapsed(next);
    }, 200);
    return () => window.clearInterval(id);
  }, [running]);

  const total = Math.floor(elapsed / 1000);
  const label = `${Math.floor(total / 60)}:${String(total % 60).padStart(2, "0")}`;

  return (
    <div className="flex items-center gap-2">
      <span className="w-12 text-sm tabular-nums text-slate-700">{label}</span>
      {running ? (
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => {
            setRunning(false);
            const seconds = Math.round(elapsedRef.current / 1000);
            onStop(Math.floor(seconds / 60), seconds % 60);
          }}
        >
          Stop
        </Button>
      ) : (
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => setRunning(true)}
        >
          Start
        </Button>
      )}
    </div>
  );
}

export function ResponseItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
}: ItemBodyProps) {
  const config = responseConfig(item.config);
  const slots = strings(value.items);
  return (
    <div className="space-y-3">
      {config.personCue && <PersonCueBadge cue={config.personCue} />}
      <div id={`item-${item.id}-prompt`}>
        <RichText
          value={withoutWritingLine(config.prompt)}
          languageCode={languageCode}
        />
      </div>
      {config.requiredWords && (
        <p className="text-sm text-slate-600" dir="auto">
          Use at least {config.requiredWords.count} of:{" "}
          {config.requiredWords.lexemes.join(", ")}
        </p>
      )}
      {config.timerSeconds && !locked && (
        <AdvisoryTimer seconds={config.timerSeconds} />
      )}
      {config.answerShape === "set" ? (
        <div className="space-y-2">
          {Array.from({ length: config.slots }, (_, index) => (
            <LanguageField
              key={index}
              languageCode={languageCode}
              answerLanguage={config.language}
              size={config.size}
              value={slots[index] ?? ""}
              labelledBy={`item-${item.id}-prompt`}
              locked={locked}
              hint={index === 0}
              onChange={(text) => {
                const items = Array.from(
                  { length: config.slots },
                  (_, i) => slots[i] ?? "",
                );
                items[index] = text;
                onChange({ items });
              }}
            />
          ))}
        </div>
      ) : (
        <LanguageField
          languageCode={languageCode}
          answerLanguage={config.language}
          size={config.size}
          value={typeof value.text === "string" ? value.text : ""}
          labelledBy={`item-${item.id}-prompt`}
          locked={locked}
          hint
          onChange={(text) => onChange({ text })}
        />
      )}
    </div>
  );
}

function AdvisoryTimer({ seconds }: { seconds: number }) {
  const [left, setLeft] = useState<number | null>(null);
  useEffect(() => {
    if (left == null || left <= 0) return;
    const id = window.setTimeout(
      () => setLeft((current) => (current == null ? current : current - 1)),
      1000,
    );
    return () => window.clearTimeout(id);
  }, [left]);
  if (left == null) {
    return (
      <Button
        type="button"
        size="sm"
        variant="outline"
        onClick={() => setLeft(seconds)}
      >
        Start timer
      </Button>
    );
  }
  if (left <= 0) return <p className="text-sm text-slate-600">Time is up.</p>;
  const minutes = Math.floor(left / 60);
  return (
    <p className="text-sm tabular-nums text-slate-600">
      {minutes}:{String(left % 60).padStart(2, "0")}
    </p>
  );
}

export function ClozeItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
}: ItemBodyProps) {
  const blanks = blanksOf(value);
  const cue = personCueOf(item.config);
  const language = clozeLanguage(item.config);
  const vowelHint = !locked && fieldDirection(languageCode, language).vowelHint;
  return (
    <div className="space-y-2">
      {cue && <PersonCueBadge cue={cue} />}
      {vowelHint && <VowelHint />}
      <RichText
        value={promptOf(item.config)}
        languageCode={languageCode}
        blankLanguage={language}
        blanks={blanks}
        blanksLocked={locked}
        onBlank={(id, text) => onChange({ blanks: { ...blanks, [id]: text } })}
      />
    </div>
  );
}

export function PrintItem({
  item,
  languageCode,
  value,
  onChange,
  locked,
}: ItemBodyProps) {
  const config = printConfig(item.config);
  return (
    <div className="space-y-3">
      <RichText value={config.prompt} languageCode={languageCode} />
      <div className="space-y-3">
        {config.pages.map((page, index) =>
          page.url ? (
            <PrintPage key={page.url} url={page.url} />
          ) : (
            <p key={page.mediaId ?? index} className="text-sm text-slate-500">
              Page {index + 1}
            </p>
          ),
        )}
      </div>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          className="h-4 w-4"
          checked={value.done === true}
          disabled={locked}
          onChange={(event) => onChange({ done: event.target.checked })}
        />
        Done
      </label>
    </div>
  );
}

function PrintPage({ url }: { url: string }) {
  const image = /\.(png|jpe?g|gif|webp)(\?|$)/i.test(url);
  if (image) {
    return <img src={url} alt="" className="max-w-full rounded-md" />;
  }
  return (
    <a
      className="inline-flex items-center gap-1.5 rounded-full bg-primary-50 px-3 py-1 text-sm font-medium text-primary-700 transition-colors hover:bg-primary-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
      href={url}
      target="_blank"
      rel="noreferrer"
    >
      Open page
      <span aria-hidden>↗</span>
    </a>
  );
}

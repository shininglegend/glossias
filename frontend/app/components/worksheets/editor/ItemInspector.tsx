import { useEffect, useState } from "react";
import Button from "~/components/ui/Button";
import Input from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import type { EditorItem, EditorSheet } from "~/lib/worksheets/editor";
import {
  answerLanguage,
  gradedForms,
  hasTargetLetters,
  sameGradedForm,
  stringList,
} from "~/lib/worksheets/itemForms";
import { asDoc, type RichDoc } from "~/lib/worksheets/student/richText";
import { useWorksheetEditorApi } from "~/services/worksheetEditorApi";
import {
  useWorksheetLibraryApi,
  type LibraryPassage,
} from "~/services/worksheetLibraryApi";
import {
  AlternativeList,
  ChoiceFields,
  ClozeFields,
  GridFields,
  MatchFields,
  SelectFields,
  TaskFields,
} from "./inspectorFields";
import { FieldIssues, type FieldIssueSet } from "./FieldIssues";
import { MediaTools } from "./MediaTools";
import { RichTextEditor } from "./RichTextEditor";

const gradingModes = [
  "auto",
  "auto_then_ai",
  "ai",
  "teacher",
  "completion",
  "none",
];

export function ItemInspector({
  item,
  sheet,
  issues,
  onChange,
  onDelete,
}: {
  item: EditorItem;
  sheet: EditorSheet;
  /** This item's open issues, each shown next to the field it affects. */
  issues?: FieldIssueSet;
  onChange: (patch: Partial<EditorItem>) => void;
  onDelete: () => void;
}) {
  const api = useWorksheetEditorApi();
  const library = useWorksheetLibraryApi();
  const config = item.config ?? {};
  const key = item.answerKey ?? {};
  const sheetMarks = stringList(sheet.settings.graded_marks);
  const marks = item.gradedMarks ?? sheetMarks;
  const lang = answerLanguage(sheet.languageCode, config.language);
  const accepted = stringList(key.accepted);
  const forms = gradedForms(lang, accepted, marks);
  const [tryText, setTryText] = useState("");
  const [tryResult, setTryResult] = useState("");
  const [suggestions, setSuggestions] = useState<string[]>([]);
  const [pictureDraft, setPictureDraft] = useState("");
  const [templates, setTemplates] = useState<
    { id: number; name: string; body: string }[]
  >([]);
  const [templateName, setTemplateName] = useState("");
  const [passages, setPassages] = useState<LibraryPassage[]>([]);
  const needsPassages = item.type === "select";

  useEffect(() => {
    if (!needsPassages) return;
    let cancelled = false;
    library
      .getLibrary(sheet.courseId)
      .then((found) => {
        if (!cancelled) setPassages(found.passages ?? []);
      })
      .catch(() => {
        if (!cancelled) setPassages([]);
      });
    return () => {
      cancelled = true;
    };
  }, [library, needsPassages, sheet.courseId]);

  useEffect(() => {
    let cancelled = false;
    api
      .itemTemplates(sheet.courseId)
      .then((rows) => {
        if (!cancelled) setTemplates(rows);
      })
      .catch(() => {
        if (!cancelled) setTemplates([]);
      });
    return () => {
      cancelled = true;
    };
  }, [api, sheet.courseId]);

  function setConfig(patch: Record<string, unknown>) {
    onChange({ config: { ...config, ...patch } });
  }
  function setKey(patch: Record<string, unknown>) {
    onChange({ answerKey: { ...key, ...patch } });
  }
  function setPrompt(doc: RichDoc) {
    setConfig({ prompt: doc });
  }

  async function tryAnswer() {
    setTryResult("");
    try {
      const outcome = await api.tryAnswer(
        sheet.id,
        item.id,
        tryValue(item.type, tryText),
      );
      setTryResult(
        [outcome.verdict, outcome.feedback].filter(Boolean).join(" — "),
      );
    } catch (err) {
      setTryResult(err instanceof Error ? err.message : "try failed");
    }
  }

  async function suggest() {
    try {
      const draft = await api.suggestAnswers(sheet.id, item.id);
      setSuggestions(draft.answers);
      setPictureDraft(draft.pictureFacts ?? "");
    } catch {
      setSuggestions([]);
    }
  }

  return (
    <div className="flex flex-col gap-3 text-sm">
      <FieldIssues issues={issues} slot="top" />
      <div className="grid grid-cols-3 gap-3">
        <div>
          <Label htmlFor="item-type">Type</Label>
          <Input id="item-type" value={item.type} readOnly />
        </div>
        <div>
          <Label htmlFor="item-points">Points</Label>
          <Input
            id="item-points"
            type="number"
            value={item.points}
            onChange={(event) =>
              onChange({ points: Number(event.target.value) })
            }
          />
        </div>
        <div>
          <Label htmlFor="item-grading">Grading</Label>
          <select
            id="item-grading"
            className="w-full rounded-md border border-slate-300 px-2 py-1"
            value={item.grading}
            onChange={(event) => onChange({ grading: event.target.value })}
          >
            {gradingModes.map((mode) => (
              <option key={mode} value={mode}>
                {mode}
              </option>
            ))}
          </select>
        </div>
      </div>

      <PromptField
        item={item}
        languageCode={sheet.languageCode}
        onPrompt={setPrompt}
        onConfig={setConfig}
      />
      <FieldIssues issues={issues} slot="prompt" />
      <TypeFields
        item={item}
        languageCode={sheet.languageCode}
        passages={passages}
        onConfig={setConfig}
        onKey={setKey}
        onPassage={(id) =>
          onChange({
            passageId: id,
            config: { ...config, passage_id: id ?? undefined },
          })
        }
      />

      {item.type === "response" && (
        <AcceptedAnswers
          accepted={accepted}
          forms={forms}
          lang={lang}
          onChange={(next) => setKey({ accepted: next })}
        />
      )}
      <FieldIssues issues={issues} slot="key" />

      {(item.type === "response" || item.type === "group") && (
        <div>
          <Label htmlFor="picture-facts">Picture facts</Label>
          <Input
            id="picture-facts"
            value={String(config.picture_facts ?? "")}
            onChange={(event) =>
              setConfig({ picture_facts: event.target.value })
            }
          />
          <FieldIssues issues={issues} slot="picture" />
        </div>
      )}

      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => void suggest()}
        >
          Suggest answers
        </Button>
      </div>
      {suggestions.length > 0 && (
        <ul className="flex flex-col gap-1">
          {suggestions.map((answer) => (
            <li key={answer}>
              <label className="flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={accepted.includes(answer)}
                  onChange={(event) => {
                    setKey({
                      accepted: event.target.checked
                        ? [...accepted, answer]
                        : accepted.filter((row) => row !== answer),
                    });
                  }}
                />
                {answer}
              </label>
            </li>
          ))}
        </ul>
      )}
      {pictureDraft && (
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => setConfig({ picture_facts: pictureDraft })}
        >
          Use picture facts
        </Button>
      )}

      <TryAnswer
        itemType={item.type}
        text={tryText}
        result={tryResult}
        onText={setTryText}
        onTry={() => void tryAnswer()}
      />

      <div>
        <Label htmlFor="item-template">Item template</Label>
        <select
          id="item-template"
          className="w-full rounded-md border border-slate-300 px-2 py-1"
          defaultValue=""
          onChange={(event) => {
            const chosen = templates.find(
              (row) => String(row.id) === event.target.value,
            );
            if (!chosen) return;
            const body = JSON.parse(chosen.body) as Partial<EditorItem>;
            onChange({
              type: body.type ?? item.type,
              points: body.points ?? item.points,
              grading: body.grading ?? item.grading,
              config: (body.config as EditorItem["config"]) ?? item.config,
              answerKey: body.answerKey ?? item.answerKey,
            });
          }}
        >
          <option value="">Saved shapes</option>
          {templates.map((row) => (
            <option key={row.id} value={row.id}>
              {row.name}
            </option>
          ))}
        </select>
      </div>
      <div className="flex gap-2">
        <Input
          aria-label="Template name"
          value={templateName}
          onChange={(event) => setTemplateName(event.target.value)}
        />
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => {
            if (!templateName.trim()) return;
            void api
              .saveItemTemplate(sheet.courseId, templateName.trim(), {
                type: item.type,
                points: item.points,
                grading: item.grading,
                config: item.config,
                answerKey: item.answerKey,
              })
              .then((saved) => {
                setTemplates((rows) => [...rows, saved]);
                setTemplateName("");
              });
          }}
        >
          Save item
        </Button>
      </div>

      <MediaTools
        item={item}
        courseId={sheet.courseId}
        onConfig={(config) => onChange({ config })}
      />
      <FieldIssues issues={issues} slot="media" />
      <Button type="button" size="sm" variant="danger" onClick={onDelete}>
        Delete
      </Button>
    </div>
  );
}

function PromptField({
  item,
  languageCode,
  onPrompt,
  onConfig,
}: {
  item: EditorItem;
  languageCode: string;
  onPrompt: (doc: RichDoc) => void;
  onConfig: (patch: Record<string, unknown>) => void;
}) {
  if (item.type === "task" || item.type === "section") return null;
  return (
    <div>
      <Label>Prompt</Label>
      <RichTextEditor
        value={asDoc(item.config.prompt)}
        onChange={onPrompt}
        languageCode={languageCode}
      />
      {item.type === "response" && (
        <div className="mt-2 grid grid-cols-2 gap-2">
          <select
            aria-label="Answer language"
            className="rounded-md border border-slate-300 px-2 py-1"
            value={String(item.config.language ?? "en")}
            onChange={(event) => onConfig({ language: event.target.value })}
          >
            {["target", "en", "translit", "notation", "number"].map((lang) => (
              <option key={lang} value={lang}>
                {lang}
              </option>
            ))}
          </select>
          <select
            aria-label="Answer size"
            className="rounded-md border border-slate-300 px-2 py-1"
            value={String(item.config.size ?? "sentence")}
            onChange={(event) => onConfig({ size: event.target.value })}
          >
            {["word", "phrase", "sentence", "paragraph"].map((size) => (
              <option key={size} value={size}>
                {size}
              </option>
            ))}
          </select>
        </div>
      )}
    </div>
  );
}

function TypeFields({
  item,
  languageCode,
  passages,
  onConfig,
  onKey,
  onPassage,
}: {
  item: EditorItem;
  languageCode: string;
  passages: LibraryPassage[];
  onConfig: (patch: Record<string, unknown>) => void;
  onKey: (patch: Record<string, unknown>) => void;
  onPassage: (id: number | null) => void;
}) {
  const config = item.config;
  const key = item.answerKey ?? {};
  switch (item.type) {
    case "duration":
      return (
        <div>
          <Label htmlFor="pair-key">Pair</Label>
          <Input
            id="pair-key"
            value={String(config.pair_key ?? "")}
            onChange={(event) =>
              onConfig({ pair_key: event.target.value || undefined })
            }
          />
        </div>
      );
    case "task":
      return (
        <TaskFields
          config={config}
          languageCode={languageCode}
          onConfig={onConfig}
        />
      );
    case "choice":
      return (
        <ChoiceFields
          config={config}
          languageCode={languageCode}
          correct={stringList(key.correct)}
          onConfig={onConfig}
          onKey={onKey}
        />
      );
    case "cloze":
      return (
        <ClozeFields
          ids={blankIds(config.prompt)}
          blanks={key.blanks}
          onKey={onKey}
        />
      );
    case "match":
      return (
        <MatchFields
          config={config}
          languageCode={languageCode}
          pairs={key.pairs}
          onConfig={onConfig}
          onKey={onKey}
        />
      );
    case "grid":
      return (
        <GridFields
          config={config}
          languageCode={languageCode}
          cells={key.cells}
          onConfig={onConfig}
          onKey={onKey}
        />
      );
    case "select":
      return (
        <SelectFields
          config={config}
          targets={key.targets}
          passageId={selectPassageId(item)}
          passages={passages}
          onConfig={onConfig}
          onKey={onKey}
          onPassage={onPassage}
        />
      );
    case "print":
      return (
        <div>
          <Label htmlFor="print-url">Page URL</Label>
          <Input
            id="print-url"
            value={printURL(config.pages)}
            onChange={(event) =>
              onConfig({ pages: [{ url: event.target.value }] })
            }
          />
        </div>
      );
    case "section":
      return (
        <SectionFields
          config={config}
          languageCode={languageCode}
          onConfig={onConfig}
        />
      );
    case "group":
      return (
        <div>
          <Label htmlFor="group-scoring">Scoring</Label>
          <select
            id="group-scoring"
            className="w-full rounded-md border border-slate-300 px-2 py-1"
            value={String(config.scoring ?? "sum")}
            onChange={(event) => onConfig({ scoring: event.target.value })}
          >
            {["sum", "best_k", "all_or_nothing"].map((mode) => (
              <option key={mode} value={mode}>
                {mode}
              </option>
            ))}
          </select>
        </div>
      );
    default:
      return null;
  }
}

const SECTION_KINDS = [
  { kind: "learn", label: "Learn & watch" },
  { kind: "practice", label: "Practice" },
  { kind: "charts", label: "Charts & audio" },
  { kind: "review", label: "Review" },
  { kind: "other", label: "Other" },
];

/** A section's heading, what it is for, and an optional line under it. */
function SectionFields({
  config,
  languageCode,
  onConfig,
}: {
  config: Record<string, unknown>;
  languageCode: string;
  onConfig: (patch: Record<string, unknown>) => void;
}) {
  return (
    <div className="flex flex-col gap-3">
      <div>
        <Label htmlFor="section-title">Section title</Label>
        <Input
          id="section-title"
          value={String(config.title ?? "")}
          maxLength={120}
          onChange={(event) => onConfig({ title: event.target.value })}
        />
      </div>
      <div>
        <Label htmlFor="section-kind">Kind</Label>
        <select
          id="section-kind"
          className="w-full rounded-md border border-slate-300 px-2 py-1"
          value={String(config.kind ?? "")}
          onChange={(event) =>
            onConfig({ kind: event.target.value || undefined })
          }
        >
          <option value="">None</option>
          {SECTION_KINDS.map(({ kind, label }) => (
            <option key={kind} value={kind}>
              {label}
            </option>
          ))}
        </select>
      </div>
      <div>
        <Label>Intro (optional)</Label>
        <RichTextEditor
          value={asDoc(config.intro)}
          onChange={(doc) => onConfig({ intro: doc })}
          languageCode={languageCode}
        />
      </div>
    </div>
  );
}

function AcceptedAnswers({
  accepted,
  forms,
  lang,
  onChange,
}: {
  accepted: string[];
  forms: { answer: string; gradedAs: string }[];
  lang: string;
  onChange: (next: string[]) => void;
}) {
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="font-medium">Accepted answers</legend>
      <AlternativeList
        label="Accepted answer"
        values={accepted}
        onChange={onChange}
        hint={(answer) => {
          const form = forms.find((row) => row.answer === answer.trim());
          return (
            <>
              graded as {form?.gradedAs || "—"}
              {form && !hasTargetLetters(lang, form.answer)
                ? " · no target letters"
                : ""}
            </>
          );
        }}
      />
      {sameGradedForm(forms) && (
        <p className="text-xs text-amber-800">Two answers grade the same.</p>
      )}
    </fieldset>
  );
}

function TryAnswer({
  itemType,
  text,
  result,
  onText,
  onTry,
}: {
  itemType: string;
  text: string;
  result: string;
  onText: (value: string) => void;
  onTry: () => void;
}) {
  if (
    itemType === "instruction" ||
    itemType === "group" ||
    itemType === "section"
  ) {
    return null;
  }
  return (
    <div className="flex flex-col gap-2">
      <Label htmlFor="try-answer">Try an answer</Label>
      <Input
        id="try-answer"
        value={text}
        onChange={(event) => onText(event.target.value)}
      />
      <Button type="button" size="sm" variant="outline" onClick={onTry}>
        Try an answer
      </Button>
      {result && <p>{result}</p>}
    </div>
  );
}

function tryValue(type: string, text: string): unknown {
  switch (type) {
    case "response":
      return { text };
    case "cloze":
      return {
        blanks: Object.fromEntries(
          text.split(",").map((part) => {
            const [id, value] = part.split("=");
            return [id?.trim() ?? "", value?.trim() ?? ""];
          }),
        ),
      };
    case "choice":
      return {
        selected: text
          .split(",")
          .map((part) => part.trim())
          .filter(Boolean),
      };
    case "match":
      return {
        pairs: Object.fromEntries(
          text.split("\n").map((line) => {
            const [left, right] = line.split("=");
            return [left?.trim() ?? "", right?.trim() ?? ""];
          }),
        ),
      };
    case "grid":
      return {
        cells: Object.fromEntries(
          text.split("\n").map((line) => {
            const [id, value] = line.split("=");
            return [id?.trim() ?? "", value?.trim() ?? ""];
          }),
        ),
      };
    case "select":
      return {
        selections: text
          .split(/[\s,]+/)
          .filter(Boolean)
          .map((unit) => ({ label: "", unit: Number(unit) })),
      };
    case "task":
      return { checked: text.trim() ? [true] : [false] };
    case "duration": {
      const [minutes, seconds] = text
        .split(/[:\s]+/)
        .map((part) => Number(part));
      return { minutes: minutes || 0, seconds: seconds || 0 };
    }
    case "print":
      return { done: text.trim().length > 0 };
    default:
      return { text };
  }
}

function blankIds(prompt: unknown): string[] {
  const ids: string[] = [];
  const walk = (node: unknown) => {
    if (!node || typeof node !== "object") return;
    const row = node as { type?: string; id?: string; content?: unknown[] };
    if (row.type === "blank" && row.id) ids.push(row.id);
    for (const child of row.content ?? []) walk(child);
  };
  walk(prompt);
  return ids;
}

function selectPassageId(item: EditorItem): number | null {
  const fromConfig = item.config.passage_id;
  if (typeof fromConfig === "number" && fromConfig > 0) return fromConfig;
  return item.passageId ?? null;
}

function printURL(pages: unknown): string {
  if (!Array.isArray(pages) || !pages[0]) return "";
  const page = pages[0] as { url?: string };
  return page.url ?? "";
}

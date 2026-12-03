import { useEditor, EditorContent, type JSONContent } from "@tiptap/react";
import { useEffect, useRef, useState } from "react";
import Button from "~/components/ui/Button";
import Input from "~/components/ui/Input";
import type { RichDoc } from "~/lib/worksheets/student/richText";
import {
  docToEditor,
  editorToDoc,
  emptyDoc,
} from "~/lib/worksheets/richtext/convert";
import {
  cleanPastedHtml,
  cleanPastedText,
} from "~/lib/worksheets/richtext/paste";
import { mixedScriptRanges } from "~/lib/worksheets/richtext/runs";
import { buildExtensions } from "./extensions";

export interface RichTextEditorProps {
  value: RichDoc | null;
  onChange: (doc: RichDoc) => void;
  languageCode: string;
  /** Word's red text, lifted out of the prompt so it can fill an answer field. */
  onAnswerText?: (text: string) => void;
}

const CUES = [
  "1cs",
  "1cp",
  "2ms",
  "2fs",
  "2mp",
  "2fp",
  "3ms",
  "3fs",
  "3mp",
  "3fp",
] as const;

/**
 * TipTap editor for one worksheet rich-text document. W9 mounts this in the
 * inspector; it does not own the worksheet outline or canvas.
 */
export function RichTextEditor({
  value,
  onChange,
  languageCode,
  onAnswerText,
}: RichTextEditorProps) {
  const onChangeRef = useRef(onChange);
  const onAnswerRef = useRef(onAnswerText);
  onChangeRef.current = onChange;
  onAnswerRef.current = onAnswerText;
  const [mixed, setMixed] = useState(false);

  const editor = useEditor(
    {
      extensions: buildExtensions(languageCode),
      content: docToEditor(value),
      editorProps: {
        attributes: {
          class:
            "min-h-28 rounded-md border border-slate-300 bg-white px-3 py-2 text-base leading-8 focus:outline-none",
          dir: "auto",
          spellcheck: "false",
          "aria-label": "Rich text",
        },
        transformPastedHTML(html) {
          const cleaned = cleanPastedHtml(html);
          if (cleaned.answers.length > 0) {
            onAnswerRef.current?.(cleaned.answers.join("\n"));
          }
          return cleaned.html;
        },
        transformPastedText(text) {
          return cleanPastedText(text);
        },
      },
      onUpdate: ({ editor: current }) => {
        const doc = editorToDoc(current.getJSON());
        setMixed(docHasMixedScript(doc));
        onChangeRef.current(doc);
      },
    },
    [languageCode],
  );

  useEffect(() => {
    if (!editor) return;
    const current = editorToDoc(editor.getJSON());
    const next = value ?? emptyDoc();
    if (sameDoc(current, next)) return;
    editor.commands.setContent(docToEditor(next), false);
    setMixed(docHasMixedScript(next));
  }, [editor, value]);

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-1">
        <Button
          type="button"
          size="sm"
          variant={editor?.isActive("bold") ? "primary" : "secondary"}
          onClick={() => editor?.chain().focus().toggleBold().run()}
        >
          Bold
        </Button>
        <Button
          type="button"
          size="sm"
          variant={editor?.isActive("italic") ? "primary" : "secondary"}
          onClick={() => editor?.chain().focus().toggleItalic().run()}
        >
          Italic
        </Button>
        <Button
          type="button"
          size="sm"
          variant="secondary"
          onClick={() => setLang(editor, "en")}
        >
          English
        </Button>
        <Button
          type="button"
          size="sm"
          variant="secondary"
          onClick={() => setLang(editor, "target")}
        >
          {languageCode === "grc" ? "Greek" : "Hebrew"}
        </Button>
        {mixed && (
          <span className="text-sm text-amber-800" role="status">
            Mixed scripts
          </span>
        )}
      </div>
      <EditorContent editor={editor} />
      {editor && <InsertBar editor={editor} />}
    </div>
  );
}

function setLang(editor: ReturnType<typeof useEditor>, lang: "en" | "target") {
  editor?.chain().focus().setMark("lang", { lang }).run();
}

function InsertBar({
  editor,
}: {
  editor: NonNullable<ReturnType<typeof useEditor>>;
}) {
  const [kind, setKind] = useState("footnote");
  const [a, setA] = useState("");
  const [b, setB] = useState("");

  function insert() {
    const node = insertNode(kind, a.trim(), b.trim());
    if (!node) return;
    editor.chain().focus().insertContent(node).run();
    setA("");
    setB("");
  }

  return (
    <form
      className="flex flex-wrap items-center gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        insert();
      }}
    >
      <select
        className="h-8 rounded-md border border-slate-300 bg-white px-2 text-sm"
        value={kind}
        onChange={(event) => setKind(event.target.value)}
        aria-label="Insert"
      >
        <option value="footnote">Footnote</option>
        <option value="speaker">Speaker</option>
        <option value="person_cue">Person cue</option>
        <option value="legend">Legend</option>
        <option value="media">Media</option>
        <option value="grammar_ref">Grammar §</option>
        <option value="verse_ref">Verse</option>
        <option value="link">Link</option>
        <option value="blank">Blank</option>
        <option value="placeholder">Placeholder</option>
      </select>
      {kind === "person_cue" ? (
        <select
          className="h-8 rounded-md border border-slate-300 bg-white px-2 text-sm"
          value={a}
          onChange={(event) => setA(event.target.value)}
          aria-label="Cue"
        >
          <option value="">Cue</option>
          {CUES.map((cue) => (
            <option key={cue} value={cue}>
              {cue}
            </option>
          ))}
        </select>
      ) : kind === "media" ? (
        <select
          className="h-8 rounded-md border border-slate-300 bg-white px-2 text-sm"
          value={a}
          onChange={(event) => setA(event.target.value)}
          aria-label="Media kind"
        >
          <option value="audio">Audio</option>
          <option value="video">Video</option>
          <option value="image">Image</option>
        </select>
      ) : kind !== "placeholder" ? (
        <Input
          value={a}
          onChange={(event) => setA(event.target.value)}
          aria-label={primaryLabel(kind)}
          placeholder={primaryLabel(kind)}
          className="h-8 max-w-40"
        />
      ) : null}
      {secondField(kind) && (
        <Input
          value={b}
          onChange={(event) => setB(event.target.value)}
          aria-label={secondField(kind)}
          placeholder={secondField(kind)}
          className="h-8 max-w-48"
        />
      )}
      <Button type="submit" size="sm" variant="secondary">
        Insert
      </Button>
    </form>
  );
}

function primaryLabel(kind: string): string {
  switch (kind) {
    case "footnote":
      return "Id";
    case "speaker":
    case "legend":
      return "Name";
    case "grammar_ref":
      return "Section";
    case "verse_ref":
      return "Reference";
    case "link":
      return "Name";
    case "blank":
      return "Blank id";
    default:
      return "Value";
  }
}

function secondField(kind: string): string {
  if (kind === "footnote") return "Gloss";
  if (kind === "media") return "URL or name";
  if (kind === "link") return "media, passage, or chart";
  return "";
}

function insertNode(kind: string, a: string, b: string): JSONContent | null {
  switch (kind) {
    case "footnote":
      return a && b ? { type: "footnote", attrs: { id: a, text: b } } : null;
    case "speaker":
      return a ? { type: "speaker", attrs: { name: a } } : null;
    case "person_cue":
      return a ? { type: "person_cue", attrs: { cue: a } } : null;
    case "legend":
      return a ? { type: "legend", attrs: { name: a } } : null;
    case "media":
      return {
        type: "media",
        attrs: { kind: a || "audio", alt: b, url: b },
      };
    case "grammar_ref":
      return a ? { type: "grammar_ref", attrs: { section: a } } : null;
    case "verse_ref":
      return a ? { type: "verse_ref", attrs: { ref: a } } : null;
    case "link": {
      const target = b === "passage" || b === "chart" ? b : "media";
      return a ? { type: "link", attrs: { target, name: a } } : null;
    }
    case "blank":
      return a ? { type: "blank", attrs: { id: a, width: "medium" } } : null;
    case "placeholder":
      return { type: "placeholder" };
    default:
      return null;
  }
}

function docHasMixedScript(doc: RichDoc): boolean {
  return doc.content.some((block) => {
    const text = block.content
      .map((node) => (node.type === "text" ? node.text : " "))
      .join("");
    return mixedScriptRanges(text).length > 0;
  });
}

function sameDoc(a: RichDoc, b: RichDoc): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

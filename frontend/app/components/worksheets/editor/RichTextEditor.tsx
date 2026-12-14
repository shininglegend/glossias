import { NodeSelection } from "@tiptap/pm/state";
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
  /** A single-line height, for short labels such as a checkbox's. */
  compact?: boolean;
  /** Accessible name; defaults to "Rich text". */
  label?: string;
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
  compact = false,
  label = "Rich text",
}: RichTextEditorProps) {
  const onChangeRef = useRef(onChange);
  const onAnswerRef = useRef(onAnswerText);
  onChangeRef.current = onChange;
  onAnswerRef.current = onAnswerText;
  const [mixed, setMixed] = useState(false);
  const [linkOpen, setLinkOpen] = useState(false);

  const editor = useEditor(
    {
      extensions: buildExtensions(languageCode),
      content: docToEditor(value),
      editorProps: {
        attributes: {
          class: compact
            ? "min-h-10 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-base leading-7 focus:outline-none"
            : "min-h-28 rounded-md border border-slate-300 bg-white px-3 py-2 text-base leading-8 focus:outline-none",
          dir: "auto",
          spellcheck: "false",
          "aria-label": label,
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
    [languageCode, label, compact],
  );

  useEffect(() => {
    if (!editor) return;
    const current = editorToDoc(editor.getJSON());
    const next = value ?? emptyDoc();
    if (sameDoc(current, next)) return;
    // A change from outside the field (worksheet undo, restore) replaces the
    // text; it is not a step this field's own undo should walk back.
    editor
      .chain()
      .setMeta("addToHistory", false)
      .setContent(docToEditor(next), false)
      .run();
    setMixed(docHasMixedScript(next));
  }, [editor, value]);

  const selected = editor ? selectedAtom(editor) : null;
  const currentHref = editor?.isActive("hyperlink")
    ? ((editor.getAttributes("hyperlink").href as string | undefined) ?? null)
    : null;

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
          variant={editor?.isActive("underline") ? "primary" : "secondary"}
          onClick={() => editor?.chain().focus().toggleUnderline().run()}
        >
          Underline
        </Button>
        <Button
          type="button"
          size="sm"
          variant={
            linkOpen || editor?.isActive("hyperlink") ? "primary" : "secondary"
          }
          onClick={() => setLinkOpen((open) => !open)}
        >
          Link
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
      {editor && (linkOpen || currentHref) && (
        <LinkBar
          key={currentHref ?? "new"}
          editor={editor}
          href={currentHref}
          onDone={() => setLinkOpen(false)}
        />
      )}
      <EditorContent editor={editor} />
      {editor && (
        <InsertBar
          key={selected ? `${selected.pos}:${selected.type}` : "insert"}
          editor={editor}
          selected={selected}
        />
      )}
    </div>
  );
}

function setLang(editor: ReturnType<typeof useEditor>, lang: "en" | "target") {
  editor?.chain().focus().setMark("lang", { lang }).run();
}

type TipTapEditor = NonNullable<ReturnType<typeof useEditor>>;

/**
 * The address of a link. Shown while the cursor is in a link, so it can be
 * changed or removed, or after the Link button to link the selected text.
 */
function LinkBar({
  editor,
  href,
  onDone,
}: {
  editor: TipTapEditor;
  href: string | null;
  onDone: () => void;
}) {
  const [value, setValue] = useState(href ?? "https://");
  const [error, setError] = useState(false);

  function apply() {
    const ok = editor.chain().focus().setHyperlink(value.trim()).run();
    setError(!ok);
    if (ok) onDone();
  }

  return (
    <form
      className="flex flex-wrap items-center gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        apply();
      }}
    >
      <Input
        value={value}
        onChange={(event) => {
          setValue(event.target.value);
          setError(false);
        }}
        aria-label="Link address"
        aria-invalid={error}
        placeholder="https://"
        className="h-8 max-w-80"
      />
      <Button type="submit" size="sm" variant="secondary">
        {href ? "Update link" : "Add link"}
      </Button>
      {href && (
        <Button
          type="button"
          size="sm"
          variant="secondary"
          onClick={() => {
            editor.chain().focus().unsetHyperlink().run();
            onDone();
          }}
        >
          Remove link
        </Button>
      )}
      {error && (
        <span className="text-sm text-red-700" role="alert">
          {editor.state.selection.empty && !href
            ? "Select the text to link first."
            : "Use a web address (https://…) or mailto:."}
        </span>
      )}
    </form>
  );
}

/** An inline atom (footnote, blank...) the cursor has selected. */
interface SelectedAtom {
  pos: number;
  type: string;
  attrs: Record<string, unknown>;
}

function selectedAtom(editor: TipTapEditor): SelectedAtom | null {
  const selection = editor.state.selection;
  if (!(selection instanceof NodeSelection)) return null;
  const node = selection.node;
  if (!node.isAtom || !node.isInline) return null;
  return { pos: selection.from, type: node.type.name, attrs: node.attrs };
}

function attrText(value: unknown): string {
  return typeof value === "string" ? value : "";
}

/** The form's two fields for an atom being edited. */
function fieldsOf(atom: SelectedAtom): [string, string] {
  const { attrs } = atom;
  switch (atom.type) {
    case "footnote":
      return [attrText(attrs.id), attrText(attrs.text)];
    case "speaker":
    case "legend":
      return [attrText(attrs.name), ""];
    case "person_cue":
      return [attrText(attrs.cue), ""];
    case "media":
      return [attrText(attrs.kind), attrText(attrs.alt)];
    case "grammar_ref":
      return [attrText(attrs.section), ""];
    case "verse_ref":
      return [attrText(attrs.ref), ""];
    case "link":
      return [attrText(attrs.name), attrText(attrs.target)];
    case "blank":
      return [attrText(attrs.id), ""];
    default:
      return ["", ""];
  }
}

/**
 * Inserts an atom at the cursor, or edits the selected one: clicking a
 * footnote, blank or other chip selects it and loads its fields here.
 */
function InsertBar({
  editor,
  selected,
}: {
  editor: TipTapEditor;
  selected: SelectedAtom | null;
}) {
  const initial = selected ? fieldsOf(selected) : null;
  const [kind, setKind] = useState(selected?.type ?? "footnote");
  const [a, setA] = useState(initial?.[0] ?? "");
  const [b, setB] = useState(initial?.[1] ?? "");

  function insert() {
    const node = insertNode(kind, a.trim(), b.trim());
    if (!node) return;
    if (selected) {
      const attrs = { ...node.attrs };
      // The second field edits a media chip's label; its file stays put.
      if (kind === "media") delete attrs.url;
      editor.chain().focus().updateAttributes(kind, attrs).run();
      return;
    }
    editor.chain().focus().insertContent(node).run();
    setA("");
    setB("");
  }

  if (selected?.type === "placeholder") return null;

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
        disabled={!!selected}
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
      {secondField(kind, !!selected) && (
        <Input
          value={b}
          onChange={(event) => setB(event.target.value)}
          aria-label={secondField(kind, !!selected)}
          placeholder={secondField(kind, !!selected)}
          className="h-8 max-w-48"
        />
      )}
      <Button type="submit" size="sm" variant="secondary">
        {selected ? "Update" : "Insert"}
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

function secondField(kind: string, editing = false): string {
  if (kind === "footnote") return "Gloss";
  if (kind === "media") return editing ? "Label" : "URL or name";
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

/**
 * Whether the editor already shows `stored`. The stored copy is read back in
 * the editor's own key order first: a saved item returns from Postgres JSONB
 * with its keys sorted, and that alone must not reset the field.
 */
function sameDoc(current: RichDoc, stored: RichDoc): boolean {
  const canonical = editorToDoc(docToEditor(stored));
  return JSON.stringify(current) === JSON.stringify(canonical);
}

// The rich-text document from schemas/worksheets/richtext.schema.json.
// Item configs store this JSON; the student renderer does not accept HTML.

export type RichLang = "en" | "target";

export type RichInline =
  | {
      type: "text";
      text: string;
      lang?: RichLang;
      bold?: boolean;
      italic?: boolean;
      underline?: boolean;
      /** http(s) or mailto only; see safeHref. */
      href?: string;
    }
  | { type: "grammar_ref"; section: string }
  | { type: "verse_ref"; ref: string }
  | { type: "footnote"; id: string; text: string }
  | {
      type: "media";
      kind: "image" | "audio" | "video";
      media_id?: number;
      url?: string;
      alt?: string;
      start_seconds?: number;
      end_seconds?: number;
      overlays?: {
        id: string;
        kind: "circle" | "arrow" | "negation" | "person_cue";
        x: number;
        y: number;
        x2?: number;
        y2?: number;
        r?: number;
        cue?: string;
      }[];
    }
  | { type: "person_cue"; cue: string }
  | { type: "legend"; name: string }
  | { type: "speaker"; name: string }
  | {
      type: "link";
      target: "media" | "passage" | "chart";
      name?: string;
      id?: number;
    }
  | { type: "placeholder" }
  | { type: "blank"; id: string; width?: "short" | "medium" | "long" };

export interface RichBlock {
  type: "paragraph";
  content: RichInline[];
}

export interface RichDoc {
  type: "doc";
  content: RichBlock[];
}

/** A link the page may open: web and email addresses only. */
export function safeHref(value: unknown): string | null {
  if (typeof value !== "string") return null;
  const href = value.trim();
  return /^(https?:\/\/|mailto:)\S+$/i.test(href) && href.length <= 2048
    ? href
    : null;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return !!value && typeof value === "object" && !Array.isArray(value);
}

export function asDoc(value: unknown): RichDoc | null {
  if (
    !isRecord(value) ||
    value.type !== "doc" ||
    !Array.isArray(value.content)
  ) {
    return null;
  }
  const content: RichBlock[] = [];
  for (const block of value.content) {
    if (!isRecord(block) || !Array.isArray(block.content)) continue;
    const inlines: RichInline[] = [];
    for (const node of block.content) {
      if (isRecord(node) && typeof node.type === "string") {
        inlines.push(node as unknown as RichInline);
      }
    }
    content.push({ type: "paragraph", content: inlines });
  }
  if (content.length === 0) return null;
  return { type: "doc", content };
}

/** Visible text of a document, for option labels and answer-key lines. */
export function plainText(value: unknown): string {
  const doc = asDoc(value);
  if (!doc) return typeof value === "string" ? value : "";
  const parts: string[] = [];
  for (const block of doc.content) {
    for (const node of block.content) {
      switch (node.type) {
        case "text":
          parts.push(node.text);
          break;
        case "speaker":
        case "legend":
          parts.push(node.name);
          break;
        case "grammar_ref":
          parts.push(`§${node.section}`);
          break;
        case "verse_ref":
          parts.push(`[${node.ref}]`);
          break;
        case "footnote":
          parts.push(` (${node.text})`);
          break;
        default:
          break;
      }
    }
    parts.push(" ");
  }
  return parts.join("").replace(/\s+/g, " ").trim();
}

export function blankIds(value: unknown): string[] {
  const doc = asDoc(value);
  if (!doc) return [];
  const ids: string[] = [];
  for (const block of doc.content) {
    for (const node of block.content) {
      if (node.type === "blank") ids.push(node.id);
    }
  }
  return ids;
}

/**
 * The prompt without the line of underscores it ends on ("Find the smikhut:
 * ______"). Items with their own answer box drop it: the box is the line.
 */
export function withoutWritingLine(value: unknown): RichDoc | null {
  const doc = asDoc(value);
  if (!doc) return null;
  const content = doc.content.map((block) => ({
    ...block,
    content: [...block.content],
  }));
  const last = content.at(-1);
  const node = last?.content.at(-1);
  if (!last || node?.type !== "text") return doc;
  const text = node.text.replace(/[\s:]*_{3,}[\s_.]*$/, (cut) =>
    cut.trimStart().startsWith(":") ? ":" : "",
  );
  if (text === node.text) return doc;
  if (text.trim() === "") last.content.pop();
  else last.content[last.content.length - 1] = { ...node, text };
  return { ...doc, content };
}

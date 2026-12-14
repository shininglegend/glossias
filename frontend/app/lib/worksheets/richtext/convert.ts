// The editor stores TipTap JSON while it is open and the worksheet stores the
// rich-text document from schemas/worksheets/richtext.schema.json. These two
// functions are the only place that shape is translated.

import type { JSONContent } from "@tiptap/core";
import {
  safeHref,
  type RichDoc,
  type RichInline,
  type RichLang,
} from "../student/richText";

type MediaNode = Extract<RichInline, { type: "media" }>;

export function emptyDoc(): RichDoc {
  return { type: "doc", content: [{ type: "paragraph", content: [] }] };
}

export function docToEditor(doc: RichDoc | null): JSONContent {
  const source = doc && doc.content.length > 0 ? doc : emptyDoc();
  return {
    type: "doc",
    content: source.content.map((block) => ({
      type: "paragraph",
      content: block.content.map(inlineToEditor),
    })),
  };
}

export function editorToDoc(json: JSONContent): RichDoc {
  const blocks = (json.content ?? []).filter(
    (node) => node.type === "paragraph",
  );
  const content = (blocks.length > 0 ? blocks : [{}]).map((block) => ({
    type: "paragraph" as const,
    content: (block.content ?? []).flatMap((node) => {
      const inline = editorToInline(node);
      return inline ? [inline] : [];
    }),
  }));
  return { type: "doc", content };
}

function inlineToEditor(node: RichInline): JSONContent {
  if (node.type === "text") {
    const marks: JSONContent["marks"] = [];
    if (node.bold) marks.push({ type: "bold" });
    if (node.italic) marks.push({ type: "italic" });
    if (node.underline) marks.push({ type: "underline" });
    if (node.href)
      marks.push({ type: "hyperlink", attrs: { href: node.href } });
    if (node.lang) marks.push({ type: "lang", attrs: { lang: node.lang } });
    return marks.length > 0
      ? { type: "text", text: node.text, marks }
      : { type: "text", text: node.text };
  }
  const { type, ...attrs } = node;
  return { type, attrs: definedAttrs(attrs) };
}

function editorToInline(node: JSONContent): RichInline | null {
  if (node.type === "text") {
    if (!node.text) return null;
    const marks = node.marks ?? [];
    const lang = marks.find((mark) => mark.type === "lang")?.attrs?.lang;
    const text: RichInline = { type: "text", text: node.text };
    if (lang === "en" || lang === "target") text.lang = lang as RichLang;
    if (marks.some((mark) => mark.type === "bold")) text.bold = true;
    if (marks.some((mark) => mark.type === "italic")) text.italic = true;
    if (marks.some((mark) => mark.type === "underline")) text.underline = true;
    const href = safeHref(
      marks.find((mark) => mark.type === "hyperlink")?.attrs?.href,
    );
    if (href) text.href = href;
    return text;
  }
  const attrs = node.attrs ?? {};
  switch (node.type) {
    case "grammar_ref":
      return stringAttr(attrs.section)
        ? { type: "grammar_ref", section: String(attrs.section) }
        : null;
    case "verse_ref":
      return stringAttr(attrs.ref)
        ? { type: "verse_ref", ref: String(attrs.ref) }
        : null;
    case "footnote":
      return stringAttr(attrs.id) && stringAttr(attrs.text)
        ? { type: "footnote", id: String(attrs.id), text: String(attrs.text) }
        : null;
    case "media": {
      const kind = attrs.kind;
      if (kind !== "image" && kind !== "audio" && kind !== "video") return null;
      const media: MediaNode = { type: "media", kind };
      const id = numberAttr(attrs.media_id);
      if (id) media.media_id = id;
      if (stringAttr(attrs.url)) media.url = String(attrs.url);
      if (stringAttr(attrs.alt)) media.alt = String(attrs.alt);
      const start = numberAttr(attrs.start_seconds, true);
      const end = numberAttr(attrs.end_seconds, true);
      if (start !== undefined) media.start_seconds = start;
      if (end !== undefined) media.end_seconds = end;
      const overlays = overlayAttr(attrs.overlays);
      if (overlays) media.overlays = overlays;
      return media;
    }
    case "person_cue":
      return stringAttr(attrs.cue)
        ? { type: "person_cue", cue: String(attrs.cue) }
        : null;
    case "legend":
      return stringAttr(attrs.name)
        ? { type: "legend", name: String(attrs.name) }
        : null;
    case "speaker":
      return stringAttr(attrs.name)
        ? { type: "speaker", name: String(attrs.name) }
        : null;
    case "link": {
      const target = attrs.target;
      if (target !== "media" && target !== "passage" && target !== "chart") {
        return null;
      }
      const link: RichInline = { type: "link", target };
      if (stringAttr(attrs.name)) link.name = String(attrs.name);
      const id = numberAttr(attrs.id);
      if (id) link.id = id;
      return link;
    }
    case "placeholder":
      return { type: "placeholder" };
    case "blank": {
      if (!stringAttr(attrs.id)) return null;
      const blank: RichInline = { type: "blank", id: String(attrs.id) };
      if (
        attrs.width === "short" ||
        attrs.width === "medium" ||
        attrs.width === "long"
      ) {
        blank.width = attrs.width;
      }
      return blank;
    }
    default:
      return null;
  }
}

function definedAttrs(attrs: object): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(attrs)) {
    if (value !== undefined) out[key] = value;
  }
  return out;
}

function overlayAttr(value: unknown): MediaNode["overlays"] {
  if (!Array.isArray(value) || value.length === 0) return undefined;
  return value as MediaNode["overlays"];
}

function stringAttr(value: unknown): boolean {
  return typeof value === "string" && value.length > 0;
}

function numberAttr(value: unknown, allowZero = false): number | undefined {
  const n = typeof value === "number" ? value : Number.NaN;
  if (!Number.isFinite(n) || n < 0) return undefined;
  if (!allowZero && n < 1) return undefined;
  return n;
}

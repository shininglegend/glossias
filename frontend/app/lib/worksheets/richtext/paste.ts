// Paste cleanup for the rich-text editor. Word, Logos, Accordance, and PDF
// pastes are stored as the worksheet rich-text document, so invisible bidi
// controls and Hebrew presentation forms have to come off first. Word's red
// runs are the answer key, not prompt formatting: they are returned separately
// so the editor can hand them to the answer fields.

import { safeHref } from "../student/richText";

const BIDI = /[\u00AD\u061C\u200B-\u200F\u202A-\u202E\u2066-\u2069\uFEFF]/g;

export interface CleanedPaste {
  html: string;
  answers: string[];
}

/** NFC, strip direction marks, and fold Hebrew presentation forms. */
export function cleanText(value: string): string {
  let out = "";
  for (const ch of value) {
    const cp = ch.codePointAt(0) ?? 0;
    if (isBidiControl(cp)) continue;
    out += cp >= 0xfb1d && cp <= 0xfb4f ? ch.normalize("NFKD") : ch;
  }
  return out.normalize("NFC");
}

function isBidiControl(cp: number): boolean {
  return (
    cp === 0x00ad ||
    cp === 0x061c ||
    cp === 0xfeff ||
    (cp >= 0x200b && cp <= 0x200f) ||
    (cp >= 0x202a && cp <= 0x202e) ||
    (cp >= 0x2066 && cp <= 0x2069)
  );
}

export function cleanPastedText(value: string): string {
  return cleanText(value).replace(BIDI, "");
}

/** Turn clipboard HTML into paragraphs TipTap can read, and lift red text out. */
export function cleanPastedHtml(html: string): CleanedPaste {
  const doc = new DOMParser().parseFromString(html, "text/html");
  const answers: string[] = [];
  const body = walk(doc.body, answers, false).replace(/(?:<p>\s*<\/p>)+/g, "");
  const wrapped = body.includes("<p>") ? body : `<p>${body}</p>`;
  return { html: wrapped, answers };
}

function walk(node: Node, answers: string[], insideRed: boolean): string {
  if (node.nodeType === Node.TEXT_NODE) {
    const text = escapeHtml(cleanText(node.textContent ?? ""));
    if (insideRed) return "";
    return text;
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return "";
  const el = node as HTMLElement;
  const red = insideRed || isRedElement(el);
  if (red && !insideRed) {
    const text = cleanText(el.textContent ?? "")
      .replace(/\s+/g, " ")
      .trim();
    if (text) answers.push(text);
  }
  const tag = el.tagName.toLowerCase();
  if (tag === "br") return red ? "" : " ";
  const inner = Array.from(el.childNodes)
    .map((child) => walk(child, answers, red))
    .join("");
  if (red) return "";
  if (tag === "b" || tag === "strong") return `<strong>${inner}</strong>`;
  if (tag === "i" || tag === "em") return `<em>${inner}</em>`;
  if (tag === "u") return `<u>${inner}</u>`;
  if (tag === "a") {
    const href = safeHref(el.getAttribute("href"));
    return href ? `<a href="${escapeAttr(href)}">${inner}</a>` : inner;
  }
  if (tag === "p" || tag === "div" || tag === "li") return `<p>${inner}</p>`;
  return inner;
}

function isRedElement(el: HTMLElement): boolean {
  return isRedColor(declaredColor(el));
}

function declaredColor(el: HTMLElement): string {
  const attr = el.getAttribute("color");
  if (attr) return attr;
  const style = el.getAttribute("style") ?? "";
  const match = style.match(/(?:^|;)\s*color\s*:\s*([^;]+)/i);
  return match?.[1]?.trim() ?? "";
}

export function isRedColor(value: string): boolean {
  const v = value.trim().toLowerCase();
  if (!v) return false;
  if (v === "red" || v === "darkred") return true;
  const hex = v.match(/^#([0-9a-f]{3}|[0-9a-f]{6})$/);
  if (hex) {
    const raw = hex[1];
    const full =
      raw.length === 3
        ? raw
            .split("")
            .map((c) => c + c)
            .join("")
        : raw;
    const n = Number.parseInt(full, 16);
    return isRedRgb((n >> 16) & 255, (n >> 8) & 255, n & 255);
  }
  const rgb = v.match(/^rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)/);
  if (rgb) return isRedRgb(Number(rgb[1]), Number(rgb[2]), Number(rgb[3]));
  return false;
}

function isRedRgb(r: number, g: number, b: number): boolean {
  return r >= 180 && g <= 80 && b <= 80;
}

function escapeAttr(value: string): string {
  return escapeHtml(value).replaceAll('"', "&quot;");
}

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;");
}

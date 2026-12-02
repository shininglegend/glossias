// Answer normalization per language. Mirrors
// src/pkg/worksheets/grading/normalize.go rule for rule.

import {
  LanguageGreek,
  LanguageHebrew,
  LanguageNotation,
  MarkAccents,
  MarkBreathings,
  MarkDagesh,
  MarkDiaeresis,
  MarkIotaSubscript,
  MarkShinSinDots,
  MarkVowels,
  gradedSet,
} from "./langpack";

// Go's unicode.IsSpace set. JavaScript's \s differs (it adds U+FEFF and
// drops U+0085), so it is spelled out to keep both ports identical.
const SPACE =
  "\\t\\n\\v\\f\\r \\u0085\\u00A0\\u1680\\u2000-\\u200A\\u2028\\u2029\\u202F\\u205F\\u3000";
const isSpace = (ch: string) => new RegExp(`^[${SPACE}]$`, "u").test(ch);
const PUNCT = /^\p{P}$/u;
const NONSPACING = /^\p{Mn}$/u;

export function normalize(
  lang: string,
  s: string,
  graded: string[] | null,
): string {
  switch (lang) {
    case LanguageHebrew:
      return normalizeHebrew(s, gradedSet(lang, graded));
    case LanguageGreek:
      return normalizeGreek(s, gradedSet(lang, graded));
    case LanguageNotation:
      return normalizeNotation(s);
    default:
      return normalizeLatin(s);
  }
}

function isInvisible(cp: number): boolean {
  return (
    cp === 0x00ad ||
    cp === 0x061c ||
    cp === 0xfeff ||
    (cp >= 0x200b && cp <= 0x200f) ||
    (cp >= 0x202a && cp <= 0x202e) ||
    (cp >= 0x2066 && cp <= 0x2069)
  );
}

function isDash(cp: number): boolean {
  return (
    cp === 0x2d ||
    cp === 0x05be ||
    (cp >= 0x2010 && cp <= 0x2015) ||
    cp === 0x2212
  );
}

export function collapseSpaces(s: string): string {
  return s
    .split(new RegExp(`[${SPACE}]+`, "u"))
    .filter((w) => w !== "")
    .join(" ");
}

function foldHebrewPresentation(s: string): string {
  let out = "";
  for (const ch of s) {
    const cp = ch.codePointAt(0)!;
    out += cp >= 0xfb1d && cp <= 0xfb4f ? ch.normalize("NFKD") : ch;
  }
  return out;
}

function normalizeHebrew(s: string, graded: Set<string>): string {
  s = foldHebrewPresentation(s).normalize("NFD");
  let out = "";
  for (const ch of s) {
    let cp = ch.codePointAt(0)!;
    if (isInvisible(cp)) continue;
    if (cp >= 0x0591 && cp <= 0x05af) continue; // cantillation, oleh
    if (cp === 0x05bd || cp === 0x05bf || cp === 0x05c4 || cp === 0x05c5)
      continue; // meteg, rafe, upper and lower dots
    if (cp === 0x05ba) cp = 0x05b9; // holem haser for vav
    if (cp === 0x05c7) cp = 0x05b8; // qamats qatan
    if (cp >= 0x05b0 && cp <= 0x05bb) {
      if (!graded.has(MarkVowels)) continue;
    } else if (cp === 0x05bc) {
      if (!graded.has(MarkDagesh)) continue;
    } else if (cp === 0x05c1 || cp === 0x05c2) {
      if (!graded.has(MarkShinSinDots)) continue;
    } else if (isDash(cp) || cp === 0x05c0) {
      cp = 0x20; // maqaf, hyphens, paseq
    } else if (PUNCT.test(String.fromCodePoint(cp))) {
      continue;
    }
    out += String.fromCodePoint(cp);
  }
  return collapseSpaces(out.normalize("NFC"));
}

const HEBREW_FINALS: Record<string, string> = {
  ך: "כ",
  ם: "מ",
  ן: "נ",
  ף: "פ",
  ץ: "צ",
};

/** Maps final letters to regular forms; used only to detect a final-letter slip. */
export function foldHebrewFinals(s: string): string {
  let out = "";
  for (const ch of s) out += HEBREW_FINALS[ch] ?? ch;
  return out;
}

function isGreekElision(cp: number): boolean {
  return (
    cp === 0x27 ||
    cp === 0x2019 ||
    cp === 0x02bc ||
    cp === 0x1fbd ||
    cp === 0x1fbf
  );
}

function normalizeGreek(s: string, graded: Set<string>): string {
  s = s.normalize("NFD").toLowerCase();
  let out = "";
  for (const ch of s) {
    const cp = ch.codePointAt(0)!;
    if (isInvisible(cp)) continue;
    if (isGreekElision(cp)) {
      out += "’";
      continue;
    }
    switch (cp) {
      case 0x0301:
      case 0x0300:
      case 0x0342:
        if (graded.has(MarkAccents)) out += ch;
        continue;
      case 0x0313:
      case 0x0314:
        if (graded.has(MarkBreathings)) out += ch;
        continue;
      case 0x0345:
        if (graded.has(MarkIotaSubscript)) out += ch;
        continue;
      case 0x0308:
        if (graded.has(MarkDiaeresis)) out += ch;
        continue;
      case 0x03c2:
      case 0x03f2:
        out += "σ";
        continue;
    }
    if (NONSPACING.test(ch)) continue;
    if (isDash(cp)) out += " ";
    else if (PUNCT.test(ch)) continue;
    else out += ch;
  }
  return collapseSpaces(out.normalize("NFC"));
}

function normalizeLatin(s: string): string {
  s = s.normalize("NFKD").toLowerCase();
  let out = "";
  for (const ch of s) {
    const cp = ch.codePointAt(0)!;
    if (isInvisible(cp) || NONSPACING.test(ch)) continue;
    if (isDash(cp)) out += " ";
    else if (PUNCT.test(ch)) continue;
    else out += ch;
  }
  return collapseSpaces(out.normalize("NFC"));
}

function normalizeNotation(s: string): string {
  let out = "";
  for (const ch of s.normalize("NFKC").toLowerCase()) {
    if (isSpace(ch) || isInvisible(ch.codePointAt(0)!)) continue;
    out += ch;
  }
  return out;
}

const PLAIN_NUMBER = /^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$/;

/** Reads a numeric answer; only plain decimal syntax, as in the Go version. */
export function parseNumber(s: string): number | null {
  let out = "";
  for (const ch of s.normalize("NFKC")) {
    if (isSpace(ch) || ch === "," || isInvisible(ch.codePointAt(0)!)) continue;
    out += ch;
  }
  if (!PLAIN_NUMBER.test(out)) return null;
  const v = Number(out);
  return Number.isFinite(v) ? v : null;
}

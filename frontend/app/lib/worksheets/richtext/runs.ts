// Language runs and mixed-script warnings for the rich-text editor.
// Hebrew and Greek letters are the worksheet's target language. Latin letters
// are English. Marks and punctuation stay with the surrounding letters.

import type { RichLang } from "../student/richText";

const HEBREW = /[\u0590-\u05FF]/u;
const GREEK = /[\u0370-\u03FF\u1F00-\u1FFF]/u;
const LATIN = /[A-Za-z\u00C0-\u024F]/u;

export type Script = "hebrew" | "greek" | "latin";

export function scriptOf(ch: string): Script | undefined {
  if (HEBREW.test(ch)) return "hebrew";
  if (GREEK.test(ch)) return "greek";
  if (LATIN.test(ch)) return "latin";
  return undefined;
}

export function langForScript(
  script: Script | undefined,
): RichLang | undefined {
  if (script === "hebrew" || script === "greek") return "target";
  if (script === "latin") return "en";
  return undefined;
}

export interface TextSegment {
  text: string;
  lang?: RichLang;
}

/** Split text so each segment is one language run. Neutrals follow the nearest letters. */
export function segmentByLang(text: string): TextSegment[] {
  const chars = Array.from(text);
  const langs: (RichLang | undefined)[] = chars.map((ch) =>
    langForScript(scriptOf(ch)),
  );
  let previous: RichLang | undefined;
  for (let i = 0; i < langs.length; i++) {
    if (langs[i]) previous = langs[i];
    else if (previous) langs[i] = previous;
  }
  let next: RichLang | undefined;
  for (let i = langs.length - 1; i >= 0; i--) {
    if (langs[i]) next = langs[i];
    else if (next) langs[i] = next;
  }
  const segments: TextSegment[] = [];
  for (let i = 0; i < chars.length; i++) {
    const lang = langs[i];
    const last = segments[segments.length - 1];
    if (last && last.lang === lang) last.text += chars[i];
    else segments.push({ text: chars[i], lang });
  }
  return segments.filter((segment) => segment.text.length > 0);
}

export interface TextRange {
  start: number;
  end: number;
}

/**
 * Words that mix alphabets, including a Greek ο beside a Latin o and a Latin v
 * standing in for ν. Offsets are UTF-16 indexes, matching ProseMirror.
 */
export function mixedScriptRanges(text: string): TextRange[] {
  const ranges: TextRange[] = [];
  const word = /\S+/g;
  for (const match of text.matchAll(word)) {
    const token = match[0];
    if (!mixesScripts(token)) continue;
    const start = match.index ?? 0;
    ranges.push({ start, end: start + token.length });
  }
  return ranges;
}

function mixesScripts(token: string): boolean {
  let hebrew = false;
  let greek = false;
  let latin = false;
  for (const ch of token) {
    const script = scriptOf(ch);
    if (script === "hebrew") hebrew = true;
    else if (script === "greek") greek = true;
    else if (script === "latin") latin = true;
  }
  const count = Number(hebrew) + Number(greek) + Number(latin);
  return count > 1;
}

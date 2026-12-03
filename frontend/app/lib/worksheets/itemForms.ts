import { normalize } from "./grading/normalize";

export interface GradedForm {
  answer: string;
  gradedAs: string;
}

export function docText(value: unknown): string {
  if (!value || typeof value !== "object") return "";
  const node = value as { text?: string; content?: unknown[] };
  const parts: string[] = [];
  if (node.text) parts.push(node.text);
  for (const child of node.content ?? []) {
    const text = docText(child);
    if (text) parts.push(text);
  }
  return parts.join(" ").trim();
}

export function textDoc(text: string, lang = "en") {
  return {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: text ? [{ type: "text", text, lang }] : [],
      },
    ],
  };
}

export function answerLanguage(sheetLang: string, configured: unknown): string {
  if (
    configured === "en" ||
    configured === "translit" ||
    configured === "notation" ||
    configured === "number"
  ) {
    return configured;
  }
  return sheetLang;
}

export function gradedForms(
  lang: string,
  answers: string[],
  marks: string[] | null,
): GradedForm[] {
  return answers
    .map((answer) => answer.trim())
    .filter(Boolean)
    .map((answer) => ({
      answer,
      gradedAs: normalize(lang, answer, marks),
    }));
}

export function sameGradedForm(forms: GradedForm[]): boolean {
  const seen = new Set<string>();
  for (const form of forms) {
    if (!form.gradedAs) continue;
    if (seen.has(form.gradedAs)) return true;
    seen.add(form.gradedAs);
  }
  return false;
}

export function hasTargetLetters(lang: string, text: string): boolean {
  if (lang === "he") return /\p{Script=Hebrew}/u.test(text);
  if (lang === "grc") return /\p{Script=Greek}/u.test(text);
  return true;
}

export function stringList(value: unknown): string[] {
  return Array.isArray(value)
    ? value.filter((row) => typeof row === "string")
    : [];
}

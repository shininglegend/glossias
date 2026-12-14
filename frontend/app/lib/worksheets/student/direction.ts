import type { StudentItem } from "~/types/worksheetStudent";
import { packFor } from "../grading/langpack";
import { clozeLanguage, gridConfig, responseConfig } from "./config";

export type AnswerLanguage =
  "target" | "en" | "translit" | "notation" | "number" | string;

export interface FieldDirection {
  dir: "rtl" | "ltr";
  lang: string;
  spellCheck: boolean;
  /** Hebrew target fields: the course grades consonants, not vowels. */
  vowelHint: boolean;
}

/** Direction, lang, and spellcheck for one answer box. */
export function fieldDirection(
  languageCode: string,
  answerLanguage: AnswerLanguage,
): FieldDirection {
  const pack = packFor(languageCode);
  const target = !answerLanguage || answerLanguage === "target";
  if (target && pack) {
    return {
      dir: pack.rightToLeft ? "rtl" : "ltr",
      lang: pack.code,
      spellCheck: false,
      vowelHint: pack.code === "he",
    };
  }
  return {
    dir: "ltr",
    lang: answerLanguage === "en" ? "en" : "en",
    spellCheck: answerLanguage === "en",
    vowelHint: false,
  };
}

export function worksheetDirection(languageCode: string): "rtl" | "ltr" {
  return packFor(languageCode)?.rightToLeft ? "rtl" : "ltr";
}

/** Pick a direction from the letters in a released answer. */
export function scriptDirection(
  text: string,
  fallback: "rtl" | "ltr",
): "rtl" | "ltr" {
  if (/[\u0590-\u05FF]/.test(text)) return "rtl";
  if (/[\u0370-\u03FF\u1F00-\u1FFF]/.test(text)) return "ltr";
  return fallback;
}

/**
 * The direction a student writes an item's answer in: right to left when its
 * boxes take the worksheet's RTL language. Choices, matching and checklists
 * keep left to right.
 */
export function answerDirection(
  item: StudentItem,
  languageCode: string,
): "rtl" | "ltr" {
  switch (item.type) {
    case "response":
      return fieldDirection(languageCode, responseConfig(item.config).language)
        .dir;
    case "cloze":
      return fieldDirection(languageCode, clozeLanguage(item.config)).dir;
    case "grid":
      return fieldDirection(languageCode, gridConfig(item.config).language).dir;
    default:
      return "ltr";
  }
}

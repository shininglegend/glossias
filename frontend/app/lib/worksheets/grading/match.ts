// Answer matching with slip detection, sets, numbers and patterns. Mirrors
// src/pkg/worksheets/grading/match.go.

import {
  LanguageGreek,
  LanguageHebrew,
  LanguageNumber,
  gradedSet,
  packs,
} from "./langpack";
import { foldHebrewFinals, normalize, parseNumber } from "./normalize";

export interface TextMatch {
  correct: boolean;
  matched_index: number;
  final_form_slip: boolean;
  mark_slips: string[];
}

export function matchText(
  lang: string,
  answer: string,
  accepted: string[],
  graded: string[] | null,
): TextMatch {
  const got = normalize(lang, answer, graded);
  const res: TextMatch = {
    correct: false,
    matched_index: -1,
    final_form_slip: false,
    mark_slips: [],
  };
  if (got === "") return res;
  for (let i = 0; i < accepted.length; i++) {
    if (got === normalize(lang, accepted[i], graded)) {
      return { ...res, correct: true, matched_index: i };
    }
  }
  if (lang !== LanguageHebrew && lang !== LanguageGreek) return res;
  const fold = (s: string) =>
    lang === LanguageHebrew ? foldHebrewFinals(s) : s;
  const gotLetters = normalize(lang, answer, null);
  const active = gradedSet(lang, graded);
  for (let i = 0; i < accepted.length; i++) {
    const keyLetters = normalize(lang, accepted[i], null);
    if (fold(gotLetters) !== fold(keyLetters)) continue;
    res.matched_index = i;
    res.final_form_slip = gotLetters !== keyLetters;
    for (const c of packs[lang].markCategories) {
      if (!active.has(c)) continue;
      if (
        fold(normalize(lang, answer, [c])) !==
        fold(normalize(lang, accepted[i], [c]))
      ) {
        res.mark_slips.push(c);
      }
    }
    return res;
  }
  return res;
}

/** One blank, cell or set slot: numbers compare by value, the rest via matchText. */
export function matchPart(
  lang: string,
  answer: string,
  accepted: string[],
  graded: string[] | null,
): TextMatch {
  if (lang !== LanguageNumber) return matchText(lang, answer, accepted, graded);
  const res: TextMatch = {
    correct: false,
    matched_index: -1,
    final_form_slip: false,
    mark_slips: [],
  };
  for (let i = 0; i < accepted.length; i++) {
    const v = parseNumber(accepted[i]);
    if (v === null) continue;
    if (matchNumber(answer, { min: v, max: v }).correct) {
      return { ...res, correct: true, matched_index: i };
    }
  }
  return res;
}

/** Dropdown answers are option ids, compared exactly after trimming. */
export function matchOption(answer: string, accepted: string[]): boolean {
  const a = answer.trim();
  return a !== "" && accepted.includes(a);
}

export interface NumberRange {
  min: number;
  max: number;
}

export function matchNumber(
  answer: string,
  r: NumberRange,
): { correct: boolean; parsed: boolean } {
  const v = parseNumber(answer);
  if (v === null) return { correct: false, parsed: false };
  const eps = 1e-9;
  return { correct: v >= r.min - eps && v <= r.max + eps, parsed: true };
}

/** Full-match test; patterns must be valid in both RE2 and JavaScript. */
export function matchesPattern(pattern: string, value: string): boolean {
  if (pattern === "") return true;
  try {
    return new RegExp(`^(?:${pattern})$`, "u").test(value);
  } catch {
    return false;
  }
}

export const CreditProportional = "proportional";
export const CreditAllOrNothing = "all_or_nothing";

export interface SetRule {
  need?: number;
  credit?: string;
}

export function setFraction(
  rule: SetRule,
  found: number,
  total: number,
): number {
  let need = rule.need ?? 0;
  if (need <= 0 || need > total) need = total;
  if (need === 0) return 0;
  found = Math.min(found, need);
  if (rule.credit === CreditAllOrNothing) return found === need ? 1 : 0;
  return found / need;
}

/** Pairs order-free answers with targets (each a list of alternatives), maximizing matches. */
export function matchSet(
  lang: string,
  answers: string[],
  targets: string[][],
  graded: string[] | null,
): { matched: number; targetOf: number[] } {
  const ok = answers.map((a) =>
    targets.map((t) => matchPart(lang, a, t, graded).correct),
  );
  const targetOf = answers.map(() => -1);
  const answerOf = targets.map(() => -1);
  const tryAssign = (i: number, seen: boolean[]): boolean => {
    for (let j = 0; j < targets.length; j++) {
      if (!ok[i][j] || seen[j]) continue;
      seen[j] = true;
      if (answerOf[j] === -1 || tryAssign(answerOf[j], seen)) {
        answerOf[j] = i;
        targetOf[i] = j;
        return true;
      }
    }
    return false;
  };
  let matched = 0;
  for (let i = 0; i < answers.length; i++) {
    if (
      tryAssign(
        i,
        targets.map(() => false),
      )
    )
      matched++;
  }
  return { matched, targetOf };
}

export function roundPoints(v: number): number {
  return Math.round(v * 100) / 100;
}

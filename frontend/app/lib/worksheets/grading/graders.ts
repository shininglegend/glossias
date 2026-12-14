// Per-type auto-graders. Mirrors src/pkg/worksheets/grading/graders.go; the
// field names read from config, answer_key and responses are the grader
// contract in WORKSHEETS.md.

import { LanguageNumber, LanguageTargetName } from "./langpack";
import {
  CreditAllOrNothing,
  type NumberRange,
  matchNumber,
  matchOption,
  matchPart,
  matchSet,
  matchText,
  matchesPattern,
  roundPoints,
  setFraction,
} from "./match";
import { normalize, parseNumber } from "./normalize";

export type GradingMode =
  "auto" | "auto_then_ai" | "ai" | "teacher" | "completion" | "none";

export type Verdict =
  | "correct"
  | "partial"
  | "incorrect"
  | "needs_ai"
  | "needs_teacher"
  | "complete"
  | "incomplete"
  | "unanswered"
  | "ungraded";

export const isPending = (v: Verdict) =>
  v === "needs_ai" || v === "needs_teacher";

export interface GradableItem {
  type: string;
  points: number;
  grading: GradingMode | string;
  language: string;
  graded_marks: string[] | null;
  config?: unknown;
  answer_key?: unknown;
}

export interface PartResult {
  key: string;
  correct: boolean;
  final_form_slip?: boolean;
  mark_slips?: string[];
  bad_format?: boolean;
}

export interface GradeResult {
  verdict: Verdict;
  points: number;
  max_points: number;
  parts: PartResult[];
  reason?: string;
}

type Obj = Record<string, unknown>;
const obj = (v: unknown): Obj =>
  v && typeof v === "object" && !Array.isArray(v) ? (v as Obj) : {};
const str = (v: unknown): string => (typeof v === "string" ? v : "");
const num = (v: unknown): number => (typeof v === "number" ? v : 0);
const strs = (v: unknown): string[] =>
  Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];
const strMap = (v: unknown): Record<string, string> => {
  const out: Record<string, string> = {};
  for (const [k, x] of Object.entries(obj(v))) out[k] = str(x);
  return out;
};
const sortedKeys = (m: Obj) => Object.keys(m).sort();
const anyFilled = (m: Record<string, string>) =>
  Object.values(m).some((v) => v !== "");

export function grade(item: GradableItem, response: unknown): GradeResult {
  const res: GradeResult = {
    verdict: "ungraded",
    points: 0,
    max_points: item.points,
    parts: [],
  };
  switch (item.type) {
    case "instruction":
    case "section":
      return res;
    case "task":
      return gradeTask(item, response, res);
    case "duration":
      return gradeDuration(response, res);
    case "print":
      return gradePrint(response, res);
    case "group":
      throw new Error(
        "grading: grade a group's children, then call gradeGroup",
      );
  }
  if (item.grading === "none") return res;
  switch (item.type) {
    case "response":
      return gradeResponse(item, response, res);
    case "cloze":
      return gradeCloze(item, response, res);
    case "choice":
      return gradeChoice(item, response, res);
    case "match":
      return gradeMatch(item, response, res);
    case "grid":
      return gradeGrid(item, response, res);
    case "select":
      return gradeSelect(item, response, res);
    case "group":
      throw new Error(
        "grading: grade a group's children, then call gradeGroup",
      );
  }
  throw new Error(`grading: unknown item type "${item.type}"`);
}

function answerLanguage(item: GradableItem, configured: string): string {
  return configured === "" || configured === LanguageTargetName
    ? item.language
    : configured;
}

function scored(res: GradeResult, fraction: number): GradeResult {
  res.points = roundPoints(res.max_points * fraction);
  res.verdict =
    fraction >= 1 ? "correct" : fraction <= 0 ? "incorrect" : "partial";
  return res;
}

function applyMode(
  item: GradableItem,
  res: GradeResult,
  fraction: number,
): GradeResult {
  switch (item.grading) {
    case "completion":
      res.points = res.max_points;
      res.verdict = "complete";
      return res;
    case "teacher":
      res.points = 0;
      res.verdict = "needs_teacher";
      return res;
    case "auto_then_ai":
    case "ai":
      if (fraction >= 1) return scored(res, 1);
      res.points = 0;
      res.verdict = "needs_ai";
      return res;
    default:
      return scored(res, fraction);
  }
}

function gradeResponse(
  item: GradableItem,
  response: unknown,
  res: GradeResult,
): GradeResult {
  const cfg = obj(item.config);
  const key = obj(item.answer_key);
  const resp = obj(response);
  const lang = answerLanguage(item, str(cfg.language));
  if (str(cfg.answer_shape) === "set") {
    const answers = strs(resp.items).filter((s) => s.trim() !== "");
    if (answers.length === 0) {
      res.verdict = "unanswered";
      return res;
    }
    const targets = Array.isArray(key.targets) ? key.targets.map(strs) : [];
    const { matched, targetOf } = matchSet(
      lang,
      answers,
      targets,
      item.graded_marks,
    );
    answers.forEach((_, i) =>
      res.parts.push({ key: `item:${i}`, correct: targetOf[i] >= 0 }),
    );
    const fraction = setFraction(
      { need: num(key.need), credit: str(key.credit) },
      matched,
      targets.length,
    );
    return applyMode(item, res, fraction);
  }
  const text = str(resp.text);
  if (text.trim() === "") {
    res.verdict = "unanswered";
    return res;
  }
  if (item.grading === "teacher" || item.grading === "completion") {
    return applyMode(item, res, 0);
  }
  const part: PartResult = { key: "", correct: false };
  if (lang === LanguageNumber) {
    let correct = false;
    let parsed = false;
    const accepted = strs(key.accepted);
    const range = key.range ? (obj(key.range) as unknown as NumberRange) : null;
    if (range) {
      ({ correct, parsed } = matchNumber(text, {
        min: num(range.min),
        max: num(range.max),
      }));
    } else {
      for (const a of accepted) {
        const v = parseNumber(a);
        if (v === null) continue;
        const m = matchNumber(text, { min: v, max: v });
        correct = correct || m.correct;
        parsed = m.parsed;
      }
      if (accepted.length === 0) parsed = parseNumber(text) !== null;
    }
    if (!parsed) res.reason = "not_a_number";
    part.correct = correct;
  } else {
    const m = matchText(
      lang,
      text,
      [...strs(key.accepted), ...strs(key.aliases)],
      item.graded_marks,
    );
    part.correct = m.correct;
    part.final_form_slip = m.final_form_slip;
    part.mark_slips = m.mark_slips;
  }
  res.parts.push(part);
  return applyMode(item, res, part.correct ? 1 : 0);
}

function gradeCloze(
  item: GradableItem,
  response: unknown,
  res: GradeResult,
): GradeResult {
  const cfg = obj(item.config);
  const key = obj(item.answer_key);
  const blanks = obj(key.blanks);
  const given = strMap(obj(response).blanks);
  const lang = answerLanguage(item, str(cfg.language));
  if (!anyFilled(given)) {
    res.verdict = "unanswered";
    return res;
  }
  let right = 0;
  const ids = sortedKeys(blanks);
  for (const id of ids) {
    const m = matchPart(
      lang,
      given[id] ?? "",
      strs(obj(blanks[id]).accepted),
      item.graded_marks,
    );
    res.parts.push({
      key: id,
      correct: m.correct,
      final_form_slip: m.final_form_slip,
      mark_slips: m.mark_slips,
    });
    if (m.correct) right++;
  }
  return applyMode(
    item,
    res,
    setFraction({ credit: str(key.credit) }, right, ids.length),
  );
}

function gradeChoice(
  item: GradableItem,
  response: unknown,
  res: GradeResult,
): GradeResult {
  const multi = obj(item.config).multi === true;
  const key = obj(item.answer_key);
  const correct = strs(key.correct);
  const picked = [...new Set(strs(obj(response).selected).filter((s) => s))];
  if (picked.length === 0) {
    res.verdict = "unanswered";
    return res;
  }
  let hits = 0;
  let wrong = 0;
  for (const s of picked) {
    const ok = correct.includes(s);
    res.parts.push({ key: s, correct: ok });
    if (ok) hits++;
    else wrong++;
  }
  let fraction = 0;
  if (!multi) fraction = picked.length === 1 && hits === 1 ? 1 : 0;
  else if (str(key.credit) === CreditAllOrNothing)
    fraction = wrong === 0 && hits === correct.length ? 1 : 0;
  else if (correct.length > 0)
    fraction = Math.max(0, (hits - wrong) / correct.length);
  return applyMode(item, res, fraction);
}

function gradeMatch(
  item: GradableItem,
  response: unknown,
  res: GradeResult,
): GradeResult {
  const key = obj(item.answer_key);
  const pairs = strMap(key.pairs);
  const given = strMap(obj(response).pairs);
  if (!anyFilled(given)) {
    res.verdict = "unanswered";
    return res;
  }
  let right = 0;
  for (const from of sortedKeys(pairs)) {
    const ok = given[from] === pairs[from];
    res.parts.push({ key: from, correct: ok });
    if (ok) right++;
  }
  return applyMode(
    item,
    res,
    setFraction({ credit: str(key.credit) }, right, Object.keys(pairs).length),
  );
}

function gradeGrid(
  item: GradableItem,
  response: unknown,
  res: GradeResult,
): GradeResult {
  const cfg = obj(item.config);
  const cellCfg = obj(cfg.cells);
  const key = obj(item.answer_key);
  const cells = obj(key.cells);
  const given = strMap(obj(response).cells);
  if (!anyFilled(given)) {
    res.verdict = "unanswered";
    return res;
  }
  let right = 0;
  const ids = sortedKeys(cells);
  for (const id of ids) {
    const c = obj(cellCfg[id]);
    const lang =
      str(c.language) === ""
        ? answerLanguage(item, str(cfg.language))
        : answerLanguage(item, str(c.language));
    const value = given[id] ?? "";
    const part: PartResult = { key: id, correct: false };
    if (str(c.input) === "dropdown") {
      // Option ids compare exactly; vowel options would otherwise normalize alike.
      part.correct = matchOption(value, strs(obj(cells[id]).accepted));
    } else if (
      // The pattern checks the normalized value, so "3 + 2" passes a "3+2" pattern.
      value !== "" &&
      !matchesPattern(str(c.pattern), normalize(lang, value, null))
    ) {
      part.bad_format = true;
    } else {
      const m = matchPart(
        lang,
        value,
        strs(obj(cells[id]).accepted),
        item.graded_marks,
      );
      part.correct = m.correct;
      part.final_form_slip = m.final_form_slip;
      part.mark_slips = m.mark_slips;
    }
    res.parts.push(part);
    if (part.correct) right++;
  }
  return applyMode(
    item,
    res,
    setFraction({ credit: str(key.credit) }, right, ids.length),
  );
}

function gradeSelect(
  item: GradableItem,
  response: unknown,
  res: GradeResult,
): GradeResult {
  const max = num(obj(item.config).max_selections);
  const key = obj(item.answer_key);
  const targets = Array.isArray(key.targets) ? key.targets.map(obj) : [];
  const chosen = new Map<string, Set<number>>();
  let count = 0;
  const selections = obj(response).selections;
  for (const s of Array.isArray(selections) ? selections.map(obj) : []) {
    const label = str(s.label);
    const unit = num(s.unit);
    if (!chosen.has(label)) chosen.set(label, new Set());
    const set = chosen.get(label)!;
    if (!set.has(unit)) {
      set.add(unit);
      count++;
    }
  }
  if (count === 0) {
    res.verdict = "unanswered";
    return res;
  }
  if (max > 0 && count > max) {
    res.reason = "too_many_selections";
    return applyMode(item, res, 0);
  }
  let found = 0;
  targets.forEach((t, i) => {
    const units = Array.isArray(t.units)
      ? t.units.filter((u): u is number => typeof u === "number")
      : [];
    const set = chosen.get(str(t.label));
    const ok = units.length > 0 && units.every((u) => set?.has(u) ?? false);
    res.parts.push({ key: `target:${i}`, correct: ok });
    if (ok) found++;
  });
  return applyMode(
    item,
    res,
    setFraction(
      { need: num(key.need), credit: str(key.credit) },
      found,
      targets.length,
    ),
  );
}

function gradeTask(
  item: GradableItem,
  response: unknown,
  res: GradeResult,
): GradeResult {
  const boxes = Math.max(num(obj(item.config).boxes), 1);
  const checked = obj(response).checked;
  const ticked = Array.isArray(checked)
    ? checked.filter((c) => c === true).length
    : 0;
  if (ticked >= boxes) {
    res.verdict = "complete";
    res.points = res.max_points;
  } else res.verdict = "incomplete";
  return res;
}

function gradeDuration(response: unknown, res: GradeResult): GradeResult {
  const r = obj(response);
  const hasM = typeof r.minutes === "number";
  const hasS = typeof r.seconds === "number";
  if (!hasM && !hasS) {
    res.verdict = "incomplete";
    return res;
  }
  const m = hasM ? (r.minutes as number) : 0;
  const s = hasS ? (r.seconds as number) : 0;
  const ok =
    Number.isInteger(m) &&
    Number.isInteger(s) &&
    m >= 0 &&
    s >= 0 &&
    s < 60 &&
    m * 60 + s > 0;
  if (ok) {
    res.verdict = "complete";
    res.points = res.max_points;
  } else res.verdict = "incomplete";
  return res;
}

function gradePrint(response: unknown, res: GradeResult): GradeResult {
  if (obj(response).done === true) {
    res.verdict = "complete";
    res.points = res.max_points;
  } else res.verdict = "incomplete";
  return res;
}

export type GroupScoring = "sum" | "best_k" | "all_or_nothing";

/** Combines child results; see GradeGroup in graders.go for the rules. */
export function gradeGroup(
  scoring: GroupScoring | string,
  k: number,
  points: number,
  children: Pick<GradeResult, "verdict" | "points" | "max_points">[],
): GradeResult {
  const res: GradeResult = {
    verdict: "ungraded",
    points: 0,
    max_points: 0,
    parts: [],
  };
  let total = 0;
  let maxTotal = 0;
  let credit = 0;
  let allRight = true;
  let pendingAI = false;
  let pendingTeacher = false;
  children.forEach((c, i) => {
    if (c.verdict === "ungraded") return;
    pendingAI ||= c.verdict === "needs_ai";
    pendingTeacher ||= c.verdict === "needs_teacher";
    total += c.points;
    maxTotal += c.max_points;
    let share = 0;
    if (c.max_points > 0) share = c.points / c.max_points;
    else if (c.verdict === "correct" || c.verdict === "complete") share = 1;
    credit += share;
    const right = share >= 1;
    allRight &&= right;
    res.parts.push({ key: `child:${i}`, correct: right });
  });
  res.max_points = scoring === "best_k" ? points : maxTotal;
  if (pendingTeacher) res.verdict = "needs_teacher";
  else if (pendingAI) res.verdict = "needs_ai";
  if (isPending(res.verdict)) {
    res.points = 0;
    return res;
  }
  let fraction = 0;
  if (scoring === "best_k") {
    if (k <= 0) k = children.length;
    if (k > 0) fraction = Math.min(1, credit / k);
  } else if (scoring === "all_or_nothing") {
    if (allRight && res.parts.length > 0) fraction = 1;
  } else if (maxTotal > 0) fraction = total / maxTotal;
  else if (allRight && res.parts.length > 0) fraction = 1;
  return scored(res, fraction);
}

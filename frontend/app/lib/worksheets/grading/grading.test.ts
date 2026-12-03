// @vitest-environment node
// Runs the fixtures shared with the Go grader
// (src/pkg/worksheets/grading/testdata). Both ports must pass every case.
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import {
  type GradableItem,
  type GradeResult,
  effectiveGradedMarks,
  grade,
  gradeGroup,
  matchText,
  matchesPattern,
  normalize,
} from "./index";

const testdata = new URL(
  "../../../../../src/pkg/worksheets/grading/testdata/",
  import.meta.url,
);

function cases<T>(name: string): T[] {
  const raw = readFileSync(fileURLToPath(new URL(name, testdata)), "utf8");
  const parsed = JSON.parse(raw) as { cases: T[] };
  expect(parsed.cases.length).toBeGreaterThan(0);
  return parsed.cases;
}

interface WantPart {
  key: string;
  correct: boolean;
  final_form_slip?: boolean;
  mark_slips?: string[];
  bad_format?: boolean;
}

interface WantResult {
  verdict: string;
  points: number;
  max_points?: number;
  reason?: string;
  parts?: WantPart[];
}

function check(got: GradeResult, want: WantResult) {
  expect({
    verdict: got.verdict,
    points: got.points,
    reason: got.reason ?? "",
  }).toEqual({
    verdict: want.verdict,
    points: want.points,
    reason: want.reason ?? "",
  });
  if (want.max_points !== undefined)
    expect(got.max_points).toBe(want.max_points);
  if (!want.parts) return;
  expect(got.parts).toHaveLength(want.parts.length);
  want.parts.forEach((w, i) => {
    const g = got.parts[i];
    expect({
      key: g.key,
      correct: g.correct,
      final_form_slip: g.final_form_slip ?? false,
      mark_slips: g.mark_slips ?? [],
      bad_format: g.bad_format ?? false,
    }).toEqual({
      key: w.key,
      correct: w.correct,
      final_form_slip: w.final_form_slip ?? false,
      mark_slips: w.mark_slips ?? [],
      bad_format: w.bad_format ?? false,
    });
  });
}

describe("normalize fixtures", () => {
  type C = {
    name: string;
    lang: string;
    graded: string[];
    input: string;
    want: string;
  };
  for (const c of cases<C>("normalize.json")) {
    it(c.name, () => expect(normalize(c.lang, c.input, c.graded)).toBe(c.want));
  }
});

describe("match fixtures", () => {
  type C = {
    name: string;
    lang: string;
    graded: string[];
    answer: string;
    accepted: string[];
    want: ReturnType<typeof matchText>;
  };
  for (const c of cases<C>("match.json")) {
    it(c.name, () =>
      expect(matchText(c.lang, c.answer, c.accepted, c.graded)).toEqual(c.want),
    );
  }
});

describe("item fixtures", () => {
  type C = {
    name: string;
    item: GradableItem;
    response: unknown;
    want: WantResult;
  };
  for (const c of cases<C>("items.json")) {
    it(c.name, () => check(grade(c.item, c.response), c.want));
  }
});

describe("group fixtures", () => {
  type C = {
    name: string;
    scoring: string;
    k: number;
    points: number;
    children: Pick<GradeResult, "verdict" | "points" | "max_points">[];
    want: WantResult;
  };
  for (const c of cases<C>("groups.json")) {
    it(c.name, () =>
      check(gradeGroup(c.scoring, c.k, c.points, c.children), c.want),
    );
  }
});

describe("port-only checks", () => {
  it("rejects unknown types and groups", () => {
    const base = {
      points: 1,
      grading: "auto",
      language: "he",
      graded_marks: [],
    };
    expect(() => grade({ ...base, type: "crossword" }, null)).toThrow();
    expect(() => grade({ ...base, type: "group" }, null)).toThrow(/gradeGroup/);
    expect(() =>
      grade({ ...base, type: "group", grading: "none" }, null),
    ).toThrow(/gradeGroup/);
  });

  it("resolves graded marks like the Go version", () => {
    const sheet = ["accents", "breathings"];
    expect(effectiveGradedMarks(sheet, null)).toEqual(sheet);
    expect(effectiveGradedMarks(sheet, [])).toEqual([]);
    expect(effectiveGradedMarks(sheet, ["accents"])).toEqual(["accents"]);
  });

  it("matches patterns in full and rejects invalid ones", () => {
    expect(matchesPattern("", "anything")).toBe(true);
    expect(matchesPattern("\\d+(\\+\\d+)*", "3+2")).toBe(true);
    expect(matchesPattern("\\d+(\\+\\d+)*", "3+2x")).toBe(false);
    expect(matchesPattern("(", "x")).toBe(false);
  });
});

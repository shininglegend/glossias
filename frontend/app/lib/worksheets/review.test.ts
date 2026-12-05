import { describe, expect, it } from "vitest";

import { textDoc } from "~/lib/worksheets/itemForms";
import type { ReviewAnswer, ReviewGroup } from "~/services/worksheetEditorApi";
import {
  acceptedAnswers,
  answerLines,
  canPromote,
  pendingStudents,
  reviewRows,
  studentLabels,
} from "./review";

function answer(partial: Partial<ReviewAnswer> = {}): ReviewAnswer {
  return {
    userId: "s1",
    value: { text: "x" },
    state: "pending_teacher",
    updatedAt: "2026-12-01T00:00:00Z",
    ...partial,
  };
}

function group(answers: ReviewAnswer[], type = "response"): ReviewGroup {
  return {
    itemId: 9,
    position: 0,
    type,
    points: 2,
    grading: "teacher",
    config: {},
    answers,
  };
}

describe("review queue helpers", () => {
  it("groups part rows under the student's whole answer", () => {
    const rows = reviewRows(
      group([
        answer({ partKey: "b1", value: { part: true } }),
        answer({ value: { text: "whole" } }),
        answer({ userId: "s2" }),
      ]),
    );
    expect(rows).toHaveLength(2);
    expect(rows[0].answer.value).toEqual({ text: "whole" });
    expect(rows[0].parts).toHaveLength(1);
    expect(pendingStudents([group([answer(), answer({ userId: "s2" })])])).toBe(
      2,
    );
  });

  it("labels each student once across items", () => {
    const labels = studentLabels([
      group([answer({ userId: "b" }), answer({ userId: "a" })]),
      group([answer({ userId: "a" }), answer({ userId: "c" })]),
    ]);
    expect([...labels.values()]).toEqual([
      "Student 1",
      "Student 2",
      "Student 3",
    ]);
    expect(labels.get("a")).toBe("Student 2");
  });

  it("formats answers and keys by item type", () => {
    expect(answerLines("response", {}, { text: " שָׁלוֹם " })).toEqual(["שָׁלוֹם"]);
    expect(answerLines("response", {}, { items: ["a", "", "b"] })).toEqual([
      "a",
      "b",
    ]);
    expect(
      answerLines(
        "choice",
        { options: [{ id: "o1", content: textDoc("Yes") }] },
        { selected: ["o1", "o9"] },
      ),
    ).toEqual(["Yes", "o9"]);
    expect(acceptedAnswers("response", { accepted: ["a", "b"] })).toEqual([
      "a",
      "b",
    ]);
    expect(
      acceptedAnswers("cloze", { blanks: { b1: { accepted: ["x", "y"] } } }),
    ).toEqual(["x / y"]);
  });

  it("offers promote only for answers the backend can add to the key", () => {
    expect(canPromote("response", { text: "a" })).toBe(true);
    expect(canPromote("response", { text: "", items: ["a"] })).toBe(false);
    expect(canPromote("cloze", { blanks: { b1: "x" } })).toBe(true);
    expect(canPromote("choice", { selected: ["o1"] })).toBe(false);
  });
});

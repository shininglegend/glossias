import { describe, expect, it } from "vitest";
import type { AnswerValue, StudentItem } from "~/types/worksheetStudent";
import { checkHint, pointsLabel, sheetProgress } from "./progress";

const item = (id: number, type: string, points = 1): StudentItem =>
  ({ id, type, points, position: id, config: {} }) as StudentItem;

describe("sheetProgress", () => {
  const items = [
    item(1, "instruction", 0),
    item(6, "section", 0),
    item(2, "response"),
    item(3, "choice", 2),
    item(4, "group", 0),
    item(5, "cloze", 1.5),
  ];
  const answers: Record<number, AnswerValue> = {
    2: { text: "שלום" },
    5: { blanks: { a: " " } },
  };
  const valueFor = (id: number) => answers[id] ?? {};

  it("counts answered activities and finds the next one", () => {
    const progress = sheetProgress(items, valueFor, undefined);
    expect(progress.total).toBe(3);
    expect(progress.done).toBe(1);
    expect([...progress.doneIds]).toEqual([2]);
    expect(progress.nextId).toBe(3);
    expect(progress.maxPoints).toBe(4.5);
    expect(progress.points).toBe(0);
  });

  it("prefers the server's score", () => {
    const progress = sheetProgress(items, valueFor, {
      points: 3.5,
      maxPoints: 8.5,
    } as never);
    expect(pointsLabel(progress.points, progress.maxPoints)).toBe(
      "3.5 / 8.5 pts",
    );
  });

  it("has no next activity once everything is answered", () => {
    const all = (id: number): AnswerValue =>
      id === 3
        ? { selected: ["a"] }
        : id === 5
          ? { blanks: { a: "x" } }
          : (answers[id] ?? {});
    expect(sheetProgress(items, all, undefined).nextId).toBeUndefined();
  });
});

describe("checkHint", () => {
  it("names the task", () => {
    expect(checkHint("choice")).toBe("Choose an answer to check");
    expect(checkHint("grid")).toBe("Fill in the chart to check");
    expect(checkHint("cloze")).toBe("Type an answer to check");
  });
});

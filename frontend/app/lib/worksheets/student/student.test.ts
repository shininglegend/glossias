import { describe, expect, it } from "vitest";
import { hasAnswer, isItemLocked, mergeGrade, stableShuffle } from "./answers";
import { gridFromCharts, savedChartCells } from "./config";
import { fieldDirection } from "./direction";
import { feedbackLines, keyLines, verdictLabel } from "./feedback";
import { hideVowels, passageLines, unitsFor } from "./passage";
import type { StudentItem, StudentSheet } from "~/types/worksheetStudent";

const settings = {
  feedback: "per_item" as const,
  checksPerItem: 1,
  gradedMarks: [] as string[],
};
const open = { open: true, late: false, closed: false };

function item(partial: Partial<StudentItem> = {}): StudentItem {
  return {
    id: 1,
    worksheetId: 1,
    position: 0,
    type: "response",
    schemaVersion: 1,
    config: {},
    points: 1,
    grading: "auto",
    gradedMarks: null,
    ...partial,
  };
}

describe("field direction", () => {
  it("uses Hebrew right-to-left and the vowel hint", () => {
    const field = fieldDirection("he", "target");
    expect(field).toMatchObject({
      dir: "rtl",
      lang: "he",
      spellCheck: false,
      vowelHint: true,
    });
  });

  it("keeps English left to right with spellcheck", () => {
    expect(fieldDirection("he", "en")).toMatchObject({
      dir: "ltr",
      lang: "en",
      spellCheck: true,
      vowelHint: false,
    });
  });

  it("keeps Greek left to right", () => {
    expect(fieldDirection("grc", "target").dir).toBe("ltr");
  });
});

describe("passage units", () => {
  const lines = passageLines([
    { label: "א", text: "יוֹשְׁבֶיהָ בָּאָרֶץ", tokens: ["יוֹשְׁבֶיהָ", "בָּאָרֶץ"] },
    { label: "ב", text: "שָׁלוֹם", tokens: ["שָׁלוֹם"] },
  ]);

  it("numbers words across the passage and lines on their own", () => {
    expect(unitsFor(lines, "word").map((unit) => unit.index)).toEqual([
      0, 1, 2,
    ]);
    expect(unitsFor(lines, "line").map((unit) => unit.text)).toEqual([
      "יוֹשְׁבֶיהָ בָּאָרֶץ",
      "שָׁלוֹם",
    ]);
  });

  it("hides vowels and cantillation without dropping letters", () => {
    // Shin dot stays; only vowels and cantillation come off.
    expect(hideVowels("יוֹשְׁבֶיהָ")).toBe("יו\u05E9\u05C1ביה");
  });
});

describe("answer lock", () => {
  it("leaves a wrong answer open while a check remains", () => {
    expect(
      isItemLocked(
        item(),
        response("incorrect", 0),
        { ...settings, checksPerItem: 2 },
        undefined,
        open,
      ),
    ).toBe(false);
  });

  it("locks a correct answer, a spent check, and a submitted worksheet", () => {
    expect(
      isItemLocked(item(), response("correct", 1), settings, undefined, open),
    ).toBe(true);
    expect(
      isItemLocked(item(), response("incorrect", 1), settings, undefined, open),
    ).toBe(true);
    expect(
      isItemLocked(
        item({ type: "task" }),
        response("saved", 0),
        settings,
        { ...score(), status: "submitted" },
        open,
      ),
    ).toBe(true);
  });

  it("keeps a completion box editable until submit", () => {
    expect(
      isItemLocked(
        item({ type: "print" }),
        response("saved", 0),
        settings,
        undefined,
        open,
      ),
    ).toBe(false);
  });
});

describe("feedback", () => {
  it("names mark slips and a final-letter slip once", () => {
    expect(
      feedbackLines([
        { final_form_slip: true, mark_slips: ["accents", "accents"] },
        { bad_format: true },
      ]),
    ).toEqual([
      "Check the final letter.",
      "Check your accents.",
      "That doesn't match the expected pattern.",
    ]);
  });

  it("shows the fully marked cloze and choice answers", () => {
    expect(
      keyLines(
        "cloze",
        { blanks: { verb: { accepted: ["מָצָאנוּ"] } } },
        {
          prompt: {
            type: "doc",
            content: [
              {
                type: "paragraph",
                content: [{ type: "blank", id: "verb" }],
              },
            ],
          },
        },
      ),
    ).toEqual(["מָצָאנוּ"]);
    expect(verdictLabel("pending_teacher")).toBe("Waiting for a grade");
    expect(verdictLabel("incorrect", "completion")).toBe("Not finished");
  });
});

describe("mergeGrade", () => {
  it("releases the key and records the checks that remain", () => {
    const sheet = baseSheet();
    const next = mergeGrade(sheet, {
      items: [
        {
          itemId: 7,
          state: "incorrect",
          points: 0,
          maxPoints: 1,
          parts: [],
          checksLeft: 0,
          answerKey: { accepted: ["שָׁלוֹם"] },
        },
      ],
      skipped: [],
      score: score(),
    });
    expect(next.items[0].answerKey).toEqual({ accepted: ["שָׁלוֹם"] });
    expect(next.responses[0]).toMatchObject({
      state: "incorrect",
      checksUsed: 1,
    });
    expect(next.score?.status).toBe("graded");
  });
});

describe("stable shuffle", () => {
  it("does not depend on input order", () => {
    const left = stableShuffle(["b", "a", "c"], "item-1", (item) => item);
    const right = stableShuffle(["c", "b", "a"], "item-1", (item) => item);
    expect(left).toEqual(right);
  });
});

describe("hasAnswer", () => {
  it("treats an empty response as unanswered and a selection as answered", () => {
    expect(hasAnswer("response", { text: "  " })).toBe(false);
    expect(hasAnswer("select", { selections: [{ label: "", unit: 1 }] })).toBe(
      true,
    );
  });
});

function response(state: string, checksUsed: number) {
  return {
    userId: "u",
    itemId: 1,
    partKey: "",
    worksheetId: 1,
    value: { text: "x" },
    state,
    checksUsed,
    updatedAt: "2026-01-01T00:00:00Z",
  };
}

function score() {
  return {
    userId: "u",
    worksheetId: 1,
    status: "graded",
    points: 0,
    maxPoints: 1,
    pendingCount: 0,
    updatedAt: "2026-01-01T00:00:00Z",
  };
}

function baseSheet(): StudentSheet {
  return {
    worksheet: {
      id: 1,
      courseId: 1,
      code: "7.1",
      week: 7,
      part: 1,
      languageCode: "he",
      status: "published",
      settings: {},
      version: 1,
    },
    items: [item({ id: 7 })],
    passages: [],
    responses: [{ ...response("saved", 0), itemId: 7 }],
    settings,
    window: open,
  };
}

const ani = {
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [{ type: "text", text: "אני", lang: "target" }],
    },
  ],
};

describe("chart grids", () => {
  const charts = [
    {
      id: 4,
      courseId: 1,
      key: "07-paal-qatal",
      definition: {
        shape: "qatal",
        columns: [
          { id: "ani", label: ani },
          { id: "atah", label: ani },
        ],
        rows: [
          { id: "r1", lexeme: "מָצָא", state: "fill", given_col: "ani" },
          { id: "r2", lexeme: "אָמַר", state: "fill", given_col: "ani" },
        ],
        cells: { "r1/ani": { state: "given", text: "מָצָאתִי" } },
        hints: [
          {
            id: "h",
            body: {
              type: "doc",
              content: [
                {
                  type: "paragraph",
                  content: [{ type: "text", text: "qatal note" }],
                },
              ],
            },
          },
        ],
      },
      cells: [{ rowKey: "r1", colKey: "atah", value: "מָצָאתָ" }],
    },
  ];

  it("expands the cited rows and keeps the prompt", () => {
    const grid = gridFromCharts(
      {
        prompt: {
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [{ type: "text", text: "Fill the chart" }],
            },
          ],
        },
        chart_ref: { chart_key: "07-paal-qatal", rows: ["r1"] },
      },
      charts,
    );
    expect(grid.rows.map((row) => row.id)).toEqual(["r1"]);
    expect(grid.columns.map((column) => column.id)).toEqual(["ani", "atah"]);
    expect(grid.cells["r1/ani"]?.state).toBe("given");
    expect(grid.cells["r1/atah"]?.state).toBe("blank");
    expect(grid.cells["r2/ani"]).toBeUndefined();
    expect(grid.notes).toHaveLength(1);
    expect(grid.prompt).not.toBeNull();
    expect(
      savedChartCells(
        { chart_ref: { chart_key: "07-paal-qatal", rows: ["r1"] } },
        charts,
      ),
    ).toEqual({ "r1/atah": "מָצָאתָ" });
  });
});

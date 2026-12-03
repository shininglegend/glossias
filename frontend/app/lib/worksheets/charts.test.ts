import { describe, expect, it } from "vitest";

import { validateItem } from "./validate";
import {
  cellState,
  chartFromTable,
  cycleCell,
  emptyKey,
  generateChart,
  shapes,
} from "./charts";

describe("hebrew chart presets", () => {
  it("uses the qatal, yiqtol, and qotel column sets", () => {
    const [qatal, yiqtol, qotel] = shapes();
    expect(qatal.columns.map((col) => col.id)).toEqual([
      "ani",
      "atah",
      "at",
      "hu",
      "hi",
      "anachnu",
      "atem",
      "aten",
      "hem-henah",
    ]);
    expect(yiqtol.columns.map((col) => col.id).slice(-2)).toEqual([
      "aten-henah",
      "hem",
    ]);
    expect(qotel.columns.map((col) => col.id)).toEqual([
      "ms",
      "fs",
      "mp",
      "fp",
    ]);
  });

  it("walks the given cell down the diagonal", () => {
    const chart = generateChart("qatal", [
      { lexeme: "מָצָא" },
      { lexeme: "שָׁמַע" },
      { lexeme: "קָרַב", asterisk: true },
    ]);
    expect(chart.rows.map((row) => row.given_col)).toEqual([
      "ani",
      "atah",
      "at",
    ]);
    expect(chart.rows[2].asterisk).toBe(true);
    expect(cellState(chart, chart.rows[0], "ani")).toBe("given");
    expect(cellState(chart, chart.rows[0], "atah")).toBe("blank");
  });

  it("puts a pasted form on the key and keeps the given column out of it", () => {
    const { definition, answerKey } = chartFromTable(
      "qatal",
      "lexeme\tאתה\tאת\nמָצָא*\tמָצָאתָ\tמָצָאת\n",
    );
    expect(definition.rows[0]).toMatchObject({
      lexeme: "מָצָא",
      asterisk: true,
      given_col: "ani",
    });
    expect(answerKey.cells["r1/atah"].accepted).toEqual(["מָצָאתָ"]);
    expect(answerKey.cells["r1/ani"]).toBeUndefined();
  });

  it("cycles a cell and moves its form into the key", () => {
    const definition = generateChart("qotel", [{ lexeme: "יוֹשֵׁב" }]);
    definition.cells = { "r1/ms": { text: "יוֹשֵׁב" } };
    const next = cycleCell(definition, emptyKey(), "r1", "ms");
    expect(cellState(next.definition, next.definition.rows[0], "ms")).toBe(
      "blank",
    );
    expect(next.answerKey.cells["r1/ms"].accepted).toEqual(["יוֹשֵׁב"]);
  });
});

describe("chart-backed grids", () => {
  it("rejects an item key when the chart holds the answers", () => {
    expect(
      validateItem({
        type: "grid",
        points: 2,
        config: { chart_ref: { chart_key: "07-paal-qatal", rows: ["r1"] } },
        answerKey: { cells: { "r1/atah": { accepted: ["x"] } } },
      }),
    ).toBe("a chart-backed grid keeps its key on the chart");
  });
});

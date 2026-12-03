import { describe, expect, it } from "vitest";
import { mixedScriptRanges, segmentByLang } from "./runs";

describe("segmentByLang", () => {
  it("splits a Hebrew run from the English around it", () => {
    expect(segmentByLang("Find מָצָא here")).toEqual([
      { text: "Find ", lang: "en" },
      { text: "מָצָא ", lang: "target" },
      { text: "here", lang: "en" },
    ]);
  });

  it("treats Greek letters as the target language", () => {
    expect(segmentByLang("λόγος")).toEqual([{ text: "λόγος", lang: "target" }]);
  });
});

describe("mixedScriptRanges", () => {
  it("underlines a word that mixes alphabets", () => {
    const text = "say שalom now";
    const ranges = mixedScriptRanges(text);
    expect(ranges).toHaveLength(1);
    expect(text.slice(ranges[0].start, ranges[0].end)).toBe("שalom");
  });

  it("underlines a Greek omicron beside a Latin o", () => {
    const text = "οo";
    expect(mixedScriptRanges(text)).toEqual([{ start: 0, end: 2 }]);
  });

  it("underlines a Latin v standing in for nu", () => {
    expect(mixedScriptRanges("νv")).toEqual([{ start: 0, end: 2 }]);
  });

  it("leaves a single-script word alone", () => {
    expect(mixedScriptRanges("מָצָא λόγος hello")).toEqual([]);
  });
});

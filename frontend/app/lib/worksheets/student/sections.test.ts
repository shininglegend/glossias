import { describe, expect, it } from "vitest";
import type { StudentItem } from "~/types/worksheetStudent";
import { sectionInfo, splitSections } from "./sections";

const item = (id: number, type: string, config: unknown = {}): StudentItem =>
  ({ id, type, config, points: 0, position: id }) as StudentItem;

describe("splitSections", () => {
  it("keeps a sheet without sections as one part", () => {
    const parts = splitSections([item(1, "instruction"), item(2, "cloze")]);
    expect(parts).toHaveLength(1);
    expect(parts[0].section).toBeUndefined();
    expect(parts[0].items.map((row) => row.id)).toEqual([1, 2]);
  });

  it("gives each section the items up to the next one", () => {
    const parts = splitSections([
      item(1, "instruction"),
      item(2, "section", { title: "Learn" }),
      item(3, "task"),
      item(4, "section", { title: "Practice" }),
      item(5, "cloze"),
      item(6, "group"),
    ]);
    expect(parts.map((part) => part.section?.id)).toEqual([undefined, 2, 4]);
    expect(parts.map((part) => part.items.map((row) => row.id))).toEqual([
      [1],
      [3],
      [5, 6],
    ]);
  });

  it("keeps an empty section", () => {
    const parts = splitSections([item(1, "section"), item(2, "section")]);
    expect(parts.map((part) => part.items.length)).toEqual([0, 0]);
  });
});

describe("sectionInfo", () => {
  it("reads the title and a known kind", () => {
    expect(sectionInfo({ title: "Practice", kind: "practice" })).toEqual({
      title: "Practice",
      kind: "practice",
      intro: undefined,
    });
    expect(sectionInfo({ title: "X", kind: "lecture" }).kind).toBeUndefined();
    expect(sectionInfo(null).title).toBe("");
  });
});

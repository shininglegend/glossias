import { describe, expect, it } from "vitest";
import type { StudentItem } from "~/types/worksheetStudent";
import { fitsHalfWidth } from "./layout";

const doc = (text: string) => ({
  type: "doc",
  content: [
    { type: "paragraph", content: [{ type: "text", text, lang: "target" }] },
  ],
});

const item = (type: string, config: unknown): StudentItem =>
  ({ id: 1, type, config, points: 1 }) as StudentItem;

describe("fitsHalfWidth", () => {
  it("puts one-line answers at half width", () => {
    expect(fitsHalfWidth(item("cloze", { prompt: doc("הֲמָצָא הָאִישׁ") }))).toBe(
      true,
    );
    expect(
      fitsHalfWidth(
        item("response", { prompt: doc("Find the smikhut:"), size: "word" }),
      ),
    ).toBe(true);
    expect(
      fitsHalfWidth(
        item("task", { checks: [{ id: "c1", label: doc("Watch 01a") }] }),
      ),
    ).toBe(true);
  });

  it("gives long, written and media items the full width", () => {
    expect(
      fitsHalfWidth(
        item("response", { prompt: doc("Why?"), size: "paragraph" }),
      ),
    ).toBe(false);
    expect(fitsHalfWidth(item("cloze", { prompt: doc("א".repeat(120)) }))).toBe(
      false,
    );
    expect(
      fitsHalfWidth(
        item("task", {
          checks: [{ id: "c1", label: doc("Watch"), media_id: 4 }],
        }),
      ),
    ).toBe(false);
    expect(fitsHalfWidth(item("instruction", { prompt: doc("Note") }))).toBe(
      false,
    );
    expect(fitsHalfWidth(item("grid", {}))).toBe(false);
  });
});

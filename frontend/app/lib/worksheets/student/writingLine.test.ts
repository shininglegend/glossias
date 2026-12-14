import { describe, expect, it } from "vitest";
import { withoutWritingLine } from "./richText";

const doc = (...texts: string[]) => ({
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: texts.map((text) => ({ type: "text", text, lang: "en" })),
    },
  ],
});

describe("withoutWritingLine", () => {
  it("drops the underscores a prompt ends on and keeps its colon", () => {
    expect(
      withoutWritingLine(doc("Find the two-word smikhut (§5.3.1): ______")),
    ).toEqual(doc("Find the two-word smikhut (§5.3.1):"));
  });

  it("drops a text run that is only the line", () => {
    expect(withoutWritingLine(doc("Translate", " ________."))).toEqual(
      doc("Translate"),
    );
  });

  it("leaves underscores inside the prompt and short ones alone", () => {
    const kept = doc("Fill ___ in the middle", " and __");
    expect(withoutWritingLine(kept)).toEqual(kept);
  });
});

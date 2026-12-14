import { describe, expect, it } from "vitest";
import type { RichDoc } from "../student/richText";
import { docToEditor, editorToDoc } from "./convert";

const fixture: RichDoc = {
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [
        { type: "text", text: "Find the form ", lang: "en", italic: true },
        { type: "grammar_ref", section: "5.3.1" },
        { type: "verse_ref", ref: "4:2a" },
        { type: "footnote", id: "1", text: "captain" },
        {
          type: "media",
          kind: "audio",
          alt: "07a Verb Answers",
          start_seconds: 0,
          end_seconds: 12,
        },
        {
          type: "media",
          kind: "image",
          media_id: 4,
          alt: "picture",
          overlays: [{ id: "c1", kind: "circle", x: 0.2, y: 0.3, r: 0.08 }],
        },
        { type: "person_cue", cue: "2ms" },
        { type: "legend", name: "David" },
        { type: "speaker", name: "אֵלִיָּה" },
        { type: "link", target: "media", name: "Puppet Story 01a" },
        { type: "placeholder" },
        { type: "blank", id: "verb", width: "short" },
        { type: "text", text: "מָצָא", lang: "target", bold: true },
        { type: "text", text: " see ", lang: "en", underline: true },
        {
          type: "text",
          text: "notes",
          lang: "en",
          href: "https://example.com/notes",
        },
      ],
    },
  ],
};

describe("rich text conversion", () => {
  it("round-trips the workbook document through TipTap JSON", () => {
    expect(editorToDoc(docToEditor(fixture))).toEqual(fixture);
  });

  it("keeps an empty paragraph so the document stays valid", () => {
    expect(editorToDoc({ type: "doc" })).toEqual({
      type: "doc",
      content: [{ type: "paragraph", content: [] }],
    });
  });
});

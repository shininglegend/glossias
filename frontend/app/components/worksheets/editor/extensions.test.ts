import { Editor } from "@tiptap/core";
import { describe, expect, it } from "vitest";
import type { RichDoc } from "~/lib/worksheets/student/richText";
import { docToEditor, editorToDoc } from "~/lib/worksheets/richtext/convert";
import { buildExtensions } from "./extensions";

const fixture: RichDoc = {
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [
        { type: "text", text: "Find ", lang: "en" },
        { type: "text", text: "מָצָא", lang: "target" },
        { type: "speaker", name: "אֵלִיָּה" },
        { type: "person_cue", cue: "2ms" },
        { type: "footnote", id: "1", text: "captain" },
      ],
    },
  ],
};

describe("rich text extensions", () => {
  it("stores language runs and atoms as the worksheet document", () => {
    const editor = new Editor({ extensions: buildExtensions("he") });
    editor.commands.setContent(
      {
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [
              { type: "text", text: "Find מָצָא" },
              { type: "speaker", attrs: { name: "אֵלִיָּה" } },
              { type: "person_cue", attrs: { cue: "2ms" } },
              { type: "footnote", attrs: { id: "1", text: "captain" } },
            ],
          },
        ],
      },
      true,
    );
    expect(editorToDoc(editor.getJSON())).toEqual(fixture);
    const html = editor.getHTML();
    expect(html).toContain('dir="rtl"');
    expect(html).toContain('lang="he"');
    expect(html).toContain('dir="ltr"');
    expect(html).toContain("unicode-bidi: isolate");
    editor.destroy();
  });

  it("keeps picture marks on the media node", () => {
    const doc: RichDoc = {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [
            {
              type: "media",
              kind: "image",
              media_id: 4,
              alt: "picture",
              overlays: [{ id: "c1", kind: "circle", x: 0.2, y: 0.3, r: 0.08 }],
            },
          ],
        },
      ],
    };
    const editor = new Editor({ extensions: buildExtensions("he") });
    editor.commands.setContent(docToEditor(doc), true);
    expect(editorToDoc(editor.getJSON())).toEqual(doc);
    editor.destroy();
  });
});

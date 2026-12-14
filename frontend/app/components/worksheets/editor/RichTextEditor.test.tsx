import type { Editor } from "@tiptap/core";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { RichDoc } from "~/lib/worksheets/student/richText";
import { RichTextEditor } from "./RichTextEditor";

const prompt: RichDoc = {
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [
        { type: "text", text: "Find the word", lang: "en" },
        { type: "footnote", id: "1", text: "captain" },
      ],
    },
  ],
};

/** The same document as Postgres JSONB returns it: keys sorted its way. */
const fromServer = JSON.parse(
  '{"content":[{"content":[{"lang":"en","text":"Find the word","type":"text"},{"id":"1","text":"captain","type":"footnote"}],"type":"paragraph"}],"type":"doc"}',
) as RichDoc;

function mountedEditor(): Editor {
  const dom = screen.getByLabelText("Rich text") as HTMLElement & {
    editor?: Editor;
  };
  if (!dom.editor) throw new Error("editor not mounted");
  return dom.editor;
}

describe("RichTextEditor", () => {
  it("keeps the cursor when the saved copy comes back with its keys reordered", () => {
    const { rerender } = render(
      <RichTextEditor value={prompt} onChange={() => {}} languageCode="he" />,
    );
    const editor = mountedEditor();
    act(() => {
      editor.commands.setTextSelection(5);
    });
    rerender(
      <RichTextEditor
        value={fromServer}
        onChange={() => {}}
        languageCode="he"
      />,
    );
    expect(editor.state.selection.from).toBe(5);
  });

  it("undoes and redoes typing", () => {
    const onChange = vi.fn();
    render(
      <RichTextEditor value={prompt} onChange={onChange} languageCode="he" />,
    );
    const editor = mountedEditor();
    act(() => {
      editor.chain().setTextSelection(14).insertContent(" here").run();
    });
    expect(editor.getText()).toContain("Find the word here");
    act(() => {
      editor.commands.undo();
    });
    expect(editor.getText()).not.toContain("here");
    expect(onChange.mock.lastCall?.[0]).toEqual(prompt);
    act(() => {
      editor.commands.redo();
    });
    expect(editor.getText()).toContain("Find the word here");
  });

  it("edits a footnote in place once it is selected", () => {
    const onChange = vi.fn();
    render(
      <RichTextEditor value={prompt} onChange={onChange} languageCode="he" />,
    );
    const editor = mountedEditor();
    act(() => {
      editor.commands.setNodeSelection(14);
    });
    expect(screen.getByLabelText("Id")).toHaveValue("1");
    const gloss = screen.getByLabelText("Gloss");
    expect(gloss).toHaveValue("captain");
    fireEvent.change(gloss, { target: { value: "commander" } });
    fireEvent.click(screen.getByRole("button", { name: "Update" }));
    const doc = onChange.mock.lastCall?.[0] as RichDoc;
    expect(doc.content[0].content).toEqual([
      { type: "text", text: "Find the word", lang: "en" },
      { type: "footnote", id: "1", text: "commander" },
    ]);
  });

  it("bolds, italicizes and underlines a word in existing text", () => {
    const onChange = vi.fn();
    render(
      <RichTextEditor value={prompt} onChange={onChange} languageCode="he" />,
    );
    const editor = mountedEditor();
    // "the" in "Find the word".
    act(() => {
      editor.commands.setTextSelection({ from: 6, to: 9 });
    });
    for (const name of ["Bold", "Italic", "Underline"]) {
      fireEvent.click(screen.getByRole("button", { name }));
    }
    const doc = onChange.mock.lastCall?.[0] as RichDoc;
    expect(doc.content[0].content.slice(0, 3)).toEqual([
      { type: "text", text: "Find ", lang: "en" },
      {
        type: "text",
        text: "the",
        lang: "en",
        bold: true,
        italic: true,
        underline: true,
      },
      { type: "text", text: " word", lang: "en" },
    ]);
  });

  it("links selected text, then changes and removes the link", () => {
    const onChange = vi.fn();
    render(
      <RichTextEditor value={prompt} onChange={onChange} languageCode="he" />,
    );
    const editor = mountedEditor();
    act(() => {
      editor.commands.setTextSelection({ from: 10, to: 14 });
    });
    fireEvent.click(screen.getByRole("button", { name: "Link" }));
    const address = () => screen.getByLabelText("Link address");
    fireEvent.change(address(), {
      target: { value: "javascript:alert(1)" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));
    expect(screen.getByRole("alert")).toBeInTheDocument();

    fireEvent.change(address(), { target: { value: "https://example.com" } });
    fireEvent.click(screen.getByRole("button", { name: "Add link" }));
    let doc = onChange.mock.lastCall?.[0] as RichDoc;
    expect(doc.content[0].content[1]).toEqual({
      type: "text",
      text: "word",
      lang: "en",
      href: "https://example.com",
    });

    // The cursor inside the link loads its address for editing.
    act(() => {
      editor.commands.setTextSelection(12);
    });
    expect(address()).toHaveValue("https://example.com");
    fireEvent.change(address(), { target: { value: "https://example.org" } });
    fireEvent.click(screen.getByRole("button", { name: "Update link" }));
    doc = onChange.mock.lastCall?.[0] as RichDoc;
    expect(doc.content[0].content[1]).toMatchObject({
      text: "word",
      href: "https://example.org",
    });

    act(() => {
      editor.commands.setTextSelection(12);
    });
    fireEvent.click(screen.getByRole("button", { name: "Remove link" }));
    doc = onChange.mock.lastCall?.[0] as RichDoc;
    expect(doc.content[0].content[0]).toEqual({
      type: "text",
      text: "Find the word",
      lang: "en",
    });
  });
});

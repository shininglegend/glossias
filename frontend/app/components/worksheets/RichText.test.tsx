import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { RichText, blockDirection } from "./RichText";
import { PassageView } from "./PassageView";
import { LanguageField } from "./LanguageField";

describe("RichText", () => {
  it("underlines and opens web links but never script links", () => {
    render(
      <RichText
        languageCode="he"
        value={{
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                { type: "text", text: "Read", lang: "en", underline: true },
                {
                  type: "text",
                  text: "this",
                  lang: "en",
                  href: "https://example.com",
                },
                {
                  type: "text",
                  text: "not this",
                  lang: "en",
                  href: "javascript:alert(1)",
                },
              ],
            },
          ],
        }}
      />,
    );

    expect(screen.getByText("Read")).toHaveClass("underline");
    const link = screen.getByRole("link", { name: "this" });
    expect(link).toHaveAttribute("href", "https://example.com");
    expect(link).toHaveAttribute("rel", "noopener noreferrer");
    expect(screen.getByText("not this").closest("a")).toBeNull();
  });

  it("isolates target and English runs", () => {
    render(
      <RichText
        languageCode="he"
        value={{
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [
                { type: "text", text: "Find ", lang: "en" },
                { type: "text", text: "מָצָא", lang: "target", bold: true },
                { type: "speaker", name: "אֵלִיָּה" },
                { type: "grammar_ref", section: "5.3.1" },
                { type: "footnote", id: "1", text: "captain" },
                { type: "placeholder" },
              ],
            },
          ],
        }}
      />,
    );

    const english = screen.getByText("Find");
    const hebrew = screen.getByText("מָצָא");
    expect(english.tagName).toBe("BDI");
    expect(english).toHaveAttribute("dir", "ltr");
    expect(english).toHaveAttribute("lang", "en");
    expect(hebrew).toHaveAttribute("dir", "rtl");
    expect(hebrew).toHaveAttribute("lang", "he");
    expect(screen.getByText("אֵלִיָּה")).toHaveClass("text-slate-500");
    expect(screen.getByText("§5.3.1")).toBeInTheDocument();
    expect(screen.getByTitle("captain")).toHaveTextContent("1");
    expect(screen.getByText("captain")).toBeInTheDocument();
    expect(screen.getByText("\u25CC")).toBeInTheDocument();
  });
});

describe("LanguageField", () => {
  it("points a Hebrew answer right to left and says vowels are not needed", () => {
    render(
      <LanguageField
        languageCode="he"
        answerLanguage="target"
        value=""
        onChange={() => undefined}
        hint
      />,
    );
    const field = screen.getByRole("textbox");
    expect(field).toHaveAttribute("dir", "rtl");
    expect(field).toHaveAttribute("lang", "he");
    expect(field).toHaveAttribute("spellcheck", "false");
    expect(field).not.toHaveAttribute("placeholder");
    expect(field).toHaveAccessibleDescription("Type without vowels");
  });
});

describe("PassageView", () => {
  it("selects a word and can hide vowels", () => {
    const onToggle = vi.fn();
    render(
      <PassageView
        passage={{
          id: 3,
          courseId: 1,
          name: "Jonah",
          languageCode: "he",
          lines: [{ label: "א", text: "יוֹשְׁבֶיהָ", tokens: ["יוֹשְׁבֶיהָ"] }],
        }}
        onToggle={onToggle}
      />,
    );

    const word = screen.getByRole("button", { name: "יוֹשְׁבֶיהָ" });
    expect(word.closest("[dir]")).toHaveAttribute("dir", "rtl");
    fireEvent.click(word);
    expect(onToggle).toHaveBeenCalledWith(0);

    fireEvent.click(screen.getByRole("button", { name: "Vowels" }));
    expect(
      screen.getByRole("button", { name: "יו\u05E9\u05C1ביה" }),
    ).toBeInTheDocument();
  });
});

describe("blockDirection", () => {
  it("follows the line's first run", () => {
    expect(
      blockDirection(
        [
          { type: "text", text: " ", lang: "en" },
          { type: "text", text: "הֲמָצָא", lang: "target" },
          { type: "blank", id: "b1" },
        ],
        "rtl",
      ),
    ).toBe("rtl");
    expect(blockDirection([{ type: "speaker", name: "אֵלִיָּה" }], "rtl")).toBe(
      "rtl",
    );
    expect(
      blockDirection([{ type: "text", text: "Find", lang: "en" }], "rtl"),
    ).toBe("ltr");
  });
});

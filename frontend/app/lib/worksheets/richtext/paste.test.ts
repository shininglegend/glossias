import { describe, expect, it } from "vitest";
import { cleanPastedHtml, cleanPastedText, isRedColor } from "./paste";

describe("cleanPastedText", () => {
  it("folds Hebrew presentation forms and strips direction marks", () => {
    const shin = "\uFB2A";
    const cleaned = cleanPastedText(`\u200F${shin}\u202A`);
    expect(cleaned).toBe("\u05E9\u05C1");
    expect(cleaned.normalize("NFC")).toBe(cleaned);
  });

  it("normalizes composed Hebrew to NFC", () => {
    const decomposed = "\u05D1\u05B0";
    expect(cleanPastedText(decomposed)).toBe(decomposed.normalize("NFC"));
  });
});

describe("cleanPastedHtml", () => {
  it("keeps bold and italic and drops other formatting", () => {
    const cleaned = cleanPastedHtml(
      '<p><span style="font-family:David"><strong>Find</strong> <em>the</em> form</span></p>',
    );
    expect(cleaned.html).toContain("<strong>Find</strong>");
    expect(cleaned.html).toContain("<em>the</em>");
    expect(cleaned.html).not.toContain("font-family");
    expect(cleaned.answers).toEqual([]);
  });

  it("keeps underlines and web links but not script links", () => {
    const cleaned = cleanPastedHtml(
      '<p><u>Read</u> <a href="https://example.com/a?b=1&amp;c=2">this</a> <a href="javascript:alert(1)">not this</a></p>',
    );
    expect(cleaned.html).toContain("<u>Read</u>");
    expect(cleaned.html).toContain(
      '<a href="https://example.com/a?b=1&amp;c=2">this</a>',
    );
    expect(cleaned.html).not.toContain("javascript");
    expect(cleaned.html).toContain("not this");
  });

  it("lifts Word red text out as the answer", () => {
    const cleaned = cleanPastedHtml(
      '<p>Who fled? <span style="color:red">מֹשֶׁה</span></p>',
    );
    expect(cleaned.html).not.toContain("מֹשֶׁה");
    expect(cleaned.answers).toEqual(["מֹשֶׁה"]);
  });

  it("treats a hex red as an answer", () => {
    const cleaned = cleanPastedHtml(
      '<p>See <span style="color:#FF0000">the key</span></p>',
    );
    expect(cleaned.answers).toEqual(["the key"]);
    expect(cleaned.html).not.toContain("the key");
  });
});

describe("isRedColor", () => {
  it("recognizes the reds Word writes", () => {
    expect(isRedColor("red")).toBe(true);
    expect(isRedColor("#ff0000")).toBe(true);
    expect(isRedColor("rgb(255, 0, 0)")).toBe(true);
    expect(isRedColor("#000000")).toBe(false);
    expect(isRedColor("windowtext")).toBe(false);
  });
});

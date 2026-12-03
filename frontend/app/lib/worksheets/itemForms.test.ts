import { describe, expect, it } from "vitest";

import {
  docText,
  gradedForms,
  hasTargetLetters,
  sameGradedForm,
  textDoc,
} from "./itemForms";

describe("item form answer tools", () => {
  it("shows the form the grader compares and flags duplicates", () => {
    const forms = gradedForms("he", ["מָצָאתָ", "מצאת"], null);
    expect(forms[0]?.gradedAs).toBe("מצאת");
    expect(sameGradedForm(forms)).toBe(true);
    expect(hasTargetLetters("he", "cat")).toBe(false);
    expect(hasTargetLetters("en", "cat")).toBe(true);
  });

  it("round-trips a prompt through a rich-text document", () => {
    expect(docText(textDoc("Watch the story", "en"))).toBe("Watch the story");
  });
});

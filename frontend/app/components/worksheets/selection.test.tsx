import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import type { StudentPassage } from "~/types/worksheetStudent";
import { PassageView } from "./PassageView";
import { chainMarks } from "./items/StructuredItems";

const passage: StudentPassage = {
  id: 5,
  courseId: 1,
  name: "Ruth 1",
  languageCode: "en",
  numbering: "digit",
  showVowels: true,
  showCantillation: false,
  lines: [{ label: "1", text: "a b c", tokens: ["a", "b", "c"] }],
} as StudentPassage;

describe("select passage", () => {
  it("keeps units chosen under another label clickable and announced at the limit", () => {
    render(
      <PassageView
        passage={passage}
        selections={[
          { label: "subj", unit: 0 },
          { label: "subj", unit: 2 },
        ]}
        labelNames={{ subj: "Subject", verb: "Verb" }}
        maxSelections={2}
        onToggle={() => undefined}
      />,
    );
    const first = screen.getByRole("button", { name: "a, Subject" });
    expect(first).toBeEnabled();
    expect(first).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "b" })).toBeDisabled();
  });
});

describe("match chain numbers", () => {
  it("numbers a three-column chain from its first entry", () => {
    const marks = chainMarks({ x: "p", a: "x", b: "y" });
    expect(marks.get("a")).toBe(marks.get("x"));
    expect(marks.get("p")).toBe(marks.get("x"));
    expect(marks.get("b")).not.toBe(marks.get("a"));
  });
});

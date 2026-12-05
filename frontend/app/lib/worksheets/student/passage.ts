import type { PassageLine } from "~/types/worksheetStudent";

export interface DisplayLine {
  label: string;
  text: string;
  tokens: string[];
}

export type SelectionUnit = "word" | "phrase" | "line";

export interface PassageUnit {
  index: number;
  lineIndex: number;
  text: string;
}

// The Hebrew mark ranges a passage can hide (WORKSHEETS.md "Graded marks").
// Letters, dagesh, and shin/sin dots always stay, so the text stays readable.
export const HIDDEN_CANTILLATION = /[\u0591-\u05AF]/g;
// Vowels, including qamets qatan.
export const HIDDEN_VOWELS = /[\u05B0-\u05BB\u05C7]/g;

/** Vowels and cantillation off, as the student passage view shows them. */
export function hideVowels(text: string): string {
  return text.replace(HIDDEN_CANTILLATION, "").replace(HIDDEN_VOWELS, "");
}

export function passageLines(raw: unknown): DisplayLine[] {
  if (!Array.isArray(raw)) return [];
  const lines: DisplayLine[] = [];
  raw.forEach((row, index) => {
    if (!row || typeof row !== "object") return;
    const line = row as PassageLine;
    const text = typeof line.text === "string" ? line.text : "";
    const tokens = Array.isArray(line.tokens)
      ? line.tokens.filter(
          (token): token is string => typeof token === "string",
        )
      : text.split(/\s+/).filter(Boolean);
    const label =
      typeof line.label === "string" && line.label.length > 0
        ? line.label
        : String(index + 1);
    lines.push({
      label,
      text,
      tokens: tokens.length > 0 ? tokens : text.split(/\s+/).filter(Boolean),
    });
  });
  return lines;
}

/**
 * 0-based units across the passage. Word and phrase items share token
 * indexes; a line item's unit is the line index. The grader reads these
 * indexes and ignores the displayed text.
 */
export function unitsFor(
  lines: DisplayLine[],
  unit: SelectionUnit,
): PassageUnit[] {
  if (unit === "line") {
    return lines.map((line, lineIndex) => ({
      index: lineIndex,
      lineIndex,
      text: line.text || line.tokens.join(" "),
    }));
  }
  const units: PassageUnit[] = [];
  let index = 0;
  for (let lineIndex = 0; lineIndex < lines.length; lineIndex++) {
    for (const text of lines[lineIndex].tokens) {
      units.push({ index, lineIndex, text });
      index += 1;
    }
  }
  return units;
}

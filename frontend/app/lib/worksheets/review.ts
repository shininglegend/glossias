// Display helpers for the teacher review queue (WORKSHEETS.md W7).
import type { ReviewAnswer, ReviewGroup } from "~/services/worksheetEditorApi";
import {
  choiceConfig,
  clozeLanguage,
  promptOf,
  responseConfig,
} from "./student/config";
import { blankIds, plainText } from "./student/richText";

/** One student's answer to an item, with any part rows beside it. */
export interface ReviewRow {
  userId: string;
  answer: ReviewAnswer;
  parts: ReviewAnswer[];
}

/**
 * Groups the queue's answers by student. A verdict applies to the student's
 * whole answer (the row with no part key), so parts ride along with it.
 */
export function reviewRows(group: ReviewGroup): ReviewRow[] {
  const rows = new Map<string, ReviewRow>();
  for (const answer of group.answers) {
    const row = rows.get(answer.userId);
    if (!row) {
      rows.set(answer.userId, { userId: answer.userId, answer, parts: [] });
    } else if (!answer.partKey && row.answer.partKey) {
      row.parts.push(row.answer);
      row.answer = answer;
    } else {
      row.parts.push(answer);
    }
  }
  return [...rows.values()];
}

/** Number of students waiting across the queue. */
export function pendingStudents(groups: ReviewGroup[]): number {
  return groups.reduce((sum, group) => sum + reviewRows(group).length, 0);
}

function strings(value: unknown): string[] {
  return Array.isArray(value)
    ? value.map((item) => String(item ?? "").trim()).filter(Boolean)
    : [];
}

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

/** The student's answer as lines of text, in the order the item shows them. */
export function answerLines(
  type: string,
  config: unknown,
  value: Record<string, unknown>,
): string[] {
  switch (type) {
    case "response": {
      const text = typeof value.text === "string" ? value.text.trim() : "";
      return text ? [text] : strings(value.items);
    }
    case "cloze": {
      const blanks = record(value.blanks);
      const order = blankIds(promptOf(config));
      const ids = [
        ...order.filter((id) => id in blanks),
        ...Object.keys(blanks).filter((id) => !order.includes(id)),
      ];
      return ids.map((id) => String(blanks[id] ?? "").trim());
    }
    case "choice": {
      const options = choiceConfig(config).options;
      return strings(value.selected).map((id) => {
        const option = options.find((row) => row.id === id);
        return (option && plainText(option.content)) || id;
      });
    }
    case "match":
      return Object.entries(record(value.pairs)).map(
        ([left, right]) => `${left} → ${String(right)}`,
      );
    case "grid":
      return Object.entries(record(value.cells)).map(
        ([cell, text]) => `${cell}: ${String(text ?? "")}`,
      );
    default:
      return [JSON.stringify(value)];
  }
}

/** The answer language the item asks for ("target", "en", ...). */
export function answerLanguageOf(type: string, config: unknown): string {
  if (type === "response") return responseConfig(config).language;
  if (type === "cloze") return clozeLanguage(config);
  return "target";
}

/**
 * Whether "add as accepted answer" applies: the backend promotes a single
 * written short answer or a cloze answer, nothing else.
 */
export function canPromote(
  type: string,
  value: Record<string, unknown>,
): boolean {
  if (type === "response") {
    return (
      typeof value.text === "string" &&
      value.text.trim() !== "" &&
      !(Array.isArray(value.items) && value.items.length > 0)
    );
  }
  if (type === "cloze") {
    return Object.keys(record(value.blanks)).length > 0;
  }
  return false;
}

/** The key's accepted answers, for the teacher to compare against. */
export function acceptedAnswers(type: string, key: unknown): string[] {
  const doc = record(key);
  if (type === "response") return strings(doc.accepted);
  if (type === "cloze") {
    return Object.values(record(doc.blanks)).map((blank) =>
      strings(record(blank).accepted).join(" / "),
    );
  }
  return [];
}

/** "40%" for an AI confidence of 0.4. */
export function confidenceLabel(confidence: number): string {
  return `${Math.round(confidence * 100)}%`;
}

/**
 * "Student 1", "Student 2", ... in order of first appearance, the same label
 * for a student on every item. The queue carries ids, not names.
 */
export function studentLabels(groups: ReviewGroup[]): Map<string, string> {
  const labels = new Map<string, string>();
  for (const group of groups) {
    for (const answer of group.answers) {
      if (!labels.has(answer.userId)) {
        labels.set(answer.userId, `Student ${labels.size + 1}`);
      }
    }
  }
  return labels;
}

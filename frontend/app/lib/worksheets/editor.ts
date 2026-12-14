import type { WorksheetItemType } from "~/types/worksheetStudent";
import { mixedScriptRanges } from "./richtext/runs";

export interface EditorIssue {
  code: string;
  itemId?: number;
  message: string;
  /** For `review_flag`: the flag, such as "needs_key". */
  flag?: string;
}

/** Where in the item form an issue is shown, next to the field it affects. */
export type IssueSlot =
  "top" | "prompt" | "key" | "picture" | "media" | "points";

export function issueSlot(issue: EditorIssue): IssueSlot {
  switch (issue.code) {
    case "missing_key":
    case "select_anchor":
    case "missing_chart":
      return "key";
    case "picture_facts":
      return "picture";
    case "mixed_script":
      return "prompt";
    case "missing_media":
      return "media";
    case "points_differ":
      return "points";
    case "review_flag":
      if (issue.flag === "needs_key") return "key";
      if (issue.flag === "media_missing") return "media";
      return "top";
    default:
      return "top";
  }
}

export interface EditorChecklist {
  errors: EditorIssue[];
  warnings: EditorIssue[];
}

export interface EditorItem {
  id: number;
  parentId?: number | null;
  position: number;
  type: WorksheetItemType;
  config: Record<string, unknown>;
  answerKey?: Record<string, unknown> | null;
  points: number;
  grading: string;
  gradedMarks?: string[] | null;
  passageId?: number | null;
  reviewFlags?: string[] | null;
}

export interface EditorSheet {
  id: number;
  courseId: number;
  code: string;
  week: number;
  part: number;
  title?: string;
  languageCode: string;
  expectedPoints?: number | null;
  status: string;
  version: number;
  settings: Record<string, unknown>;
  availableFrom?: string | null;
  dueAt?: string | null;
  updatedAt?: string;
}

/** Worksheet languages the backend accepts (worksheets.LangHebrew/LangGreek). */
export const worksheetLanguages: { code: string; label: string }[] = [
  { code: "he", label: "Hebrew" },
  { code: "grc", label: "Greek" },
];

export const insertMenu: { type: WorksheetItemType; label: string }[] = [
  { type: "section", label: "Section heading" },
  { type: "instruction", label: "Instructions" },
  { type: "task", label: "Checkbox task" },
  { type: "duration", label: "Reading time" },
  { type: "response", label: "Short answer" },
  { type: "cloze", label: "Fill in the blanks" },
  { type: "choice", label: "Multiple choice" },
  { type: "match", label: "Matching" },
  { type: "grid", label: "Table or chart" },
  { type: "select", label: "Select in passage" },
  { type: "print", label: "Printable page" },
  { type: "group", label: "Group with shared picture" },
];

export type EditorCommand =
  "insert" | "duplicate" | "up" | "down" | "undo" | "redo" | "same";

export function editorCommand(event: {
  key: string;
  metaKey: boolean;
  ctrlKey: boolean;
  altKey: boolean;
  shiftKey?: boolean;
  target: EventTarget | null;
}): EditorCommand | null {
  const el = event.target as HTMLElement | null;
  const tag = el?.tagName;
  const typing =
    tag === "INPUT" ||
    tag === "TEXTAREA" ||
    tag === "SELECT" ||
    el?.isContentEditable;
  const mod = event.metaKey || event.ctrlKey;
  if (mod && event.key.toLowerCase() === "d" && !typing) return "duplicate";
  if (mod && !typing) {
    const key = event.key.toLowerCase();
    if (key === "z") return event.shiftKey ? "redo" : "undo";
    if (key === "y") return "redo";
  }
  if (event.altKey && event.key === "ArrowUp" && !typing) return "up";
  if (event.altKey && event.key === "ArrowDown" && !typing) return "down";
  if (!typing && event.key === "/") return "insert";
  if (!typing && event.key === "Enter" && el?.dataset.outlineItem)
    return "same";
  return null;
}

export function pointTotal(items: EditorItem[]): number {
  return items.reduce(
    (sum, item) => (item.type === "group" ? sum : sum + item.points),
    0,
  );
}

/**
 * Checks the server alone can run: they need the course's media, passages
 * and charts (Go ChecklistFor). The editor shows them from the last
 * checklist the server sent (load, publish, restore, quick entry).
 */
export const SERVER_ONLY_CHECKS = new Set([
  "missing_media",
  "missing_chart",
  "select_anchor",
]);

/**
 * The checklist computed locally on every edit, plus the server-only issues
 * from the last server checklist for items that still exist.
 */
export function editorChecklist(
  sheet: { expectedPoints?: number | null },
  items: EditorItem[],
  server: EditorChecklist | null | undefined,
): EditorChecklist {
  const live = checklistFor(sheet, items);
  const ids = new Set(items.map((item) => item.id));
  const keep = (issue: EditorIssue) =>
    SERVER_ONLY_CHECKS.has(issue.code) &&
    (issue.itemId == null || ids.has(issue.itemId));
  return {
    errors: [...live.errors, ...(server?.errors ?? []).filter(keep)],
    warnings: [...live.warnings, ...(server?.warnings ?? []).filter(keep)],
  };
}

/** The checks that need only the worksheet itself (see SERVER_ONLY_CHECKS). */
export function checklistFor(
  sheet: { expectedPoints?: number | null },
  items: EditorItem[],
): EditorChecklist {
  const errors: EditorIssue[] = [];
  const warnings: EditorIssue[] = [];
  const children = new Map<number, number>();
  for (const item of items) {
    if (item.parentId != null) {
      children.set(item.parentId, (children.get(item.parentId) ?? 0) + 1);
    }
  }
  for (const item of items) {
    if (
      needsKey(item) &&
      !hasAnswer(item.answerKey) &&
      !chartBacked(item.config)
    ) {
      errors.push({
        code: "missing_key",
        itemId: item.id,
        message: "auto-graded item has no answer key",
      });
    }
    if (item.type === "group" && (children.get(item.id) ?? 0) === 0) {
      errors.push({
        code: "empty_group",
        itemId: item.id,
        message: "group has no items",
      });
    }
    if (
      item.type === "group" &&
      item.config.image_media_id &&
      !String(item.config.picture_facts ?? "").trim()
    ) {
      warnings.push({
        code: "picture_facts",
        itemId: item.id,
        message: "picture has no picture facts",
      });
    }
    if (mixes(item.config)) {
      warnings.push({
        code: "mixed_script",
        itemId: item.id,
        message: "a word mixes alphabets",
      });
    }
    for (const flag of item.reviewFlags ?? []) {
      warnings.push({
        code: "review_flag",
        itemId: item.id,
        flag,
        message: `unresolved flag: ${flagName(flag)}`,
      });
    }
  }
  if (
    sheet.expectedPoints != null &&
    sheet.expectedPoints !== pointTotal(items)
  ) {
    warnings.push({
      code: "points_differ",
      message: "point total differs from the expected total",
    });
  }
  return { errors, warnings };
}

function needsKey(item: EditorItem): boolean {
  return item.grading === "auto" || item.grading === "auto_then_ai";
}

function hasAnswer(key: EditorItem["answerKey"]): boolean {
  if (!key) return false;
  for (const name of [
    "accepted",
    "blanks",
    "correct",
    "pairs",
    "targets",
    "cells",
  ]) {
    const value = key[name];
    if (
      value &&
      typeof value === "object" &&
      Object.keys(value as object).length > 0
    )
      return true;
    if (Array.isArray(value) && value.length > 0) return true;
  }
  return false;
}

// Matches Go chartBacked: the reference must name a chart by key or id.
function chartBacked(config: Record<string, unknown>): boolean {
  const ref = config.chart_ref as
    { chart_key?: unknown; chart_id?: unknown } | null | undefined;
  if (!ref || typeof ref !== "object") return false;
  return (
    (typeof ref.chart_key === "string" && ref.chart_key !== "") ||
    (typeof ref.chart_id === "number" && ref.chart_id > 0)
  );
}

function mixes(value: unknown): boolean {
  let found = false;
  const walk = (node: unknown) => {
    if (found) return;
    if (typeof node === "string") {
      if (mixedScriptRanges(node).length > 0) found = true;
      return;
    }
    if (Array.isArray(node)) node.forEach(walk);
    else if (node && typeof node === "object")
      Object.values(node).forEach(walk);
  };
  walk(value);
  return found;
}

export function moveItem(
  ids: number[],
  id: number,
  direction: -1 | 1,
): number[] | null {
  const index = ids.indexOf(id);
  const next = index + direction;
  if (index < 0 || next < 0 || next >= ids.length) return null;
  const copy = ids.slice();
  const [row] = copy.splice(index, 1);
  copy.splice(next, 0, row);
  return copy;
}

/** "media_missing" as "media missing". */
export function flagName(flag: string): string {
  return flag.replaceAll("_", " ");
}

/** Plain text of a rich-text doc, with the name of each media link included. */
function titleText(value: unknown): string {
  if (typeof value === "string") return value;
  if (!value || typeof value !== "object") return "";
  const node = value as {
    type?: string;
    text?: string;
    name?: string;
    content?: unknown[];
  };
  if (node.type === "link" && node.name) return node.name;
  const parts: string[] = [];
  if (node.text) parts.push(node.text);
  for (const child of node.content ?? []) {
    const text = titleText(child);
    if (text) parts.push(text);
  }
  return parts.join(" ").trim();
}

/** The text an author would recognize an item by, cut to `max` characters. */
export function itemTitle(item: EditorItem, max = 36): string {
  const config = item.config;
  const checks = Array.isArray(config.checks)
    ? (config.checks as { label?: unknown }[])
    : [];
  const sources = [
    config.title,
    config.prompt,
    config.text,
    config.instructions,
    config.label,
    config.shared,
    checks.map((check) => titleText(check.label)).join(" / "),
  ];
  for (const source of sources) {
    const text = titleText(source).trim();
    if (text) return text.length > max ? `${text.slice(0, max)}…` : text;
  }
  return "";
}

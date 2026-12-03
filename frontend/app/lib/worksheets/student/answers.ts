import type {
  AnswerValue,
  GradeOutcome,
  ItemOutcome,
  SaveResult,
  StoredResponse,
  StudentItem,
  StudentSheet,
  WorksheetScore,
  WorksheetSettings,
  WorksheetWindow,
} from "~/types/worksheetStudent";

const COMPLETION = new Set(["task", "duration", "print"]);

export function asAnswer(value: unknown): AnswerValue {
  if (value && typeof value === "object" && !Array.isArray(value)) {
    return value as AnswerValue;
  }
  if (typeof value === "string") {
    try {
      const parsed: unknown = JSON.parse(value);
      if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
        return parsed as AnswerValue;
      }
    } catch {
      return {};
    }
  }
  return {};
}

export function sameAnswer(a: AnswerValue, b: AnswerValue): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

export function formatPoints(points: number): string {
  if (!Number.isFinite(points)) return "0";
  const rounded = Math.round(points * 100) / 100;
  return String(rounded);
}

export function responseFor(
  responses: StoredResponse[] | null | undefined,
  itemId: number,
): StoredResponse | undefined {
  return (responses ?? []).find(
    (response) => response.itemId === itemId && (response.partKey ?? "") === "",
  );
}

export function isSubmitted(score: WorksheetScore | undefined): boolean {
  return score?.status === "submitted" || score?.status === "graded";
}

export function isCheckable(item: StudentItem): boolean {
  if (
    item.type === "instruction" ||
    item.type === "group" ||
    COMPLETION.has(item.type)
  ) {
    return false;
  }
  return item.grading !== "none";
}

/**
 * A wrong or partial answer with checks left stays editable. Correct,
 * pending, and out-of-checks answers lock. Completion boxes stay editable
 * until the worksheet is submitted or the window closes.
 */
export function isItemLocked(
  item: StudentItem,
  response: StoredResponse | undefined,
  settings: WorksheetSettings,
  score: WorksheetScore | undefined,
  window: WorksheetWindow,
): boolean {
  if (isSubmitted(score) || window.closed) return true;
  if (
    item.type === "instruction" ||
    item.type === "group" ||
    COMPLETION.has(item.type)
  ) {
    return false;
  }
  if (!response || response.state === "saved") return false;
  if (
    response.state === "correct" ||
    response.state === "pending_ai" ||
    response.state === "pending_teacher"
  ) {
    return true;
  }
  if (
    (response.state === "incorrect" || response.state === "partial") &&
    response.checksUsed >= settings.checksPerItem
  ) {
    return true;
  }
  return false;
}

export function hasAnswer(type: string, value: AnswerValue): boolean {
  switch (type) {
    case "response": {
      if (typeof value.text === "string" && value.text.trim()) return true;
      return (
        Array.isArray(value.items) &&
        value.items.some((item) => String(item ?? "").trim())
      );
    }
    case "cloze": {
      const blanks = value.blanks;
      if (!blanks || typeof blanks !== "object") return false;
      return Object.values(blanks as Record<string, unknown>).some((item) =>
        String(item ?? "").trim(),
      );
    }
    case "choice":
      return Array.isArray(value.selected) && value.selected.length > 0;
    case "match": {
      const pairs = value.pairs;
      return (
        !!pairs && typeof pairs === "object" && Object.keys(pairs).length > 0
      );
    }
    case "grid": {
      const cells = value.cells;
      if (!cells || typeof cells !== "object") return false;
      return Object.values(cells as Record<string, unknown>).some((item) =>
        String(item ?? "").trim(),
      );
    }
    case "select":
      return Array.isArray(value.selections) && value.selections.length > 0;
    case "task":
      return Array.isArray(value.checked) && value.checked.some(Boolean);
    case "duration":
      return value.minutes != null || value.seconds != null;
    case "print":
      return value.done === true;
    default:
      return false;
  }
}

export function itemTree(items: StudentItem[]): {
  roots: StudentItem[];
  children: Map<number, StudentItem[]>;
} {
  const children = new Map<number, StudentItem[]>();
  const roots: StudentItem[] = [];
  for (const item of items) {
    if (item.parentId) {
      const list = children.get(item.parentId) ?? [];
      list.push(item);
      children.set(item.parentId, list);
    } else {
      roots.push(item);
    }
  }
  const byPosition = (a: StudentItem, b: StudentItem) =>
    a.position - b.position;
  for (const list of children.values()) list.sort(byPosition);
  roots.sort(byPosition);
  return { roots, children };
}

export function mergeSave(
  sheet: StudentSheet,
  result: SaveResult,
): StudentSheet {
  const saved = new Map(
    result.saved.map((response) => [response.itemId, response]),
  );
  const responses = sheet.responses.map(
    (response) => saved.get(response.itemId) ?? response,
  );
  const seen = new Set(responses.map((response) => response.itemId));
  for (const response of result.saved) {
    if (!seen.has(response.itemId)) responses.push(response);
  }
  return { ...sheet, responses };
}

function applyOutcome(
  response: StoredResponse,
  outcome: ItemOutcome | undefined,
  checksPerItem: number,
  itemType: string | undefined,
): StoredResponse {
  if (!outcome) return response;
  return {
    ...response,
    state: outcome.state,
    pointsAwarded: outcome.points,
    checksUsed: Math.max(0, checksPerItem - outcome.checksLeft),
    verdictSource:
      itemType && COMPLETION.has(itemType)
        ? "completion"
        : response.verdictSource,
  };
}

function syntheticResponse(
  sheet: StudentSheet,
  outcome: ItemOutcome,
  itemType: string | undefined,
): StoredResponse {
  return applyOutcome(
    {
      userId: sheet.score?.userId ?? "",
      itemId: outcome.itemId,
      partKey: "",
      worksheetId: sheet.worksheet.id,
      value: {},
      state: "saved",
      checksUsed: 0,
      updatedAt: new Date(0).toISOString(),
    },
    outcome,
    sheet.settings.checksPerItem,
    itemType,
  );
}

/** Fold a check or submit result into the open sheet. */
export function mergeGrade(
  sheet: StudentSheet,
  outcome: GradeOutcome,
): StudentSheet {
  const next = outcome.saved ? mergeSave(sheet, outcome.saved) : sheet;
  const graded = new Map(outcome.items.map((item) => [item.itemId, item]));
  const types = new Map(next.items.map((item) => [item.id, item.type]));
  const items = next.items.map((item) => {
    const result = graded.get(item.id);
    if (!result || result.answerKey == null) return item;
    return { ...item, answerKey: result.answerKey };
  });
  const responses = next.responses.map((response) =>
    applyOutcome(
      response,
      graded.get(response.itemId),
      next.settings.checksPerItem,
      types.get(response.itemId),
    ),
  );
  const seen = new Set(responses.map((response) => response.itemId));
  for (const result of outcome.items) {
    if (!seen.has(result.itemId)) {
      responses.push(syntheticResponse(next, result, types.get(result.itemId)));
    }
  }
  return { ...next, items, responses, score: outcome.score };
}

/** Stable order so a shuffled column does not jump between renders. */
export function stableShuffle<T>(
  items: readonly T[],
  seed: string,
  key: (item: T) => string,
): T[] {
  return items
    .map((item) => ({ item, rank: hash(`${seed}\0${key(item)}`) }))
    .sort((a, b) => a.rank - b.rank || key(a.item).localeCompare(key(b.item)))
    .map((entry) => entry.item);
}

function hash(value: string): number {
  let h = 2166136261;
  for (let i = 0; i < value.length; i++) {
    h ^= value.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

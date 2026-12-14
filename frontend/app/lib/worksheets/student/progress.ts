import type {
  AnswerValue,
  StudentItem,
  WorksheetScore,
} from "~/types/worksheetStudent";
import { formatPoints, hasAnswer } from "./answers";

/** Items a student does something with: not headings, text or containers. */
export function isActivity(item: StudentItem): boolean {
  return (
    item.type !== "instruction" &&
    item.type !== "group" &&
    item.type !== "section"
  );
}

export interface SheetProgress {
  /** Activities with an answer. */
  done: number;
  total: number;
  /** Ids of the activities with an answer. */
  doneIds: Set<number>;
  /** The first activity, in page order, still without an answer. */
  nextId?: number;
  points: number;
  maxPoints: number;
}

/**
 * How far a student is through a sheet. Items come in page order (roots,
 * each followed by its children); points are the server's running score,
 * falling back to the sum of item points before the first save.
 */
export function sheetProgress(
  items: StudentItem[],
  valueFor: (itemId: number) => AnswerValue,
  score: WorksheetScore | undefined,
): SheetProgress {
  const doneIds = new Set<number>();
  let total = 0;
  let nextId: number | undefined;
  let maxPoints = 0;
  for (const item of items) {
    maxPoints += item.points;
    if (!isActivity(item)) continue;
    total++;
    if (hasAnswer(item.type, valueFor(item.id))) doneIds.add(item.id);
    else nextId ??= item.id;
  }
  return {
    done: doneIds.size,
    total,
    doneIds,
    nextId,
    points: score?.points ?? 0,
    maxPoints: score?.maxPoints ?? maxPoints,
  };
}

/** "3.5 / 8.5 pts" */
export function pointsLabel(points: number, maxPoints: number): string {
  return `${formatPoints(points)} / ${formatPoints(maxPoints)} pts`;
}

/** Why Check is not available yet, in the words of the item's task. */
export function checkHint(type: string): string {
  switch (type) {
    case "choice":
    case "select":
      return "Choose an answer to check";
    case "match":
      return "Match a pair to check";
    case "grid":
      return "Fill in the chart to check";
    default:
      return "Type an answer to check";
  }
}

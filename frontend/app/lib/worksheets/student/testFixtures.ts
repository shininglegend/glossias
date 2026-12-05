// Test builders for the student worksheet types. Imported only by tests.
import type {
  StoredResponse,
  StudentItem,
  StudentSheet,
  WorksheetScore,
  WorksheetSettings,
  WorksheetWindow,
} from "~/types/worksheetStudent";

export const perItemSettings: WorksheetSettings = {
  feedback: "per_item",
  checksPerItem: 1,
  gradedMarks: [],
};

export const openWindow: WorksheetWindow = {
  open: true,
  late: false,
  closed: false,
};

export function studentItem(partial: Partial<StudentItem> = {}): StudentItem {
  return {
    id: 1,
    worksheetId: 1,
    position: 0,
    type: "response",
    schemaVersion: 1,
    config: {},
    points: 1,
    grading: "auto",
    gradedMarks: null,
    ...partial,
  };
}

export function storedResponse(
  partial: Partial<StoredResponse> = {},
): StoredResponse {
  return {
    userId: "u",
    itemId: 1,
    partKey: "",
    worksheetId: 1,
    value: { text: "x" },
    state: "saved",
    checksUsed: 0,
    updatedAt: "2026-01-01T00:00:00Z",
    ...partial,
  };
}

export function worksheetScore(
  partial: Partial<WorksheetScore> = {},
): WorksheetScore {
  return {
    userId: "u",
    worksheetId: 1,
    status: "graded",
    points: 0,
    maxPoints: 1,
    pendingCount: 0,
    updatedAt: "2026-01-01T00:00:00Z",
    ...partial,
  };
}

/** A published sheet with one response item (id 7) saved as "x". */
export function studentSheet(
  partial: Partial<StudentSheet> = {},
): StudentSheet {
  return {
    worksheet: {
      id: 1,
      courseId: 1,
      code: "7.1",
      week: 7,
      part: 1,
      languageCode: "he",
      status: "published",
      settings: {},
      version: 1,
    },
    items: [studentItem({ id: 7 })],
    passages: [],
    responses: [storedResponse({ itemId: 7 })],
    settings: perItemSettings,
    window: openWindow,
    ...partial,
  };
}

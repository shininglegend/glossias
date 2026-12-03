// Student worksheet API shapes from W4 (src/pkg/worksheets).
// Config objects stay as the registry JSON; item renderers narrow them.

export type WorksheetItemType =
  | "instruction"
  | "task"
  | "duration"
  | "response"
  | "cloze"
  | "choice"
  | "match"
  | "grid"
  | "select"
  | "print"
  | "group";

export type FeedbackMode = "per_item" | "on_submit";

export type ResponseState =
  | "saved"
  | "correct"
  | "partial"
  | "incorrect"
  | "pending_ai"
  | "pending_teacher";

export type ScoreStatus = "in_progress" | "submitted" | "graded";

export interface WorksheetWindow {
  availableFrom?: string;
  dueAt?: string;
  open: boolean;
  late: boolean;
  closed: boolean;
}

export interface WorksheetSettings {
  feedback: FeedbackMode;
  checksPerItem: number;
  gradedMarks: string[];
  latePolicy?: string;
}

export interface SheetSummary {
  id: number;
  code: string;
  week: number;
  part: number;
  title?: string;
  languageCode: string;
  window: WorksheetWindow;
  status: "not_started" | ScoreStatus;
  points: number;
  maxPoints: number;
  pendingCount: number;
}

export interface WorksheetMeta {
  id: number;
  courseId: number;
  code: string;
  week: number;
  part: number;
  title?: string;
  languageCode: string;
  storyId?: number;
  expectedPoints?: number;
  status: string;
  settings: unknown;
  version: number;
}

export interface StudentItem {
  id: number;
  worksheetId: number;
  parentId?: number;
  position: number;
  type: WorksheetItemType | string;
  schemaVersion: number;
  config: unknown;
  answerKey?: unknown;
  points: number;
  grading: string;
  gradedMarks: string[] | null;
  passageId?: number;
}

export interface PassageLine {
  label?: string;
  text?: string;
  tokens?: string[];
}

export interface StudentPassage {
  id: number;
  courseId: number;
  name: string;
  storyId?: number;
  lines?: PassageLine[] | null;
  languageCode: string;
}

export interface StoredResponse {
  userId: string;
  itemId: number;
  partKey: string;
  worksheetId: number;
  value: unknown;
  state: ResponseState | string;
  verdictSource?: string;
  aiConfidence?: number;
  feedback?: string;
  pointsAwarded?: number;
  checksUsed: number;
  updatedAt: string;
  gradedAt?: string;
}

export interface WorksheetScore {
  userId: string;
  worksheetId: number;
  status: ScoreStatus | string;
  points: number;
  maxPoints: number;
  pendingCount: number;
  submittedAt?: string;
  updatedAt: string;
  code?: string;
  week?: number;
  part?: number;
  title?: string;
}

export interface SheetChartCell {
  rowKey: string;
  colKey: string;
  value: string;
}

/** A paradigm cited by a worksheet item, without its answer key. */
export interface SheetChart {
  id: number;
  courseId: number;
  key: string;
  definition: unknown;
  cells?: SheetChartCell[];
}

export interface StudentSheet {
  worksheet: WorksheetMeta;
  items: StudentItem[];
  passages: StudentPassage[];
  responses: StoredResponse[];
  charts?: SheetChart[];
  settings: WorksheetSettings;
  window: WorksheetWindow;
  score?: WorksheetScore;
}

export interface PartResult {
  key: string;
  correct: boolean;
  final_form_slip?: boolean;
  mark_slips?: string[];
  bad_format?: boolean;
}

export interface ItemOutcome {
  itemId: number;
  state: ResponseState | string;
  points?: number;
  maxPoints: number;
  parts: PartResult[];
  reason?: string;
  checksLeft: number;
  answerKey?: unknown;
}

export interface SkippedItem {
  itemId: number;
  reason: string;
}

export interface SaveResult {
  saved: StoredResponse[];
  locked: number[];
}

export interface GradeOutcome {
  items: ItemOutcome[];
  skipped: SkippedItem[];
  score: WorksheetScore;
  saved?: SaveResult;
}

/** One item's answer, the grader-contract object stored under responses.value. */
export type AnswerValue = Record<string, unknown>;

export interface AnswerPayload {
  itemId: number;
  value: AnswerValue;
}

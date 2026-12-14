import { useCallback, useMemo } from "react";
import type {
  EditorChecklist,
  EditorItem,
  EditorSheet,
} from "~/lib/worksheets/editor";
import {
  WorksheetRequestError,
  useWorksheetRequest,
} from "~/services/worksheetRequest";

export interface EditorDoc {
  worksheet: EditorSheet;
  items: EditorItem[];
  started: number;
  checklist: EditorChecklist;
}

export interface EditorConflict {
  version: number;
  title?: string;
  updatedAt?: string;
}

/** A student whose awarded points a regrade would lower. */
export interface PointLoss {
  userId: string;
  before: number;
  after: number;
}

/** One student's answer waiting on the teacher (worksheets.ReviewAnswer). */
export interface ReviewAnswer {
  userId: string;
  partKey?: string;
  value: Record<string, unknown>;
  /** pending_teacher, or pending_ai for an AI job that never settled. */
  state: string;
  /** The AI's one-sentence feedback when the AI routed it here. */
  feedback?: string;
  aiConfidence?: number;
  updatedAt: string;
}

/** One item and every answer in the class still waiting on it. */
export interface ReviewGroup {
  itemId: number;
  position: number;
  type: string;
  points: number;
  grading: string;
  config: unknown;
  answerKey?: unknown;
  answers: ReviewAnswer[];
}

export interface ReviewQueue {
  worksheetId: number;
  code: string;
  title?: string;
  languageCode: string;
  groups: ReviewGroup[];
}

/** A teacher decision on one student's answer (worksheets.ReviewVerdict). */
export interface ReviewVerdict {
  userId: string;
  verdict: "accept" | "reject" | "partial";
  feedback?: string;
  /** Required for partial: between 0 and the item's points. */
  points?: number;
  /** Add this written answer to the key; needs accept. */
  promote?: boolean;
}

export interface ReviewApplied {
  graded: number;
  promoted: boolean;
}

/** The 409 error of a save that would lower awarded points. */
export const POINT_LOSS_ERROR = "confirm point loss";

/** The 409 error of a language change on a worksheet students answered. */
export const LANGUAGE_LOCKED_ERROR =
  "students have answered this worksheet, so its language cannot change";

/** The 409 error of a code another worksheet in the course already has. */
export const DUPLICATE_CODE_ERROR = "a worksheet with that code already exists";

/** The stored language and settings a refused language change returns. */
export interface LanguageLocked {
  languageCode?: string;
  settings?: Record<string, unknown>;
}

/**
 * A failed editor call, with the edit conflict, the students who would lose
 * points, or the blocked publish checklist parsed.
 */
export class EditorRequestError extends WorksheetRequestError {
  conflict?: EditorConflict;
  pointLoss?: PointLoss[];
  languageLocked?: LanguageLocked;
  duplicateCode?: boolean;
  checklist?: EditorChecklist;

  constructor(status: number, error: string, data?: unknown) {
    super(status, error, data);
    this.name = "EditorRequestError";
    if (status === 409 && error === POINT_LOSS_ERROR) {
      this.pointLoss = Array.isArray(data) ? (data as PointLoss[]) : [];
    } else if (status === 409 && error === LANGUAGE_LOCKED_ERROR) {
      this.languageLocked = (data as LanguageLocked | undefined) ?? {};
    } else if (status === 409 && error === DUPLICATE_CODE_ERROR) {
      this.duplicateCode = true;
    } else if (status === 409) {
      this.conflict = data as EditorConflict;
    }
    this.checklist =
      error === "publish blocked" ? (data as EditorChecklist) : undefined;
  }
}

export function useWorksheetEditorApi() {
  const request = useWorksheetRequest();

  const send = useCallback(
    async <T>(path: string, init?: RequestInit): Promise<T> => {
      try {
        return await request<T>(`/api/admin${path}`, init);
      } catch (err) {
        if (err instanceof WorksheetRequestError) {
          throw new EditorRequestError(err.status, err.error, err.data);
        }
        throw err;
      }
    },
    [request],
  );

  // Memoized: EditorShell, the worksheet list and the inspector depend on
  // this object in effects, and a fresh one per render reloads in a loop.
  return useMemo(
    () => ({
      list: (courseId: number) =>
        send<{ worksheets: EditorSheet[] }>(`/courses/${courseId}/worksheets`),
      create: (
        courseId: number,
        code: string,
        title: string,
        languageCode: string,
      ) =>
        send<EditorSheet>(`/courses/${courseId}/worksheets`, {
          method: "POST",
          body: JSON.stringify({
            code,
            title,
            languageCode,
            expectedPoints: 0,
          }),
        }),
      load: (id: number) => send<EditorDoc>(`/worksheets/${id}/editor`),
      saveSheet: (sheet: EditorSheet) =>
        send<EditorSheet>(`/worksheets/${sheet.id}`, {
          method: "PUT",
          body: JSON.stringify(sheet),
        }),
      insert: (
        worksheetId: number,
        version: number,
        type: string,
        parentId?: number | null,
      ) =>
        send<EditorItem>(`/worksheets/${worksheetId}/items`, {
          method: "POST",
          body: JSON.stringify({
            version,
            type,
            parentId: parentId ?? undefined,
          }),
        }),
      saveItem: (
        worksheetId: number,
        version: number,
        item: EditorItem,
        confirmPointLoss = false,
      ) =>
        send<EditorItem>(`/worksheets/${worksheetId}/items/${item.id}`, {
          method: "PUT",
          body: JSON.stringify({
            version,
            confirmPointLoss,
            type: item.type,
            parentId: item.parentId,
            points: item.points,
            grading: item.grading,
            config: item.config,
            answerKey: item.answerKey,
            gradedMarks: item.gradedMarks ?? null,
            passageId: item.passageId,
            reviewFlags: item.reviewFlags ?? [],
            position: item.position,
          }),
        }),
      removeItem: (worksheetId: number, itemId: number, version: number) =>
        send<{ version: number }>(
          `/worksheets/${worksheetId}/items/${itemId}?version=${version}`,
          {
            method: "DELETE",
          },
        ),
      reorder: (
        worksheetId: number,
        version: number,
        parentId: number | null,
        itemIds: number[],
      ) =>
        send<{ version: number }>(`/worksheets/${worksheetId}/reorder`, {
          method: "POST",
          body: JSON.stringify({ version, parentId, itemIds }),
        }),
      publish: (worksheetId: number, version: number) =>
        send<EditorDoc>(`/worksheets/${worksheetId}/publish`, {
          method: "POST",
          body: JSON.stringify({ version }),
        }),
      revisions: (worksheetId: number) =>
        send<{
          revisions: {
            id: number;
            reason: string;
            savedBy?: string;
            savedAt: string;
          }[];
        }>(`/worksheets/${worksheetId}/revisions`),
      restore: (
        worksheetId: number,
        revisionId: number,
        version: number,
        confirmPointLoss = false,
      ) =>
        send<EditorDoc>(
          `/worksheets/${worksheetId}/revisions/${revisionId}/restore`,
          {
            method: "POST",
            body: JSON.stringify({ version, confirmPointLoss }),
          },
        ),
      reviewQueue: (worksheetId: number) =>
        send<ReviewQueue>(`/worksheets/${worksheetId}/review`),
      applyReview: (
        itemId: number,
        verdicts: ReviewVerdict[],
        confirmPointLoss = false,
      ) =>
        send<ReviewApplied>(`/worksheets/items/${itemId}/review`, {
          method: "POST",
          body: JSON.stringify({ confirmPointLoss, verdicts }),
        }),
      tryAnswer: (worksheetId: number, itemId: number, value: unknown) =>
        send<{ verdict: string; feedback?: string; points: number }>(
          `/worksheets/${worksheetId}/items/${itemId}/try`,
          { method: "POST", body: JSON.stringify({ value }) },
        ),
      suggestAnswers: (worksheetId: number, itemId: number) =>
        send<{
          answers: string[];
          pictureFacts?: string;
          unavailable?: boolean;
        }>(`/worksheets/${worksheetId}/items/${itemId}/suggest`, {
          method: "POST",
          body: "{}",
        }),
      itemTemplates: async (courseId: number) => {
        const data = await send<{
          templates: { id: number; name: string; body: unknown }[];
        }>(`/courses/${courseId}/item-templates`);
        return data.templates.map((row) => ({
          id: row.id,
          name: row.name,
          body:
            typeof row.body === "string" ? row.body : JSON.stringify(row.body),
        }));
      },
      saveItemTemplate: async (
        courseId: number,
        name: string,
        body: unknown,
      ) => {
        const saved = await send<{ id: number; name: string; body: unknown }>(
          `/courses/${courseId}/item-templates`,
          { method: "POST", body: JSON.stringify({ name, body }) },
        );
        return {
          id: saved.id,
          name: saved.name,
          body:
            typeof saved.body === "string"
              ? saved.body
              : JSON.stringify(saved.body),
        };
      },
      quickEntry: (worksheetId: number, version: number, text: string) =>
        send<EditorDoc>(`/worksheets/${worksheetId}/quick-entry`, {
          method: "POST",
          body: JSON.stringify({ text, version, confirm: true }),
        }),
      copySheet: (
        worksheetId: number,
        code: string,
        courseId: number,
        title = "",
      ) =>
        send<EditorSheet>(`/worksheets/${worksheetId}/copy`, {
          method: "POST",
          body: JSON.stringify({ code, courseId, title }),
        }),
      copySet: (courseId: number, destCourseId: number) =>
        send<{ worksheets: EditorSheet[] }>(
          `/courses/${courseId}/worksheets/copy-set`,
          {
            method: "POST",
            body: JSON.stringify({ destCourseId }),
          },
        ),
      fromTemplate: (
        courseId: number,
        name: string,
        code: string,
        title: string,
        language: string,
        vars: {
          story: string;
          chapter: string;
          cards: string;
          lecture: string;
        },
      ) =>
        send<EditorDoc>(`/courses/${courseId}/worksheets/from-template`, {
          method: "POST",
          body: JSON.stringify({ name, code, title, language, ...vars }),
        }),
      saveTemplate: (
        courseId: number,
        name: string,
        body: Record<string, unknown>,
      ) =>
        send<unknown>(`/courses/${courseId}/worksheet-templates`, {
          method: "POST",
          body: JSON.stringify({
            id: 0,
            courseId,
            kind: "item",
            name,
            body,
          }),
        }),
    }),
    [send],
  );
}

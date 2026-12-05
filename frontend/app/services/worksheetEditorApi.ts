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

/** A failed editor call, with the 409 conflict or publish checklist parsed. */
export class EditorRequestError extends WorksheetRequestError {
  conflict?: EditorConflict;
  checklist?: EditorChecklist;

  constructor(status: number, error: string, data?: unknown) {
    super(status, error, data);
    this.name = "EditorRequestError";
    this.conflict = status === 409 ? (data as EditorConflict) : undefined;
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
      saveItem: (worksheetId: number, version: number, item: EditorItem) =>
        send<EditorItem>(`/worksheets/${worksheetId}/items/${item.id}`, {
          method: "PUT",
          body: JSON.stringify({
            version,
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
      restore: (worksheetId: number, revisionId: number, version: number) =>
        send<EditorDoc>(
          `/worksheets/${worksheetId}/revisions/${revisionId}/restore`,
          {
            method: "POST",
            body: JSON.stringify({ version }),
          },
        ),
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
      copySheet: (worksheetId: number, code: string, courseId: number) =>
        send<EditorSheet>(`/worksheets/${worksheetId}/copy`, {
          method: "POST",
          body: JSON.stringify({ code, courseId }),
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
        vars: {
          story: string;
          chapter: string;
          cards: string;
          lecture: string;
        },
      ) =>
        send<EditorDoc>(`/courses/${courseId}/worksheets/from-template`, {
          method: "POST",
          body: JSON.stringify({ name, code, title, ...vars }),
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

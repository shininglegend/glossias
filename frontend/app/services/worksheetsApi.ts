import { useCallback, useMemo } from "react";
import type { APIResponse } from "~/services/api";
import {
  requestErrorMessage,
  useWorksheetRequest,
} from "~/services/worksheetRequest";
import type {
  AnswerPayload,
  GradeOutcome,
  SaveResult,
  SheetSummary,
  StudentSheet,
  WorksheetSettings,
} from "~/types/worksheetStudent";

function list<T>(value: T[] | null | undefined): T[] {
  return Array.isArray(value) ? value : [];
}

function settingsOf(value: WorksheetSettings | undefined): WorksheetSettings {
  return {
    feedback: value?.feedback === "on_submit" ? "on_submit" : "per_item",
    checksPerItem:
      value?.checksPerItem && value.checksPerItem > 0 ? value.checksPerItem : 1,
    gradedMarks: list(value?.gradedMarks),
    latePolicy: value?.latePolicy,
  };
}

export function normalizeSheet(sheet: StudentSheet): StudentSheet {
  return {
    ...sheet,
    items: list(sheet.items),
    passages: list(sheet.passages),
    responses: list(sheet.responses),
    charts: list(sheet.charts),
    settings: settingsOf(sheet.settings),
  };
}

export function worksheetError(error: string | undefined): string {
  switch (error) {
    case "not_open":
      return "This worksheet is not open yet.";
    case "closed":
      return "This worksheet is closed.";
    case "already_submitted":
      return "This worksheet is already submitted.";
    case "checks_off":
      return "This worksheet is graded when you submit it.";
    case "payment_required":
      return "Payment required.";
    default:
      return error || "Something went wrong.";
  }
}

export function useWorksheetsApi() {
  const request = useWorksheetRequest();

  // Student calls never throw: a failure comes back as {success: false}.
  const call = useCallback(
    async <T>(path: string, init?: RequestInit): Promise<APIResponse<T>> => {
      try {
        return { success: true, data: await request<T>(`/api${path}`, init) };
      } catch (error) {
        return {
          success: false,
          error: requestErrorMessage(error, "Something went wrong."),
        };
      }
    },
    [request],
  );

  return useMemo(
    () => ({
      list: (courseId: number) =>
        call<SheetSummary[]>(`/worksheets?course_id=${courseId}`),
      get: async (id: number): Promise<APIResponse<StudentSheet>> => {
        const result = await call<StudentSheet>(`/worksheets/${id}`);
        if (!result.success || !result.data) return result;
        return { success: true, data: normalizeSheet(result.data) };
      },
      save: (id: number, answers: AnswerPayload[], keepalive = false) =>
        call<SaveResult>(`/worksheets/${id}/responses`, {
          method: "PUT",
          body: JSON.stringify({ answers }),
          keepalive,
        }),
      check: (id: number, itemIds: number[], answers: AnswerPayload[]) =>
        call<GradeOutcome>(`/worksheets/${id}/check`, {
          method: "POST",
          body: JSON.stringify({ itemIds, answers }),
        }),
      submit: (id: number) =>
        call<GradeOutcome>(`/worksheets/${id}/submit`, { method: "POST" }),
    }),
    [call],
  );
}

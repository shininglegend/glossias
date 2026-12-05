import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  storedResponse,
  studentSheet,
} from "~/lib/worksheets/student/testFixtures";
import type { APIResponse } from "~/services/api";
import type {
  AnswerPayload,
  GradeOutcome,
  SaveResult,
  StudentSheet,
} from "~/types/worksheetStudent";
import {
  UNSAVED_SUBMIT_ERROR,
  useWorksheetSession,
} from "./useWorksheetSession";

type Pending<T> = {
  resolve: (value: APIResponse<T>) => void;
  promise: Promise<APIResponse<T>>;
};

function pending<T>(): Pending<T> {
  let resolve!: (value: APIResponse<T>) => void;
  const promise = new Promise<APIResponse<T>>((done) => {
    resolve = done;
  });
  return { resolve, promise };
}

const api = {
  get: vi.fn<(id: number) => Promise<APIResponse<StudentSheet>>>(),
  save: vi.fn<
    (
      id: number,
      answers: AnswerPayload[],
      keepalive?: boolean,
    ) => Promise<APIResponse<SaveResult>>
  >(),
  check:
    vi.fn<
      (
        id: number,
        itemIds: number[],
        answers: AnswerPayload[],
      ) => Promise<APIResponse<GradeOutcome>>
    >(),
  submit: vi.fn<(id: number) => Promise<APIResponse<GradeOutcome>>>(),
  list: vi.fn(),
};

vi.mock("~/services/worksheetsApi", async (importActual) => {
  const actual =
    await importActual<typeof import("~/services/worksheetsApi")>();
  return { ...actual, useWorksheetsApi: () => api };
});

function savedAs(text: string, state = "saved"): APIResponse<SaveResult> {
  return {
    success: true,
    data: {
      saved: [storedResponse({ itemId: 7, value: { text }, state })],
      locked: [],
    },
  };
}

async function settle() {
  await act(async () => {
    for (let i = 0; i < 10; i++) await Promise.resolve();
  });
}

async function advance(ms: number) {
  await act(async () => {
    vi.advanceTimersByTime(ms);
  });
  await settle();
}

async function openSession(sheet = studentSheet()) {
  api.get.mockResolvedValue({ success: true, data: sheet });
  const hook = renderHook(() => useWorksheetSession(1));
  await settle();
  expect(hook.result.current.sheet).not.toBeNull();
  return hook;
}

beforeEach(() => {
  vi.useFakeTimers();
  for (const fn of Object.values(api)) fn.mockReset();
});

afterEach(() => {
  vi.useRealTimers();
});

describe("useWorksheetSession autosave", () => {
  it("saves an answer changed back to the stored value while a save is in flight", async () => {
    const { result } = await openSession(
      studentSheet({
        responses: [storedResponse({ itemId: 7, value: { text: "A" } })],
      }),
    );
    const first = pending<SaveResult>();
    api.save.mockReturnValueOnce(first.promise);
    act(() => result.current.update(7, { text: "B" }));
    await advance(700);
    expect(api.save).toHaveBeenCalledTimes(1);
    expect(api.save.mock.calls[0][1]).toEqual([
      { itemId: 7, value: { text: "B" } },
    ]);

    act(() => result.current.update(7, { text: "A" }));
    api.save.mockResolvedValueOnce(savedAs("A"));
    first.resolve(savedAs("B"));
    await settle();
    await advance(700);

    expect(api.save).toHaveBeenCalledTimes(2);
    expect(api.save.mock.calls[1][1]).toEqual([
      { itemId: 7, value: { text: "A" } },
    ]);
    expect(result.current.valueFor(7)).toEqual({ text: "A" });
    expect(result.current.saveState).toBe("saved");
  });

  it("does not submit when the pending answers could not be saved", async () => {
    const { result } = await openSession();
    api.save.mockResolvedValue({ success: false, error: "Failed to fetch" });
    act(() => result.current.update(7, { text: "typed" }));
    await act(async () => {
      await result.current.submit();
    });
    expect(api.submit).not.toHaveBeenCalled();
    expect(result.current.error).toBe(UNSAVED_SUBMIT_ERROR);
    expect(result.current.valueFor(7)).toEqual({ text: "typed" });
  });

  it("keeps text typed while a check is in flight", async () => {
    const { result } = await openSession(
      studentSheet({
        settings: { ...studentSheet().settings, checksPerItem: 2 },
      }),
    );
    api.save.mockResolvedValue(savedAs("B"));
    act(() => result.current.update(7, { text: "B" }));
    const check = pending<GradeOutcome>();
    api.check.mockReturnValueOnce(check.promise);
    let checking!: Promise<void>;
    act(() => {
      checking = result.current.checkItem(7);
    });
    await settle();
    expect(api.check).toHaveBeenCalledTimes(1);
    expect(api.check.mock.calls[0][2]).toEqual([
      { itemId: 7, value: { text: "B" } },
    ]);

    act(() => result.current.update(7, { text: "BC" }));
    check.resolve({
      success: true,
      data: {
        items: [
          {
            itemId: 7,
            state: "incorrect",
            points: 0,
            maxPoints: 1,
            parts: [],
            checksLeft: 1,
          },
        ],
        skipped: [],
        score: {
          userId: "u",
          worksheetId: 1,
          status: "in_progress",
          points: 0,
          maxPoints: 1,
          pendingCount: 0,
          updatedAt: "2026-01-01T00:00:00Z",
        },
      },
    });
    await act(async () => {
      await checking;
    });
    expect(result.current.valueFor(7)).toEqual({ text: "BC" });

    api.save.mockResolvedValue(savedAs("BC"));
    await advance(700);
    expect(api.save).toHaveBeenLastCalledWith(
      1,
      [{ itemId: 7, value: { text: "BC" } }],
      false,
    );
  });

  it("reloads and locks the sheet when a save says it closed", async () => {
    const { result } = await openSession();
    api.save.mockResolvedValue({ success: false, error: "closed" });
    api.get.mockResolvedValue({
      success: true,
      data: studentSheet({
        window: { open: false, late: false, closed: true },
      }),
    });
    act(() => result.current.update(7, { text: "late" }));
    await advance(700);
    expect(api.get).toHaveBeenCalledTimes(2);
    expect(result.current.sheet?.window.closed).toBe(true);
    expect(result.current.error).toBe("This worksheet is closed.");
    expect(result.current.valueFor(7)).toEqual({ text: "x" });
    act(() => result.current.update(7, { text: "more" }));
    await advance(5000);
    expect(api.save).toHaveBeenCalledTimes(1);
  });

  it("retries a failed save and clears the error once it lands", async () => {
    const { result } = await openSession();
    api.save
      .mockResolvedValueOnce({ success: false, error: "Failed to fetch" })
      .mockResolvedValueOnce(savedAs("ok"));
    act(() => result.current.update(7, { text: "ok" }));
    await advance(700);
    expect(result.current.saveState).toBe("error");
    expect(result.current.error).toBe("Failed to fetch");
    await advance(2000);
    expect(api.save).toHaveBeenCalledTimes(2);
    expect(result.current.saveState).toBe("saved");
    expect(result.current.error).toBeNull();
  });

  it("drops the draft of an item the server reports as locked", async () => {
    const { result } = await openSession();
    api.save.mockResolvedValue({
      success: true,
      data: { saved: [], locked: [7] },
    });
    act(() => result.current.update(7, { text: "late" }));
    await advance(700);
    expect(result.current.valueFor(7)).toEqual({ text: "x" });
  });

  it("flushes pending answers with keepalive on unmount", async () => {
    const { result, unmount } = await openSession();
    api.save.mockResolvedValue(savedAs("bye"));
    act(() => result.current.update(7, { text: "bye" }));
    unmount();
    await settle();
    expect(api.save).toHaveBeenCalledWith(
      1,
      [{ itemId: 7, value: { text: "bye" } }],
      true,
    );
  });
});

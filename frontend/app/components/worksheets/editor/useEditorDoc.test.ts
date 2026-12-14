import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { EditorItem, EditorSheet } from "~/lib/worksheets/editor";
import {
  DUPLICATE_CODE_ERROR,
  EditorRequestError,
  LANGUAGE_LOCKED_ERROR,
  useWorksheetEditorApi,
  type EditorDoc,
} from "~/services/worksheetEditorApi";
import {
  CONFLICT_MESSAGE,
  DUPLICATE_CODE_MESSAGE,
  LANGUAGE_LOCKED_MESSAGE,
  useEditorDoc,
} from "./useEditorDoc";

const fetchMock = vi.fn();
vi.mock("~/lib/authFetch", () => ({
  useAuthenticatedFetch: () => fetchMock,
}));

type Api = Parameters<typeof useEditorDoc>[0];

function sheet(partial: Partial<EditorSheet> = {}): EditorSheet {
  return {
    id: 1,
    courseId: 3,
    code: "7.1",
    week: 7,
    part: 1,
    title: "Week 7",
    languageCode: "he",
    status: "draft",
    version: 1,
    settings: {},
    ...partial,
  };
}

function item(id: number, partial: Partial<EditorItem> = {}): EditorItem {
  return {
    id,
    position: id,
    type: "response",
    points: 1,
    grading: "auto",
    config: { prompt: "" },
    answerKey: { accepted: ["x"] },
    ...partial,
  };
}

function editorDoc(partial: Partial<EditorDoc> = {}): EditorDoc {
  return {
    worksheet: sheet(),
    items: [item(10), item(11)],
    started: 0,
    checklist: { errors: [], warnings: [] },
    ...partial,
  };
}

function fakeApi() {
  return {
    load: vi.fn(async () => editorDoc()),
    saveSheet: vi.fn(async (body: EditorSheet) => ({
      ...body,
      version: body.version + 1,
    })),
    saveItem: vi.fn<
      (
        sheet: number,
        version: number,
        row: EditorItem,
        confirm?: boolean,
      ) => Promise<EditorItem>
    >(async (_sheet, _version, row) => row),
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

async function mount(api = fakeApi()) {
  const hook = renderHook(() => useEditorDoc(api as unknown as Api, 1));
  await settle();
  return { api, ...hook };
}

beforeEach(() => {
  vi.useFakeTimers();
  fetchMock.mockReset();
});

afterEach(() => {
  vi.useRealTimers();
});

describe("useWorksheetEditorApi", () => {
  it("returns the same object across renders so effects do not loop", () => {
    const { result, rerender } = renderHook(() => useWorksheetEditorApi());
    const first = result.current;
    rerender();
    expect(result.current).toBe(first);
  });
});

describe("useEditorDoc autosave", () => {
  it("loads once however often it renders", async () => {
    const { api, rerender } = await mount();
    rerender();
    rerender();
    await settle();
    expect(api.load).toHaveBeenCalledTimes(1);
  });

  it("saves every edited entity, not only the last one touched", async () => {
    const { api, result } = await mount();
    act(() => result.current.patchItem(10, { points: 2 }));
    act(() => result.current.patchSheet({ title: "Renamed" }));
    act(() => result.current.patchItem(11, { points: 3 }));
    await advance(700);
    expect(api.saveSheet).toHaveBeenCalledTimes(1);
    expect(api.saveSheet.mock.calls[0][0].title).toBe("Renamed");
    const savedItems = api.saveItem.mock.calls.map(([, , row]) => [
      row.id,
      row.points,
    ]);
    expect(savedItems).toEqual([
      [10, 2],
      [11, 3],
    ]);
    // Each save sends the version the previous one produced.
    expect(api.saveItem.mock.calls.map(([, version]) => version)).toEqual([
      2, 3,
    ]);
    expect(result.current.status).toBe("saved");
  });

  it("keeps text typed while a save is in flight and saves it next", async () => {
    const api = fakeApi();
    let release!: (row: EditorItem) => void;
    api.saveItem.mockImplementationOnce(
      () =>
        new Promise<EditorItem>((done) => {
          release = done;
        }),
    );
    const { result } = await mount(api);
    act(() => result.current.patchItem(10, { config: { prompt: "a" } }));
    await advance(700);
    expect(api.saveItem).toHaveBeenCalledTimes(1);
    act(() => result.current.patchItem(10, { config: { prompt: "ab" } }));
    release(item(10, { config: { prompt: "a" } }));
    await settle();
    expect(result.current.doc?.items[0].config).toEqual({ prompt: "ab" });
    await advance(700);
    expect(api.saveItem).toHaveBeenCalledTimes(2);
    expect(api.saveItem.mock.calls[1][1]).toBe(2);
    expect(api.saveItem.mock.calls[1][2].config).toEqual({ prompt: "ab" });
    expect(result.current.doc?.worksheet.version).toBe(3);
  });

  it("undo keeps the current version and saves the reverted item", async () => {
    const { api, result } = await mount();
    act(() => result.current.patchItem(10, { points: 2 }));
    await advance(700);
    expect(result.current.doc?.worksheet.version).toBe(2);
    act(() => result.current.undo());
    expect(result.current.doc?.items[0].points).toBe(1);
    expect(result.current.doc?.worksheet.version).toBe(2);
    await advance(700);
    expect(api.saveItem).toHaveBeenCalledTimes(2);
    expect(api.saveItem.mock.calls[1][1]).toBe(2);
    expect(api.saveItem.mock.calls[1][2].points).toBe(1);
    expect(result.current.status).toBe("saved");
  });

  it("redo re-applies an undone edit and a new edit drops the redo branch", async () => {
    const { result } = await mount();
    expect(result.current.canUndo).toBe(false);
    expect(result.current.canRedo).toBe(false);
    act(() => result.current.patchItem(10, { points: 2 }));
    expect(result.current.canUndo).toBe(true);
    act(() => result.current.undo());
    expect(result.current.doc?.items[0].points).toBe(1);
    expect(result.current.canRedo).toBe(true);
    act(() => result.current.redo());
    expect(result.current.doc?.items[0].points).toBe(2);
    expect(result.current.canRedo).toBe(false);
    act(() => result.current.undo());
    act(() => result.current.patchItem(10, { points: 5 }));
    expect(result.current.canRedo).toBe(false);
    act(() => result.current.redo());
    expect(result.current.doc?.items[0].points).toBe(5);
  });

  it("keep mine re-sends the conflicting item on the server's version", async () => {
    const api = fakeApi();
    api.saveItem.mockRejectedValueOnce(
      new EditorRequestError(409, "edit conflict", { version: 4 }),
    );
    const { result } = await mount(api);
    act(() => result.current.patchItem(10, { points: 5 }));
    await advance(700);
    expect(result.current.status).toBe("conflict");
    expect(result.current.conflict).toBe(CONFLICT_MESSAGE);

    api.load.mockResolvedValueOnce(
      editorDoc({
        worksheet: sheet({ version: 4 }),
        items: [item(10), item(11, { points: 9 })],
      }),
    );
    await act(async () => {
      await result.current.keepMine();
    });
    expect(api.saveItem).toHaveBeenCalledTimes(2);
    expect(api.saveItem.mock.calls[1][1]).toBe(4);
    expect(api.saveItem.mock.calls[1][2].points).toBe(5);
    // Another editor's change to an item I did not touch is kept.
    expect(result.current.doc?.items[1].points).toBe(9);
    expect(result.current.conflict).toBeNull();
  });

  it("runs structural operations after pending saves, on the newest version", async () => {
    const { api, result } = await mount();
    act(() => result.current.patchItem(10, { points: 2 }));
    let seen = 0;
    await act(async () => {
      await result.current.run(async (current) => {
        seen = current.worksheet.version;
      });
    });
    expect(api.saveItem).toHaveBeenCalledTimes(1);
    expect(seen).toBe(2);
  });

  it("clears the error once a retried save lands", async () => {
    const api = fakeApi();
    api.saveItem.mockRejectedValueOnce(new TypeError("Failed to fetch"));
    const { result } = await mount(api);
    act(() => result.current.patchItem(10, { points: 2 }));
    await advance(700);
    expect(result.current.status).toBe("error");
    expect(result.current.error).toBe("Failed to fetch");
    await advance(5000);
    expect(api.saveItem).toHaveBeenCalledTimes(2);
    expect(result.current.status).toBe("saved");
    expect(result.current.error).toBeNull();
  });

  it("asks before a save that lowers awarded points, then sends it confirmed", async () => {
    const api = fakeApi();
    api.saveItem.mockRejectedValueOnce(
      new EditorRequestError(409, "confirm point loss", [
        { userId: "u1", before: 1, after: 0 },
      ]),
    );
    const { result } = await mount(api);
    act(() => result.current.patchItem(10, { answerKey: { accepted: ["y"] } }));
    await advance(700);
    expect(result.current.status).toBe("confirm");
    expect(result.current.conflict).toBeNull();
    expect(result.current.pointLoss?.itemId).toBe(10);
    // Nothing else is sent while the question is open.
    act(() => result.current.patchItem(11, { points: 4 }));
    await advance(700);
    expect(api.saveItem).toHaveBeenCalledTimes(1);

    await act(async () => {
      await result.current.confirmPointLoss();
    });
    expect(api.saveItem.mock.calls[1][2].id).toBe(10);
    expect(api.saveItem.mock.calls[1][3]).toBe(true);
    expect(api.saveItem.mock.calls[2][2].id).toBe(11);
    expect(result.current.pointLoss).toBeNull();
    expect(result.current.status).toBe("saved");
  });

  it("puts the language back when students have answered", async () => {
    const api = fakeApi();
    api.load.mockResolvedValueOnce(
      editorDoc({
        worksheet: sheet({ settings: { graded_marks: ["gender"] } }),
      }),
    );
    api.saveSheet.mockRejectedValueOnce(
      new EditorRequestError(409, LANGUAGE_LOCKED_ERROR, {
        languageCode: "he",
        settings: { graded_marks: ["gender"] },
      }),
    );
    const { result } = await mount(api);
    act(() =>
      result.current.patchSheet({
        languageCode: "grc",
        settings: { graded_marks: [], feedback: "on_submit" },
      }),
    );
    await advance(700);
    expect(result.current.status).toBe("error");
    expect(result.current.conflict).toBeNull();
    expect(result.current.error).toBe(LANGUAGE_LOCKED_MESSAGE);
    expect(result.current.doc?.worksheet.languageCode).toBe("he");
    expect(result.current.doc?.worksheet.settings).toEqual({
      graded_marks: ["gender"],
      feedback: "on_submit",
    });
    expect(result.current.doc?.started).toBe(1);
    // A refused change is not retried on its own.
    await advance(5000);
    expect(api.saveSheet).toHaveBeenCalledTimes(1);
    // The other sheet edits go with the next save.
    act(() => result.current.patchSheet({ title: "Week 7b" }));
    await advance(700);
    expect(api.saveSheet).toHaveBeenCalledTimes(2);
    expect(api.saveSheet.mock.calls[1][0]).toMatchObject({
      languageCode: "he",
      title: "Week 7b",
      settings: { feedback: "on_submit" },
    });
    expect(result.current.error).toBeNull();
  });

  it("reports a taken code without blocking the editor", async () => {
    const api = fakeApi();
    api.saveSheet.mockRejectedValueOnce(
      new EditorRequestError(409, DUPLICATE_CODE_ERROR),
    );
    const { result } = await mount(api);
    act(() => result.current.patchSheet({ code: "8.1", week: 8, part: 1 }));
    await advance(700);
    expect(result.current.status).toBe("error");
    expect(result.current.conflict).toBeNull();
    expect(result.current.error).toBe(DUPLICATE_CODE_MESSAGE);
    await advance(5000);
    expect(api.saveSheet).toHaveBeenCalledTimes(1);
    act(() => result.current.patchSheet({ code: "8.2", week: 8, part: 2 }));
    await advance(700);
    expect(api.saveSheet.mock.calls[1][0]).toMatchObject({ code: "8.2" });
    expect(result.current.status).toBe("saved");
    expect(result.current.error).toBeNull();
  });

  it("sends pending edits when the editor closes", async () => {
    const { api, result, unmount } = await mount();
    act(() => result.current.patchItem(10, { points: 2 }));
    unmount();
    await settle();
    expect(api.saveItem).toHaveBeenCalledTimes(1);
  });
});

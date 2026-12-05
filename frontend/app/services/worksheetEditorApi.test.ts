import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import {
  EditorRequestError,
  POINT_LOSS_ERROR,
  useWorksheetEditorApi,
} from "./worksheetEditorApi";

const fetchMock = vi.fn();
vi.mock("~/lib/authFetch", () => ({
  useAuthenticatedFetch: () => fetchMock,
}));

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function api() {
  return renderHook(() => useWorksheetEditorApi()).result.current;
}

beforeEach(() => {
  fetchMock.mockReset();
});

describe("review queue API", () => {
  it("reads the worksheet's queue", async () => {
    const queue = {
      worksheetId: 4,
      code: "7.1",
      languageCode: "he",
      groups: [],
    };
    fetchMock.mockResolvedValue(json(200, { success: true, data: queue }));
    await expect(api().reviewQueue(4)).resolves.toEqual(queue);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/admin/worksheets/4/review",
      expect.anything(),
    );
  });

  it("posts verdicts for one item", async () => {
    fetchMock.mockResolvedValue(
      json(200, { success: true, data: { graded: 1, promoted: false } }),
    );
    await expect(
      api().applyReview(9, [
        { userId: "s1", verdict: "partial", points: 0.5, feedback: "Close" },
      ]),
    ).resolves.toEqual({ graded: 1, promoted: false });
    const [path, init] = fetchMock.mock.calls[0];
    expect(path).toBe("/api/admin/worksheets/items/9/review");
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body)).toEqual({
      confirmPointLoss: false,
      verdicts: [
        { userId: "s1", verdict: "partial", points: 0.5, feedback: "Close" },
      ],
    });
  });

  it("sends the point-loss confirmation and parses a 409", async () => {
    fetchMock.mockResolvedValueOnce(
      json(409, {
        success: false,
        error: POINT_LOSS_ERROR,
        data: [{ userId: "s2", before: 1, after: 0 }],
      }),
    );
    const failure = await api()
      .applyReview(9, [{ userId: "s1", verdict: "accept", promote: true }])
      .catch((err: unknown) => err);
    expect(failure).toBeInstanceOf(EditorRequestError);
    expect((failure as EditorRequestError).pointLoss).toEqual([
      { userId: "s2", before: 1, after: 0 },
    ]);

    fetchMock.mockResolvedValueOnce(
      json(200, { success: true, data: { graded: 2, promoted: true } }),
    );
    await api().applyReview(
      9,
      [{ userId: "s1", verdict: "accept", promote: true }],
      true,
    );
    expect(JSON.parse(fetchMock.mock.calls[1][1].body).confirmPointLoss).toBe(
      true,
    );
  });
});

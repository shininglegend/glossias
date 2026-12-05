import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  EditorRequestError,
  POINT_LOSS_ERROR,
  type ReviewQueue as Queue,
} from "~/services/worksheetEditorApi";
import ReviewQueue from "./ReviewQueue";

const api = {
  reviewQueue: vi.fn(),
  applyReview: vi.fn(),
};

vi.mock("~/services/worksheetEditorApi", async (importActual) => ({
  ...(await importActual<typeof import("~/services/worksheetEditorApi")>()),
  useWorksheetEditorApi: () => api,
}));

function queue(partial: Partial<Queue> = {}): Queue {
  return {
    worksheetId: 4,
    code: "7.1",
    title: "Ruth",
    languageCode: "he",
    groups: [
      {
        itemId: 9,
        position: 2,
        type: "response",
        points: 2,
        grading: "auto_then_ai",
        config: {},
        answerKey: { accepted: ["שָׁלוֹם"] },
        answers: [
          {
            userId: "user_a",
            value: { text: "שלום לך" },
            state: "pending_teacher",
            feedback: "Close, but adds a word.",
            aiConfidence: 0.4,
            updatedAt: "2026-12-01T00:00:00Z",
          },
        ],
      },
    ],
    ...partial,
  };
}

function mount() {
  return render(
    <MemoryRouter>
      <ReviewQueue worksheetId={4} />
    </MemoryRouter>,
  );
}

beforeEach(() => {
  api.reviewQueue.mockReset();
  api.applyReview.mockReset();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("ReviewQueue", () => {
  it("shows the empty state", async () => {
    api.reviewQueue.mockResolvedValue(queue({ groups: [] }));
    mount();
    expect(
      await screen.findByText(/Nothing is waiting for review/),
    ).toBeInTheDocument();
  });

  it("shows a load error with a retry", async () => {
    api.reviewQueue
      .mockRejectedValueOnce(new Error("forbidden"))
      .mockResolvedValueOnce(queue({ groups: [] }));
    mount();
    expect(await screen.findByText("forbidden")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(
      await screen.findByText(/Nothing is waiting for review/),
    ).toBeInTheDocument();
  });

  it("shows the answer right to left with the AI's verdict", async () => {
    api.reviewQueue.mockResolvedValue(queue());
    mount();
    const text = await screen.findByText("שלום לך");
    const box = text.closest("[dir]");
    expect(box).toHaveAttribute("dir", "rtl");
    expect(box).toHaveAttribute("lang", "he");
    expect(screen.getByText(/40% confident/)).toBeInTheDocument();
    expect(screen.getByText(/adds a word/)).toBeInTheDocument();
    expect(screen.getByText("Student 1")).toBeInTheDocument();
  });

  it("submits a partial verdict with feedback and reloads", async () => {
    api.reviewQueue
      .mockResolvedValueOnce(queue())
      .mockResolvedValueOnce(queue({ groups: [] }));
    api.applyReview.mockResolvedValue({ graded: 1, promoted: false });
    mount();
    await screen.findByText("שלום לך");
    fireEvent.change(screen.getByLabelText("Feedback to the student"), {
      target: { value: "Drop the extra word." },
    });
    const partial = screen.getByRole("button", { name: "Partial" });
    expect(partial).toBeDisabled();
    fireEvent.change(screen.getByLabelText("Points"), {
      target: { value: "1.5" },
    });
    fireEvent.click(partial);
    await waitFor(() =>
      expect(api.applyReview).toHaveBeenCalledWith(
        9,
        [
          {
            userId: "user_a",
            verdict: "partial",
            points: 1.5,
            feedback: "Drop the extra word.",
            promote: undefined,
          },
        ],
        false,
      ),
    );
    expect(await screen.findByText("Grade saved.")).toBeInTheDocument();
    expect(api.reviewQueue).toHaveBeenCalledTimes(2);
  });

  it("asks before a promote that lowers points, then confirms", async () => {
    api.reviewQueue.mockResolvedValue(queue());
    api.applyReview
      .mockRejectedValueOnce(
        new EditorRequestError(409, POINT_LOSS_ERROR, [
          { userId: "user_b", before: 2, after: 0 },
        ]),
      )
      .mockResolvedValueOnce({ graded: 3, promoted: true });
    const confirm = vi.fn(() => true);
    vi.stubGlobal("confirm", confirm);
    mount();
    await screen.findByText("שלום לך");
    fireEvent.click(screen.getByLabelText(/Add as accepted answer/));
    fireEvent.click(screen.getByRole("button", { name: "Accept" }));
    await waitFor(() => expect(api.applyReview).toHaveBeenCalledTimes(2));
    expect(confirm).toHaveBeenCalledWith(
      expect.stringContaining("This change lowers 1 student's points."),
    );
    const verdict = {
      userId: "user_a",
      verdict: "accept",
      feedback: undefined,
      points: undefined,
      promote: true,
    };
    expect(api.applyReview.mock.calls[0]).toEqual([9, [verdict], false]);
    expect(api.applyReview.mock.calls[1]).toEqual([9, [verdict], true]);
    expect(
      await screen.findByText(/Added to the accepted answers/),
    ).toBeInTheDocument();
  });

  it("keeps the answer when the teacher declines the point loss", async () => {
    api.reviewQueue.mockResolvedValue(queue());
    api.applyReview.mockRejectedValue(
      new EditorRequestError(409, POINT_LOSS_ERROR, [
        { userId: "user_b", before: 2, after: 0 },
      ]),
    );
    vi.stubGlobal(
      "confirm",
      vi.fn(() => false),
    );
    mount();
    await screen.findByText("שלום לך");
    fireEvent.click(screen.getByRole("button", { name: "Reject" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      POINT_LOSS_ERROR,
    );
    expect(api.applyReview).toHaveBeenCalledTimes(1);
    expect(screen.getByText("שלום לך")).toBeInTheDocument();
  });
});

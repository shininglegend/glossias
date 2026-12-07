import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";

import AdminWorksheets from "./admin.worksheets";

const api = {
  list: vi.fn(async () => ({ worksheets: [] })),
  create: vi.fn(async () => ({ id: 9 })),
  fromTemplate: vi.fn(),
  copySet: vi.fn(),
  copySheet: vi.fn(async () => ({ id: 12 })),
};

vi.mock("~/services/worksheetEditorApi", () => ({
  useWorksheetEditorApi: () => api,
}));

vi.mock("~/components/ui/CourseSelector", () => ({
  default: ({ onChange }: { onChange: (id: number) => void }) => (
    <>
      <button type="button" onClick={() => onChange(2)}>
        pick course
      </button>
      <button type="button" onClick={() => onChange(3)}>
        pick course 3
      </button>
    </>
  ),
}));

describe("worksheet list", () => {
  function renderList() {
    render(
      <MemoryRouter>
        <AdminWorksheets />
      </MemoryRouter>,
    );
    fireEvent.click(screen.getAllByText("pick course")[0]);
    fireEvent.change(screen.getByLabelText("Code"), {
      target: { value: "1.1" },
    });
  }

  it("asks for a language in an empty course and creates in it", async () => {
    renderList();
    expect(
      await screen.findByText(/This course has no worksheets yet/),
    ).toBeInTheDocument();
    expect(screen.getByLabelText("Language")).toHaveValue("");
    expect(
      screen.getByRole("button", { name: "New from template" }),
    ).toBeDisabled();
    expect(
      screen.getByRole("button", { name: "New worksheet" }),
    ).toBeDisabled();

    fireEvent.change(screen.getByLabelText("Language"), {
      target: { value: "grc" },
    });
    expect(
      screen.getByRole("button", { name: "New from template" }),
    ).toBeEnabled();
    fireEvent.click(screen.getByRole("button", { name: "New worksheet" }));
    await waitFor(() =>
      expect(api.create).toHaveBeenCalledWith(2, "1.1", "", "grc"),
    );

    api.create.mockRejectedValueOnce(new Error("invalid: code"));
    fireEvent.click(screen.getByRole("button", { name: "New worksheet" }));
    expect(await screen.findByText("invalid: code")).toBeInTheDocument();
    expect(api.list).toHaveBeenCalledTimes(1);
  });

  it("defaults the template language to the course's worksheets", async () => {
    api.list.mockResolvedValueOnce({
      worksheets: [
        {
          id: 5,
          courseId: 2,
          code: "1.1",
          week: 1,
          part: 1,
          languageCode: "grc",
          status: "draft",
          version: 1,
          settings: {},
        },
      ],
    } as never);
    api.fromTemplate.mockResolvedValueOnce({ worksheet: { id: 12 } } as never);
    renderList();
    await waitFor(() =>
      expect(screen.getByLabelText("Language")).toHaveValue("grc"),
    );
    expect(
      screen.getByText("Matches this course's other worksheets."),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "New from template" }));
    await waitFor(() =>
      expect(api.fromTemplate).toHaveBeenCalledWith(
        2,
        "weekly-a",
        "1.1",
        "",
        "grc",
        { story: "", chapter: "", cards: "", lecture: "" },
      ),
    );
  });

  it("ignores a late list from the course picked before", async () => {
    let answerFirst: (page: unknown) => void = () => {};
    api.list.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          answerFirst = resolve as (page: unknown) => void;
        }) as never,
    );
    renderList();
    fireEvent.click(screen.getAllByText("pick course 3")[0]);
    expect(
      await screen.findByText(/This course has no worksheets yet/),
    ).toBeInTheDocument();
    answerFirst({
      worksheets: [{ id: 5, courseId: 2, code: "1.1", languageCode: "grc" }],
    });
    await new Promise((resolve) => setTimeout(resolve, 0));
    expect(screen.getByLabelText("Language")).toHaveValue("");
    expect(screen.queryByText("Review answers")).not.toBeInTheDocument();
  });

  it("copies an existing worksheet under a new code and title", async () => {
    api.list.mockResolvedValueOnce({
      worksheets: [
        {
          id: 5,
          courseId: 2,
          code: "1.1",
          title: "Week 1",
          languageCode: "he",
        },
      ],
    } as never);
    renderList();
    await screen.findByRole("option", { name: "1.1 Week 1" });
    const button = screen.getByRole("button", {
      name: "New from existing worksheet",
    });
    expect(button).toBeDisabled();

    fireEvent.change(screen.getByLabelText("Copy from an existing worksheet"), {
      target: { value: "5" },
    });
    fireEvent.change(screen.getByLabelText("Code"), {
      target: { value: "2.1" },
    });
    fireEvent.change(screen.getByLabelText("Title"), {
      target: { value: "Week 2" },
    });
    expect(button).toBeEnabled();
    fireEvent.click(button);
    await waitFor(() =>
      expect(api.copySheet).toHaveBeenCalledWith(5, "2.1", 2, "Week 2"),
    );

    api.copySheet.mockRejectedValueOnce(new Error("code already used"));
    fireEvent.click(button);
    expect(await screen.findByText("code already used")).toBeInTheDocument();
  });
});

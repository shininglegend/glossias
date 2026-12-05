import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";

import AdminWorksheets from "./admin.worksheets";

const api = {
  list: vi.fn(async () => ({ worksheets: [] })),
  create: vi.fn(async () => ({ id: 9 })),
  fromTemplate: vi.fn(),
  copySet: vi.fn(),
};

vi.mock("~/services/worksheetEditorApi", () => ({
  useWorksheetEditorApi: () => api,
}));

vi.mock("~/components/ui/CourseSelector", () => ({
  default: ({ onChange }: { onChange: (id: number) => void }) => (
    <button type="button" onClick={() => onChange(2)}>
      pick course
    </button>
  ),
}));

describe("worksheet list", () => {
  it("creates a worksheet in the chosen language and shows errors", async () => {
    render(
      <MemoryRouter>
        <AdminWorksheets />
      </MemoryRouter>,
    );
    fireEvent.click(screen.getAllByText("pick course")[0]);
    fireEvent.change(screen.getByLabelText("Code"), {
      target: { value: "1.1" },
    });
    fireEvent.change(screen.getByLabelText("Language"), {
      target: { value: "grc" },
    });
    expect(
      screen.getByRole("button", { name: "New from template" }),
    ).toBeDisabled();
    fireEvent.click(screen.getByRole("button", { name: "New worksheet" }));
    await waitFor(() =>
      expect(api.create).toHaveBeenCalledWith(2, "1.1", "", "grc"),
    );

    api.create.mockRejectedValueOnce(new Error("invalid: code"));
    fireEvent.click(screen.getByRole("button", { name: "New worksheet" }));
    expect(await screen.findByText("invalid: code")).toBeInTheDocument();
    expect(api.list).toHaveBeenCalledTimes(1);
  });
});

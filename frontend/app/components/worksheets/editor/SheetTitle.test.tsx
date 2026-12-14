import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { EditorSheet } from "~/lib/worksheets/editor";
import { SheetTitle, parseCode } from "./SheetTitle";

const sheet: EditorSheet = {
  id: 1,
  courseId: 3,
  code: "7.1",
  week: 7,
  part: 1,
  title: "Story01a",
  languageCode: "he",
  status: "draft",
  version: 1,
  settings: {},
};

function setup(taken = false) {
  const onRename = vi.fn();
  const codeTaken = vi.fn(async () => taken);
  render(
    <SheetTitle
      sheet={sheet}
      editable
      codeTaken={codeTaken}
      onRename={onRename}
    />,
  );
  fireEvent.click(screen.getByRole("button", { name: "Rename 7.1 Story01a" }));
  return { onRename, codeTaken };
}

describe("parseCode", () => {
  it("accepts week.part and refuses anything the backend would", () => {
    expect(parseCode("12.3")).toEqual({ week: 12, part: 3 });
    for (const bad of ["7", "7.", ".1", "07.1", "7.0", "7.1.2", "a.b"]) {
      expect(parseCode(bad)).toBeNull();
    }
  });
});

describe("SheetTitle", () => {
  it("is a plain heading when not editable", () => {
    render(
      <SheetTitle
        sheet={sheet}
        editable={false}
        codeTaken={vi.fn()}
        onRename={vi.fn()}
      />,
    );
    expect(screen.queryByRole("button")).toBeNull();
    expect(screen.getByRole("heading")).toHaveTextContent("7.1 Story01a");
  });

  it("renames the title without checking the code", async () => {
    const { onRename, codeTaken } = setup();
    fireEvent.change(screen.getByLabelText("Title"), {
      target: { value: " Story01b " },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(onRename).toHaveBeenCalled());
    expect(onRename).toHaveBeenCalledWith({ title: "Story01b" });
    expect(codeTaken).not.toHaveBeenCalled();
  });

  it("changes code, week and part together", async () => {
    const { onRename, codeTaken } = setup();
    fireEvent.change(screen.getByLabelText("Code"), {
      target: { value: "8.2" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(onRename).toHaveBeenCalled());
    expect(codeTaken).toHaveBeenCalledWith("8.2");
    expect(onRename).toHaveBeenCalledWith({ code: "8.2", week: 8, part: 2 });
  });

  it("refuses a malformed or taken code and stays open", async () => {
    const { onRename } = setup(true);
    const code = screen.getByLabelText("Code");
    fireEvent.change(code, { target: { value: "8" } });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("week.part");
    fireEvent.change(code, { target: { value: "8.2" } });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("already 8.2");
    expect(onRename).not.toHaveBeenCalled();
  });

  it("cancels with Escape", () => {
    const { onRename } = setup();
    fireEvent.change(screen.getByLabelText("Title"), {
      target: { value: "Other" },
    });
    fireEvent.keyDown(screen.getByLabelText("Title"), { key: "Escape" });
    expect(screen.queryByLabelText("Title")).toBeNull();
    expect(onRename).not.toHaveBeenCalled();
  });
});

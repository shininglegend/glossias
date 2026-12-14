import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import {
  studentItem,
  studentSheet,
} from "~/lib/worksheets/student/testFixtures";
import type { AnswerValue, StudentItem } from "~/types/worksheetStudent";
import { ItemCard } from "./ItemCard";

const doc = (text: string, ...blanks: string[]) => ({
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [
        { type: "text", text, lang: "target" },
        ...blanks.map((id) => ({ type: "blank", id })),
      ],
    },
  ],
});

function renderCard(item: StudentItem, value: AnswerValue) {
  const onCheck = vi.fn();
  const sheet = studentSheet({ items: [item], responses: [] });
  render(
    <ItemCard
      item={item}
      sheet={sheet}
      value={value}
      checking={false}
      passages={[]}
      onChange={() => undefined}
      onCheck={onCheck}
      renderChild={() => null}
    />,
  );
  return onCheck;
}

describe("ItemCard keyboard", () => {
  it("checks a one-line Hebrew answer on Enter, with Check on the right", () => {
    const item = studentItem({
      id: 7,
      config: { prompt: doc("מִי"), language: "target", size: "word" },
    });
    const onCheck = renderCard(item, { text: "שמע" });
    const check = screen.getByRole("button", { name: "Check" });
    expect(check.parentElement).toHaveAttribute("dir", "rtl");
    expect(check).toHaveAttribute("aria-keyshortcuts", "Enter");
    fireEvent.keyDown(screen.getByRole("textbox"), { key: "Enter" });
    expect(onCheck).toHaveBeenCalledWith(7);
  });

  it("walks through blanks before checking", () => {
    const item = studentItem({
      id: 8,
      type: "cloze",
      config: { prompt: doc("הָאִישׁ", "a", "b") },
    });
    const onCheck = renderCard(item, { blanks: { a: "x", b: "" } });
    const [first, second] = screen.getAllByRole("textbox");
    fireEvent.keyDown(first, { key: "Enter" });
    expect(second).toHaveFocus();
    expect(onCheck).not.toHaveBeenCalled();
    fireEvent.keyDown(second, { key: "Enter" });
    expect(onCheck).toHaveBeenCalledWith(8);
  });

  it("keeps Enter as a new line in a long answer; Ctrl+Enter checks", () => {
    const item = studentItem({
      id: 9,
      config: { prompt: doc("Why?"), language: "en", size: "paragraph" },
    });
    const onCheck = renderCard(item, { text: "Because" });
    const check = screen.getByRole("button", { name: "Check" });
    expect(check.parentElement).toHaveAttribute("dir", "ltr");
    const box = screen.getByRole("textbox");
    fireEvent.keyDown(box, { key: "Enter" });
    expect(onCheck).not.toHaveBeenCalled();
    fireEvent.keyDown(box, { key: "Enter", ctrlKey: true });
    expect(onCheck).toHaveBeenCalledWith(9);
  });

  it("says why Check waits for an answer", () => {
    const item = studentItem({
      id: 10,
      config: { prompt: doc("מִי"), language: "target" },
    });
    const onCheck = renderCard(item, {});
    const check = screen.getByRole("button", { name: "Check" });
    expect(check).toBeDisabled();
    expect(check).toHaveAccessibleDescription("Type an answer to check");
    fireEvent.keyDown(screen.getByRole("textbox"), { key: "Enter" });
    expect(onCheck).not.toHaveBeenCalled();
  });
});

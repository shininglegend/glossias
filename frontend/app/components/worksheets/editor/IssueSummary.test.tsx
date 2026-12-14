import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { EditorItem } from "~/lib/worksheets/editor";
import { IssueSummary, outlineNumbers } from "./IssueSummary";

function item(id: number, position: number, parentId?: number): EditorItem {
  return {
    id,
    position,
    parentId,
    type: "response",
    points: 1,
    grading: "auto",
    config: { prompt: { type: "text", text: `Item ${id}` } },
    answerKey: null,
  } as EditorItem;
}

const items = [item(10, 2), item(11, 1, 10), item(12, 1)];

describe("IssueSummary", () => {
  it("numbers items as the outline does", () => {
    expect(outlineNumbers(items)).toEqual(
      new Map([
        [12, "1"],
        [10, "2"],
        [11, "2.1"],
      ]),
    );
  });

  it("lists each issue with its item and opens it", () => {
    const onItem = vi.fn();
    const onSheet = vi.fn();
    render(
      <IssueSummary
        errors={[
          {
            code: "missing_key",
            itemId: 11,
            message: "auto-graded item has no answer key",
          },
        ]}
        warnings={[
          {
            code: "points",
            message: "point total differs from the expected total",
          },
        ]}
        items={items}
        onItem={onItem}
        onSheet={onSheet}
      />,
    );
    expect(screen.queryByRole("list", { name: "Issues" })).toBeNull();
    fireEvent.click(
      screen.getByRole("button", { name: /1 error · ⚠ 1 warning/ }),
    );
    fireEvent.click(screen.getByRole("button", { name: /2\.1\. Item 11/ }));
    expect(onItem).toHaveBeenCalledWith(11);
    fireEvent.click(screen.getByRole("button", { name: /Worksheet settings/ }));
    expect(onSheet).toHaveBeenCalled();
  });
});

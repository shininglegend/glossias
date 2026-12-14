import { describe, expect, it } from "vitest";

import {
  checklistFor,
  issueSlot,
  itemTitle,
  editorChecklist,
  editorCommand,
  moveItem,
  pointTotal,
} from "./editor";

describe("editor checklist", () => {
  it("adds the server-only issues from the last server checklist", () => {
    const items = [
      {
        id: 4,
        position: 1,
        type: "select" as const,
        grading: "auto",
        points: 1,
        config: {},
        answerKey: { targets: [{ units: [1], text: "x" }] },
      },
    ];
    const list = editorChecklist({}, items, {
      errors: [
        {
          code: "select_anchor",
          itemId: 4,
          message: "select key no longer matches the passage",
        },
        {
          code: "missing_media",
          itemId: 99,
          message: "media reference has no file or link",
        },
        { code: "missing_key", itemId: 4, message: "stale" },
      ],
      warnings: [],
    });
    // The deleted item's issue and the locally computed code are dropped.
    expect(list.errors.map((issue) => issue.code)).toEqual(["select_anchor"]);
  });

  it("blocks a missing key and an empty group, and warns on the point total", () => {
    const list = checklistFor({ expectedPoints: 9 }, [
      {
        id: 1,
        position: 1,
        type: "response",
        grading: "auto",
        points: 1,
        config: { language: "en" },
      },
      {
        id: 2,
        position: 2,
        type: "group",
        grading: "none",
        points: 0,
        config: {},
      },
      {
        id: 3,
        position: 3,
        type: "grid",
        grading: "auto",
        points: 1,
        config: { chart_ref: { chart_key: "07-paal-qatal", rows: ["r1"] } },
      },
    ]);
    expect(list.errors.map((issue) => issue.code)).toEqual([
      "missing_key",
      "empty_group",
    ]);
    expect(list.warnings.map((issue) => issue.code)).toEqual(["points_differ"]);
    expect(
      pointTotal([
        {
          id: 1,
          position: 1,
          type: "response",
          grading: "auto",
          points: 1,
          config: {},
        },
        {
          id: 2,
          position: 2,
          type: "group",
          grading: "none",
          points: 5,
          config: {},
        },
      ]),
    ).toBe(1);
  });
});

describe("item labels", () => {
  const base = { points: 1, grading: "auto", config: {} };
  it("titles a task by its checkbox labels and cuts long text", () => {
    const task = {
      ...base,
      id: 1,
      position: 1,
      type: "task" as const,
      config: {
        checks: [
          { label: { type: "doc", content: [{ text: "Watch 01c Teaching" }] } },
        ],
      },
    };
    expect(itemTitle(task)).toBe("Watch 01c Teaching");
    expect(itemTitle(task, 5)).toBe("Watch…");
    expect(itemTitle({ ...task, config: {} })).toBe("");
    const linked = {
      ...task,
      config: {
        checks: [
          {
            label: {
              type: "doc",
              content: [
                {
                  type: "paragraph",
                  content: [
                    { type: "text", text: "Watch" },
                    { type: "link", name: "01c Teaching", target: "media" },
                  ],
                },
              ],
            },
          },
        ],
      },
    };
    expect(itemTitle(linked)).toBe("Watch 01c Teaching");
  });

  it("names a review flag on the item it applies to", () => {
    const list = checklistFor({}, [
      {
        ...base,
        id: 5,
        position: 1,
        type: "task" as const,
        grading: "completion",
        reviewFlags: ["media_missing"],
      },
    ]);
    expect(list.warnings).toEqual([
      {
        code: "review_flag",
        itemId: 5,
        flag: "media_missing",
        message: "unresolved flag: media missing",
      },
    ]);
  });
});

describe("issue slots", () => {
  it("places each issue next to the field it affects", () => {
    const at = (code: string, flag?: string) =>
      issueSlot({ code, flag, message: "" });
    expect(at("missing_key")).toBe("key");
    expect(at("review_flag", "needs_key")).toBe("key");
    expect(at("review_flag", "media_missing")).toBe("media");
    expect(at("review_flag", "low_confidence")).toBe("top");
    expect(at("picture_facts")).toBe("picture");
    expect(at("mixed_script")).toBe("prompt");
    expect(at("points_differ")).toBe("points");
    expect(at("something_new")).toBe("top");
  });
});

describe("editor shortcuts", () => {
  const plain = { metaKey: false, ctrlKey: false, altKey: false, target: null };

  it("opens insert on slash and ignores keys typed in a field", () => {
    expect(editorCommand({ ...plain, key: "/" })).toBe("insert");
    const input = { tagName: "INPUT" } as unknown as EventTarget;
    expect(editorCommand({ ...plain, key: "/", target: input })).toBeNull();
    expect(editorCommand({ ...plain, key: "d", ctrlKey: true })).toBe(
      "duplicate",
    );
    expect(editorCommand({ ...plain, key: "z", metaKey: true })).toBe("undo");
    expect(
      editorCommand({ ...plain, key: "z", metaKey: true, shiftKey: true }),
    ).toBe("redo");
    expect(editorCommand({ ...plain, key: "y", ctrlKey: true })).toBe("redo");
    expect(
      editorCommand({ ...plain, key: "z", metaKey: true, target: input }),
    ).toBeNull();
    expect(editorCommand({ ...plain, key: "ArrowUp", altKey: true })).toBe(
      "up",
    );
    const outline = {
      tagName: "BUTTON",
      dataset: { outlineItem: "1" },
    } as unknown as EventTarget;
    expect(editorCommand({ ...plain, key: "Enter", target: outline })).toBe(
      "same",
    );
  });

  it("moves an item within its siblings", () => {
    expect(moveItem([1, 2, 3], 2, -1)).toEqual([2, 1, 3]);
    expect(moveItem([1, 2, 3], 1, -1)).toBeNull();
  });
});

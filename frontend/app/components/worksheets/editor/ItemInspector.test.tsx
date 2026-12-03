import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type { EditorItem, EditorSheet } from "~/lib/worksheets/editor";
import { ItemInspector } from "./ItemInspector";

vi.mock("~/services/worksheetLibraryApi", () => ({
  useWorksheetLibraryApi: () => ({
    uploadFile: async () => ({
      id: 1,
      courseId: 3,
      name: "clip",
      kind: "audio",
      missing: false,
    }),
    createMedia: async () => ({
      id: 1,
      courseId: 3,
      name: "clip",
      kind: "link",
      missing: false,
    }),
  }),
}));

vi.mock("~/services/worksheetEditorApi", () => ({
  useWorksheetEditorApi: () => ({
    itemTemplates: async () => [{ id: -3, name: "Speed-read", body: "{}" }],
    tryAnswer: async () => ({ verdict: "exact match", points: 1 }),
    suggestAnswers: async () => ({ answers: ["bah"] }),
    saveItemTemplate: async () => ({ id: 8, name: "Mine", body: "{}" }),
  }),
}));

const sheet: EditorSheet = {
  id: 1,
  courseId: 3,
  code: "7.1",
  week: 7,
  part: 1,
  languageCode: "he",
  status: "draft",
  version: 1,
  settings: { graded_marks: [] },
};

const types = [
  "instruction",
  "task",
  "duration",
  "response",
  "cloze",
  "choice",
  "match",
  "grid",
  "select",
  "print",
  "group",
] as const;

describe("item inspector", () => {
  it.each(types)("renders a %s form", (type) => {
    const item: EditorItem = {
      id: 4,
      position: 1,
      type,
      points: 1,
      grading: type === "instruction" || type === "group" ? "none" : "auto",
      config:
        type === "choice"
          ? {
              prompt: { type: "text", text: "Pick" },
              options: [{ id: "a", content: { type: "text", text: "A" } }],
              multi: false,
            }
          : type === "task"
            ? {
                boxes: 1,
                checks: [
                  { id: "done", label: { type: "text", text: "Watch" } },
                ],
              }
            : { prompt: { type: "text", text: "Question" } },
      answerKey: type === "response" ? { accepted: ["מָצָאתָ"] } : {},
    };
    render(
      <ItemInspector
        item={item}
        sheet={sheet}
        onChange={() => undefined}
        onDelete={() => undefined}
      />,
    );
    expect(screen.getByDisplayValue(type)).toBeInTheDocument();
  });
});

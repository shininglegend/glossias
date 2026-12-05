import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { describe, expect, it, vi } from "vitest";

import type { EditorItem, EditorSheet } from "~/lib/worksheets/editor";
import { textDoc } from "~/lib/worksheets/itemForms";
import { validateItem } from "~/lib/worksheets/validate";
import { ItemInspector } from "./ItemInspector";

const library = {
  getLibrary: async () => ({
    media: [],
    missing: [],
    legend: [],
    worksheets: [],
    stories: [],
    passages: [
      {
        id: 5,
        courseId: 3,
        name: "Ruth 1",
        languageCode: "he",
        numbering: "digit",
        showVowels: true,
        showCantillation: false,
        lines: [{ label: "1", text: "וַיְהִי בִּימֵי", tokens: ["וַיְהִי", "בִּימֵי"] }],
      },
    ],
  }),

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
};

vi.mock("~/services/worksheetLibraryApi", () => ({
  useWorksheetLibraryApi: () => library,
}));

const editorApi = {
  itemTemplates: async () => [{ id: -3, name: "Speed-read", body: "{}" }],
  tryAnswer: async () => ({ verdict: "exact match", points: 1 }),
  suggestAnswers: async () => ({ answers: ["bah"] }),
  saveItemTemplate: async () => ({ id: 8, name: "Mine", body: "{}" }),
};

vi.mock("~/services/worksheetEditorApi", () => ({
  useWorksheetEditorApi: () => editorApi,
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

/** Renders the inspector over a live item, the way EditorShell does. */
function Harness({
  initial,
  onItem,
}: {
  initial: EditorItem;
  onItem: (item: EditorItem) => void;
}) {
  const [item, setItem] = useState(initial);
  return (
    <ItemInspector
      item={item}
      sheet={sheet}
      onChange={(patch) => {
        setItem((current) => {
          const next = { ...current, ...patch };
          onItem(next);
          return next;
        });
      }}
      onDelete={() => undefined}
    />
  );
}

function harness(initial: EditorItem) {
  let latest = initial;
  render(<Harness initial={initial} onItem={(item) => (latest = item)} />);
  return () => latest;
}

function typeInto(element: HTMLElement, steps: string[]) {
  for (const value of steps) fireEvent.change(element, { target: { value } });
}

const blankPrompt = {
  type: "doc",
  content: [
    {
      type: "paragraph",
      content: [{ type: "blank", id: "b", width: "medium" }],
    },
  ],
};

describe("item inspector answer keys", () => {
  it("lets a cloze answer contain spaces and keeps half-typed alternatives", () => {
    const latest = harness({
      id: 4,
      position: 1,
      type: "cloze",
      points: 1,
      grading: "auto",
      config: { prompt: blankPrompt },
      answerKey: {},
    });
    const field = screen.getByLabelText("Blank b 1");
    typeInto(field, ["שָׁלוֹם", "שָׁלוֹם ", "שָׁלוֹם ע"]);
    expect(field).toHaveValue("שָׁלוֹם ע");
    expect(latest().answerKey).toEqual({
      blanks: { b: { accepted: ["שָׁלוֹם ע"] } },
    });
    fireEvent.click(screen.getByRole("button", { name: "+ alternative" }));
    typeInto(screen.getByLabelText("Blank b 2"), ["a,"]);
    expect(screen.getByLabelText("Blank b 2")).toHaveValue("a,");
    expect(validateItem(latest())).toBeNull();
  });

  it("does not send an empty accepted answer", () => {
    const latest = harness({
      id: 4,
      position: 1,
      type: "response",
      points: 1,
      grading: "auto",
      config: { prompt: textDoc("Q"), language: "en", size: "sentence" },
      answerKey: { accepted: ["one"] },
    });
    fireEvent.click(screen.getByRole("button", { name: "+ alternative" }));
    expect(screen.getByLabelText("Accepted answer 2")).toHaveValue("");
    expect(latest().answerKey).toEqual({ accepted: ["one"] });
  });

  it("builds a match item: entries, headings and pairs", () => {
    const entry = (id: string) => ({ id, content: textDoc(id) });
    const latest = harness({
      id: 4,
      position: 1,
      type: "match",
      points: 1,
      grading: "auto",
      config: {
        columns: [
          { id: "left", label: textDoc(""), entries: [entry("left1")] },
          { id: "right", label: textDoc(""), entries: [entry("right1")] },
        ],
      },
      answerKey: {},
    });
    const addEntry = screen.getAllByRole("button", { name: "+ entry" });
    fireEvent.click(addEntry[0]);
    fireEvent.click(addEntry[1]);
    typeInto(screen.getByLabelText("Column 1 entry 2"), ["sun", "sun "]);
    expect(screen.getByLabelText("Column 1 entry 2")).toHaveValue("sun ");
    fireEvent.change(screen.getByLabelText("Match for column 1 entry 1"), {
      target: { value: "right1" },
    });
    fireEvent.change(screen.getByLabelText("Match for column 1 entry 2"), {
      target: { value: "right2" },
    });
    expect(latest().answerKey).toEqual({
      pairs: { left1: "right1", left2: "right2" },
    });
    expect(validateItem(latest())).toBeNull();
  });

  it("stores the text of every select target", async () => {
    const latest = harness({
      id: 4,
      position: 1,
      type: "select",
      points: 1,
      grading: "auto",
      config: { prompt: textDoc("Find the verb"), unit: "word" },
      answerKey: {},
    });
    await screen.findByRole("option", { name: "Ruth 1" });
    fireEvent.change(screen.getByLabelText("Passage"), {
      target: { value: "5" },
    });
    fireEvent.click(screen.getByRole("button", { name: "+ target" }));
    typeInto(screen.getByLabelText("Target 1 units"), ["0"]);
    expect(latest().answerKey).toEqual({
      targets: [{ label: "", units: [0], text: "וַיְהִי" }],
    });
    expect(latest().passageId).toBe(5);
    expect(validateItem(latest())).toBeNull();
  });

  it("adds choice options", () => {
    const choice = harness({
      id: 4,
      position: 1,
      type: "choice",
      points: 1,
      grading: "auto",
      config: {
        prompt: textDoc("Pick"),
        multi: false,
        options: [
          { id: "a", content: textDoc("A") },
          { id: "b", content: textDoc("B") },
        ],
      },
      answerKey: {},
    });
    fireEvent.click(screen.getByRole("button", { name: "+ option" }));
    expect(
      (choice().config.options as { id: string }[]).map((row) => row.id),
    ).toEqual(["a", "b", "c"]);
  });

  it("keeps task boxes equal to the number of checks", () => {
    const task = harness({
      id: 4,
      position: 1,
      type: "task",
      points: 1,
      grading: "completion",
      config: { boxes: 1, checks: [{ id: "done", label: textDoc("Watch") }] },
      answerKey: {},
    });
    fireEvent.click(screen.getByRole("button", { name: "+ checkbox" }));
    expect(task().config.boxes).toBe(2);
    expect((task().config.checks as unknown[]).length).toBe(2);
  });

  it("adds grid rows with blank cells", () => {
    const grid = harness({
      id: 4,
      position: 1,
      type: "grid",
      points: 1,
      grading: "auto",
      config: {
        language: "en",
        columns: [{ id: "c", label: textDoc("") }],
        rows: [{ id: "r", label: textDoc("") }],
        cells: { "r/c": { state: "blank" } },
      },
      answerKey: {},
    });
    fireEvent.click(screen.getByRole("button", { name: "+ row" }));
    expect(Object.keys(grid().config.cells as object)).toEqual(["r/c", "r1/c"]);
  });
});

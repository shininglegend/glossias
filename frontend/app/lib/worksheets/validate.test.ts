import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

import type { WorksheetItemType } from "~/types/worksheets.generated";

import { worksheetSchemas } from "./schemas.generated";
import {
  validateAnswerKey,
  validateConfig,
  validateItem,
  validateRichText,
} from "./validate";

const fixtureDir = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "../../../../schemas/worksheets/fixtures",
);

describe("worksheet item schemas", () => {
  const files = readdirSync(fixtureDir).filter((name) =>
    name.endsWith(".json"),
  );

  it("covers every item type", () => {
    const types = files
      .filter((name) => name !== "richtext.json")
      .map((name) => name.replace(/\.json$/, ""))
      .sort();
    expect(types).toEqual(
      [
        "choice",
        "cloze",
        "duration",
        "grid",
        "group",
        "instruction",
        "match",
        "print",
        "response",
        "section",
        "select",
        "task",
      ].sort(),
    );
  });

  for (const file of files) {
    it(file, () => {
      const raw = JSON.parse(
        readFileSync(path.join(fixtureDir, file), "utf8"),
      ) as {
        type?: WorksheetItemType;
        config?: unknown;
        answer_key?: unknown;
        document?: unknown;
        points?: number;
      };
      if (file === "richtext.json") {
        expect(validateRichText(raw.document)).toBeNull();
        return;
      }
      expect(validateConfig(raw.type!, raw.config)).toBeNull();
      expect(validateAnswerKey(raw.type!, raw.answer_key)).toBeNull();
      expect(
        validateItem({
          type: raw.type!,
          config: raw.config,
          answerKey: raw.answer_key,
          points: typeof raw.points === "number" ? raw.points : 0,
        }),
      ).toBeNull();
    });
  }

  it("rejects a response with no prompt", () => {
    expect(validateConfig("response", {})).not.toBeNull();
  });

  it("accepts a response that has no key yet", () => {
    expect(validateAnswerKey("response", null)).toBeNull();
  });

  it("matches the source schemas", () => {
    const dir = path.resolve(fixtureDir, "..");
    const source: Record<string, unknown> = {};
    for (const name of readdirSync(dir)) {
      if (!name.endsWith(".schema.json")) continue;
      const schema = JSON.parse(readFileSync(path.join(dir, name), "utf8")) as {
        $id: string;
      };
      source[schema.$id] = schema;
    }
    expect(worksheetSchemas).toEqual(source);
  });

  it("rejects at_least and a contradictory choice", () => {
    expect(
      validateAnswerKey("response", {
        accepted: ["a"],
        credit: "at_least",
        match_count: 1,
      }),
    ).not.toBeNull();
    expect(
      validateConfig("choice", {
        prompt: {
          type: "doc",
          content: [
            {
              type: "paragraph",
              content: [{ type: "text", text: "Q", lang: "en" }],
            },
          ],
        },
        select: "single",
        multi: true,
        options: [
          { id: "a", content: { type: "doc", content: [] } },
          { id: "b", content: { type: "doc", content: [] } },
        ],
      }),
    ).not.toBeNull();
  });

  it("rejects a set keyed as a single answer", () => {
    const prompt = {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [{ type: "text", text: "Q", lang: "en" }],
        },
      ],
    };
    expect(
      validateItem({
        type: "response",
        config: {
          prompt,
          language: "en",
          size: "word",
          answer_shape: "set",
          slots: 2,
        },
        answerKey: { accepted: ["a"] },
        points: 1,
      }),
    ).toBe("a set answer is keyed with targets");
  });

  it("rejects non-finite numbers and names the extra property", () => {
    const message = validateAnswerKey("response", {
      range: { min: Number.POSITIVE_INFINITY, max: 1 },
    });
    expect(message).not.toBeNull();
    const extra = validateConfig("response", {
      prompt: {
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [{ type: "text", text: "Q", lang: "en" }],
          },
        ],
      },
      language: "en",
      size: "word",
      colums: [],
    });
    expect(extra).toContain("colums");
  });

  it("rejects a lookahead grid pattern", () => {
    const label = {
      type: "doc",
      content: [
        {
          type: "paragraph",
          content: [{ type: "text", text: "c", lang: "en" }],
        },
      ],
    };
    expect(
      validateItem({
        type: "grid",
        points: 1,
        config: {
          columns: [{ id: "c", label }],
          rows: [{ id: "r", label }],
          cells: {
            "r/c": { input: "text", pattern: "(?=a)" },
          },
        },
        answerKey: { cells: { "r/c": { accepted: ["a"] } } },
      }),
    ).toContain("pattern");
  });
});

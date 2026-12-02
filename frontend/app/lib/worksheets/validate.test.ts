import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

import type { WorksheetItemType } from "~/types/worksheets.generated";

import {
  validateAnswerKey,
  validateConfig,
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
      };
      if (file === "richtext.json") {
        expect(validateRichText(raw.document)).toBeNull();
        return;
      }
      expect(validateConfig(raw.type!, raw.config)).toBeNull();
      expect(validateAnswerKey(raw.type!, raw.answer_key)).toBeNull();
    });
  }

  it("rejects a response with no prompt", () => {
    expect(validateConfig("response", {})).not.toBeNull();
  });

  it("accepts a response that has no key yet", () => {
    expect(validateAnswerKey("response", null)).toBeNull();
  });
});

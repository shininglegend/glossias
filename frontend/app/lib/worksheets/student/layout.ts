import type { StudentItem } from "~/types/worksheetStudent";
import { choiceConfig, promptOf, responseConfig, taskConfig } from "./config";
import { asDoc } from "./richText";

/** Prompts longer than this wrap badly at half width. */
const HALF_TEXT_LIMIT = 90;

function textLength(value: unknown): number {
  const doc = asDoc(value);
  if (!doc) return 0;
  let length = 0;
  for (const block of doc.content) {
    for (const node of block.content) {
      if (node.type === "text") length += node.text.length;
      else if (node.type === "speaker") length += node.name.length + 1;
      else if (node.type === "blank") length += 12;
    }
  }
  return length;
}

function hasMedia(value: unknown): boolean {
  const json = JSON.stringify(value ?? null);
  return json.includes('"type":"media"') || /"media_?id"/i.test(json);
}

/**
 * Whether an item fits in half the worksheet's width, so short answers can
 * sit two to a row: one-line blanks and responses, short choices, timers and
 * small checklists. Instructions, groups, charts, matching, pictures, media
 * and anything written at length take the full width.
 */
export function fitsHalfWidth(item: StudentItem): boolean {
  if (hasMedia(item.config)) return false;
  switch (item.type) {
    case "choice": {
      const config = choiceConfig(item.config);
      const options = config.options.reduce(
        (sum, option) => sum + textLength(option.content),
        0,
      );
      return textLength(config.prompt) <= HALF_TEXT_LIMIT && options <= 60;
    }
    case "cloze":
    case "duration":
      return textLength(promptOf(item.config)) <= HALF_TEXT_LIMIT;
    case "response": {
      const config = responseConfig(item.config);
      return (
        (config.size === "word" || config.size === "phrase") &&
        textLength(config.prompt) <= HALF_TEXT_LIMIT
      );
    }
    case "task": {
      const { checks } = taskConfig(item.config);
      return (
        checks.length <= 2 &&
        checks.every((check) => textLength(check.label) <= HALF_TEXT_LIMIT)
      );
    }
    default:
      return false;
  }
}

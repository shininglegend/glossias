import Ajv2020 from "ajv/dist/2020";
import type { ErrorObject } from "ajv";

import { worksheetSchemas } from "./schemas.generated";
import type { WorksheetItemType } from "~/types/worksheets.generated";

const ajv = new Ajv2020({
  allErrors: true,
  strict: true,
  strictRequired: false,
});

const richtextId =
  "https://glossias.local/schemas/worksheets/richtext.schema.json";
ajv.addSchema(worksheetSchemas[richtextId]);
for (const [id, schema] of Object.entries(worksheetSchemas)) {
  if (id !== richtextId) {
    ajv.addSchema(schema);
  }
}

function problems(schemaId: string, value: unknown): string | null {
  const validate = ajv.getSchema(schemaId);
  if (!validate) {
    return `unknown schema ${schemaId}`;
  }
  let plain: unknown;
  try {
    plain = JSON.parse(JSON.stringify(value));
  } catch {
    return "value is not JSON";
  }
  if (validate(plain)) {
    return null;
  }
  return (validate.errors ?? []).map(formatError).join("; ");
}

function formatError(error: ErrorObject): string {
  const where = error.instancePath || "/";
  const params = error.params as {
    additionalProperty?: string;
    missingProperty?: string;
  };
  let message = error.message ?? "is invalid";
  if (params.additionalProperty) {
    message += `: ${params.additionalProperty}`;
  }
  if (params.missingProperty) {
    message += `: ${params.missingProperty}`;
  }
  return `${where} ${message}`;
}

function schemaId(itemType: string, part: "config" | "answer_key"): string {
  return `https://glossias.local/schemas/worksheets/${itemType}.${part}.schema.json`;
}

// validateConfig checks an item config against that type's JSON Schema.
export function validateConfig(
  itemType: WorksheetItemType,
  config: unknown,
): string | null {
  return problems(schemaId(itemType, "config"), config);
}

// validateAnswerKey checks a key when one is present. A missing key is valid.
export function validateAnswerKey(
  itemType: WorksheetItemType,
  key: unknown,
): string | null {
  if (key === null || key === undefined) {
    return null;
  }
  return problems(schemaId(itemType, "answer_key"), key);
}

// validateRichText checks a rich-text document.
export function validateRichText(doc: unknown): string | null {
  return problems(richtextId, doc);
}

export interface ItemToValidate {
  type: WorksheetItemType;
  config: unknown;
  answerKey?: unknown;
  points?: number;
  parentId?: number | null;
}

// validateItem checks the config, the key, and that the two agree.
export function validateItem(item: ItemToValidate): string | null {
  const configError = validateConfig(item.type, item.config);
  if (configError) {
    return configError;
  }
  const keyError = validateAnswerKey(item.type, item.answerKey);
  if (keyError) {
    return keyError;
  }
  return crossCheck(item);
}

function crossCheck(item: ItemToValidate): string | null {
  const config = obj(item.config);
  const key = item.answerKey == null ? null : obj(item.answerKey);
  switch (item.type) {
    case "response":
      return crossResponse(config, key);
    case "cloze":
      return crossCloze(config, key);
    case "choice":
      return crossChoice(config, key);
    case "match":
      return crossMatch(config, key);
    case "grid":
      return crossGrid(config, key);
    case "select":
      return crossSelect(config, key);
    case "task":
      return crossTask(config);
    case "group":
      return crossGroup(config, item);
    default:
      return null;
  }
}

function crossResponse(
  config: Record<string, unknown>,
  key: Record<string, unknown> | null,
): string | null {
  if (!key) return null;
  const range = objOrNull(key.range);
  if (range) {
    if (num(range.min) > num(range.max)) return "range min is above max";
    if (config.language !== "number") return "a range requires language number";
  }
  const shape = config.answer_shape === "set" ? "set" : "single";
  const targets = Array.isArray(key.targets) ? key.targets : [];
  if (shape === "set") {
    return targets.length === 0 ? "a set answer is keyed with targets" : null;
  }
  return targets.length > 0
    ? "a single answer is keyed with accepted or range"
    : null;
}

function crossCloze(
  config: Record<string, unknown>,
  key: Record<string, unknown> | null,
): string | null {
  if (!key) return null;
  const ids = blankIDs(config.prompt);
  if (typeof ids === "string") return ids;
  const blanks = obj(key.blanks);
  if (ids.length !== Object.keys(blanks).length) {
    return "cloze blanks and answer key differ";
  }
  for (const id of ids) {
    if (!(id in blanks)) return `blank ${id} has no answer`;
  }
  return null;
}

function crossChoice(
  config: Record<string, unknown>,
  key: Record<string, unknown> | null,
): string | null {
  const ids = new Set<string>();
  for (const option of asArray(config.options).map(obj)) {
    const id = String(option.id ?? "");
    if (ids.has(id)) return `duplicate option id ${id}`;
    ids.add(id);
  }
  if (!key) return null;
  for (const id of asArray(key.correct)) {
    if (!ids.has(String(id))) return `correct id ${id} is not an option`;
  }
  return null;
}

function crossMatch(
  config: Record<string, unknown>,
  key: Record<string, unknown> | null,
): string | null {
  const ids = new Set<string>();
  for (const column of asArray(config.columns).map(obj)) {
    for (const entry of asArray(column.entries).map(obj)) {
      const id = String(entry.id ?? "");
      if (ids.has(id)) return `duplicate match id ${id}`;
      ids.add(id);
    }
  }
  if (!key) return null;
  for (const [left, right] of Object.entries(obj(key.pairs))) {
    if (!ids.has(left)) return `pair id ${left} is not an entry`;
    if (!ids.has(String(right))) return `pair id ${right} is not an entry`;
  }
  return null;
}

function crossGrid(
  config: Record<string, unknown>,
  key: Record<string, unknown> | null,
): string | null {
  if (config.chart_ref && typeof config.chart_ref === "object") {
    const keyed = key ? obj(key.cells) : {};
    if (Object.keys(keyed).length > 0) {
      return "a chart-backed grid keeps its key on the chart";
    }
    return null;
  }
  const cells = obj(config.cells);
  const keyed = key ? obj(key.cells) : {};
  for (const [id, raw] of Object.entries(cells)) {
    const cell = obj(raw);
    const patternError = sharedPattern(String(cell.pattern ?? ""));
    if (patternError) return patternError;
    if (cell.input !== "dropdown") continue;
    const options = new Set<string>();
    for (const option of asArray(cell.options).map(obj)) {
      const optionID = String(option.id ?? "");
      if (options.has(optionID)) return `duplicate option id ${optionID}`;
      options.add(optionID);
    }
    for (const accepted of asArray(obj(keyed[id]).accepted)) {
      if (!options.has(String(accepted))) {
        return `cell ${id} accepted ${accepted} is not an option`;
      }
    }
  }
  if (Object.keys(cells).length === 0 || !key) return null;
  for (const [id, raw] of Object.entries(cells)) {
    const state = obj(raw).state;
    if (state === "given" || state === "disabled") continue;
    if (!(id in keyed)) return `cell ${id} has no answer`;
  }
  for (const id of Object.keys(keyed)) {
    if (!(id in cells)) return `key cell ${id} is not in the grid`;
  }
  return null;
}

function crossSelect(
  config: Record<string, unknown>,
  key: Record<string, unknown> | null,
): string | null {
  if (!key) return null;
  const labels = new Set(
    asArray(config.labels).map((label) => String(obj(label).id ?? "")),
  );
  for (const target of asArray(key.targets).map(obj)) {
    const label = String(target.label ?? "");
    if (labels.size === 0) {
      if (label !== "") return `select label ${label} is not in the config`;
      continue;
    }
    if (!labels.has(label)) return `select label ${label} is not in the config`;
  }
  return null;
}

function crossTask(config: Record<string, unknown>): string | null {
  const boxes = num(config.boxes);
  const checks = asArray(config.checks).length;
  return boxes === checks ? null : "boxes must equal the number of checks";
}

function crossGroup(
  config: Record<string, unknown>,
  item: ItemToValidate,
): string | null {
  if (item.parentId != null) return "a group cannot be nested";
  if (config.scoring === "best_k" && !(num(item.points) > 0)) {
    return "best_k points";
  }
  return null;
}

function blankIDs(node: unknown): string[] | string {
  const ids: string[] = [];
  const seen = new Set<string>();
  const walk = (value: unknown): string | null => {
    if (Array.isArray(value)) {
      for (const child of value) {
        const err = walk(child);
        if (err) return err;
      }
      return null;
    }
    if (!value || typeof value !== "object") return null;
    const record = value as Record<string, unknown>;
    if (record.type === "blank") {
      const id = String(record.id ?? "");
      if (seen.has(id)) return `duplicate blank id ${id}`;
      seen.add(id);
      ids.push(id);
    }
    for (const child of Object.values(record)) {
      const err = walk(child);
      if (err) return err;
    }
    return null;
  };
  const err = walk(node);
  return err ?? ids;
}

// sharedPattern accepts only patterns that mean the same thing in RE2 and
// JavaScript: no lookaround, flags, named groups, or backreferences.
function sharedPattern(pattern: string): string | null {
  if (pattern === "") return null;
  for (let i = 0; i < pattern.length - 1; i++) {
    if (pattern[i] === "\\") {
      i++;
      continue;
    }
    if (
      pattern[i] === "(" &&
      pattern[i + 1] === "?" &&
      pattern[i + 2] !== ":"
    ) {
      return `pattern ${pattern} is not valid in both RE2 and JavaScript`;
    }
  }
  if (/\\[1-9]/.test(pattern)) {
    return `pattern ${pattern} is not valid in both RE2 and JavaScript`;
  }
  try {
    new RegExp(`^(?:${pattern})$`, "u");
  } catch {
    return `pattern ${pattern} is not a valid regular expression`;
  }
  return null;
}

function obj(value: unknown): Record<string, unknown> {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

function objOrNull(value: unknown): Record<string, unknown> | null {
  return value && typeof value === "object" ? obj(value) : null;
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : [];
}

function num(value: unknown): number {
  return typeof value === "number" ? value : 0;
}

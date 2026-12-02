import Ajv2020 from "ajv/dist/2020";
import type { ErrorObject } from "ajv";

import { worksheetSchemas } from "./schemas.generated";
import type { WorksheetItemType } from "~/types/worksheets.generated";

const ajv = new Ajv2020({ allErrors: true, strict: false });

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
  if (validate(value)) {
    return null;
  }
  return (validate.errors ?? []).map(formatError).join("; ");
}

function formatError(error: ErrorObject): string {
  const where = error.instancePath || "/";
  return `${where} ${error.message ?? "is invalid"}`;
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

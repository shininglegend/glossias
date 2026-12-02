// Regenerates the TypeScript types and the schema bundle from schemas/worksheets.
// The JSON Schemas in that directory are the source; these files are the copy
// the frontend validates with.
import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { compileFromFile } from "json-schema-to-typescript";

const here = path.dirname(fileURLToPath(import.meta.url));
const schemaDir = path.resolve(here, "../../schemas/worksheets");
const appDir = path.resolve(here, "../app");

const files = readdirSync(schemaDir)
  .filter((name) => name.endsWith(".schema.json"))
  .sort((a, b) => {
    if (a.startsWith("richtext")) return -1;
    if (b.startsWith("richtext")) return 1;
    return a.localeCompare(b);
  });

const registry = JSON.parse(readFileSync(path.join(schemaDir, "registry.json"), "utf8"));
const itemTypes = registry.types.map((type) => type.name);

const schemas = {};
for (const name of files) {
  const schema = JSON.parse(readFileSync(path.join(schemaDir, name), "utf8"));
  schemas[schema.$id] = schema;
}

const schemaModule = `// Generated from schemas/worksheets. Do not edit.
export const worksheetSchemas = ${JSON.stringify(schemas, null, 2)} as const;
`;
writeFileSync(path.join(appDir, "lib/worksheets/schemas.generated.ts"), schemaModule);

let types = `/* eslint-disable */
// Generated from schemas/worksheets. Do not edit.

export type WorksheetItemType = ${itemTypes.map((name) => JSON.stringify(name)).join(" | ")};

`;
for (const name of files) {
  const compiled = await compileFromFile(path.join(schemaDir, name), {
    bannerComment: "",
    additionalProperties: false,
    cwd: schemaDir,
  });
  const ns = name.replace(/\.schema\.json$/, "").replace(/(^|[._])([a-z])/g, (_, __, c) => c.toUpperCase());
  types += `export namespace ${ns} {\n${compiled.replace(/^export /gm, "export ")}}\n`;
}
writeFileSync(path.join(appDir, "types/worksheets.generated.ts"), types);
console.log(`wrote ${files.length} worksheet schemas`);

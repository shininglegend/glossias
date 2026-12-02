// Regenerates the TypeScript types and the schema bundle from schemas/worksheets.
// The JSON Schemas in that directory are the source; these files are the copy
// the frontend validates with.
import { execFileSync } from "node:child_process";
import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { compile } from "json-schema-to-typescript";

const here = path.dirname(fileURLToPath(import.meta.url));
const schemaDir = path.resolve(here, "../../schemas/worksheets");
const appDir = path.resolve(here, "../app");

const files = readdirSync(schemaDir)
  .filter((name) => name.endsWith(".schema.json"))
  .sort((a, b) => a.localeCompare(b, "en"));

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
const schemaPath = path.join(appDir, "lib/worksheets/schemas.generated.ts");
writeFileSync(schemaPath, schemaModule);

let types = `/* eslint-disable */
// Generated from schemas/worksheets. Do not edit.

export type WorksheetItemType = ${itemTypes.map((name) => JSON.stringify(name)).join(" | ")};

`;
for (const name of files) {
  const schema = structuredClone(schemas[pathToId(schemaDir, name)]);
  stripRequiredOnlyUnions(schema);
  const compiled = await compile(schema, name, {
    bannerComment: "",
    additionalProperties: false,
    cwd: schemaDir,
  });
  const ns = name.replace(/\.schema\.json$/, "").replace(/(^|[._])([a-z])/g, (_, __, c) => c.toUpperCase());
  types += `export namespace ${ns} {\n${compiled}}\n`;
}
const typesPath = path.join(appDir, "types/worksheets.generated.ts");
writeFileSync(typesPath, types);

const prettier = path.resolve(here, "../node_modules/.bin/prettier");
execFileSync(prettier, ["--write", schemaPath, typesPath], { stdio: "inherit" });
console.log(`wrote ${files.length} worksheet schemas`);

function pathToId(dir, name) {
  const schema = JSON.parse(readFileSync(path.join(dir, name), "utf8"));
  return schema.$id;
}

// json-schema-to-typescript turns a required-only anyOf into an index
// signature, which accepts typos. Those branches only enforce presence.
function stripRequiredOnlyUnions(node) {
  if (!node || typeof node !== "object") return;
  if (Array.isArray(node)) {
    for (const child of node) stripRequiredOnlyUnions(child);
    return;
  }
  for (const key of ["anyOf", "oneOf"]) {
    const branches = node[key];
    if (Array.isArray(branches) && branches.length > 0 && branches.every(isRequiredOnly)) {
      delete node[key];
    }
  }
  for (const child of Object.values(node)) stripRequiredOnlyUnions(child);
}

function isRequiredOnly(branch) {
  if (!branch || typeof branch !== "object" || Array.isArray(branch)) return false;
  const keys = Object.keys(branch);
  return keys.length > 0 && keys.every((key) => key === "required" || key === "description");
}

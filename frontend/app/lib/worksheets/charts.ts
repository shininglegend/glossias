// Hebrew paradigm charts. Column ids match src/pkg/worksheets/chart.go.
// Greek presets are W16; a custom shape holds any other column set.

export type RichText = {
  type: "doc";
  content: {
    type: "paragraph";
    content: { type: "text"; text: string; lang: "en" | "target" }[];
  }[];
};

export type CellState = "given" | "blank" | "disabled";

export interface ShapeColumn {
  id: string;
  label: string;
  lang: "en" | "target";
}

export interface ShapePreset {
  id: string;
  label: string;
  columns: ShapeColumn[];
}

export interface ChartVerb {
  lexeme: string;
  gloss?: string;
  root?: string;
  asterisk?: boolean;
}

export interface ChartColumn {
  id: string;
  label: RichText;
}

export interface ChartRow {
  id: string;
  lexeme?: string;
  gloss?: string;
  root?: string;
  state: "fill" | "given" | "not_applicable";
  given_col?: string;
  asterisk?: boolean;
}

export interface CellDef {
  state?: CellState;
  text?: string;
}

export interface ChartHint {
  id: string;
  rows?: string[];
  show?: "always" | "after_grading";
  body: RichText;
  link?: { chart_key: string; label?: string };
}

export interface ChartPanel {
  id: string;
  kind: "vowel_template" | "model" | "infinitive" | "custom";
  body: RichText;
}

export interface ChartDefinition {
  shape: string;
  columns: ChartColumn[];
  rows: ChartRow[];
  cells?: Record<string, CellDef>;
  panels?: ChartPanel[];
  hints?: ChartHint[];
}

export interface ChartKey {
  cells: Record<string, { accepted: string[] }>;
}

const qatal: ShapeColumn[] = [
  { id: "ani", label: "אני", lang: "target" },
  { id: "atah", label: "אתה", lang: "target" },
  { id: "at", label: "את", lang: "target" },
  { id: "hu", label: "הוא", lang: "target" },
  { id: "hi", label: "היא", lang: "target" },
  { id: "anachnu", label: "אנחנו", lang: "target" },
  { id: "atem", label: "אתם", lang: "target" },
  { id: "aten", label: "אתן", lang: "target" },
  { id: "hem-henah", label: "הם|הנה", lang: "target" },
];

const yiqtol: ShapeColumn[] = [
  { id: "ani", label: "אני", lang: "target" },
  { id: "atah", label: "אתה", lang: "target" },
  { id: "at", label: "את", lang: "target" },
  { id: "hu", label: "הוא", lang: "target" },
  { id: "hi", label: "היא", lang: "target" },
  { id: "anachnu", label: "אנחנו", lang: "target" },
  { id: "atem", label: "אתם", lang: "target" },
  { id: "aten-henah", label: "אתן|הנה", lang: "target" },
  { id: "hem", label: "הם", lang: "target" },
];

const qotel: ShapeColumn[] = [
  { id: "ms", label: "ms · הוא", lang: "target" },
  { id: "fs", label: "fs · היא", lang: "target" },
  { id: "mp", label: "mp · אתם/הם", lang: "target" },
  { id: "fp", label: "fp · אתן/הנה", lang: "target" },
];

const pronounIDs: Record<string, string> = {
  ani: "ani",
  אני: "ani",
  atah: "atah",
  אתה: "atah",
  at: "at",
  את: "at",
  hu: "hu",
  הוא: "hu",
  hi: "hi",
  היא: "hi",
  anachnu: "anachnu",
  אנחנו: "anachnu",
  atem: "atem",
  אתם: "atem",
  aten: "aten",
  אתן: "aten",
  "hem-henah": "hem-henah",
  "הם|הנה": "hem-henah",
  "הם/הנה": "hem-henah",
  "aten-henah": "aten-henah",
  "אתן|הנה": "aten-henah",
  "אתן/הנה": "aten-henah",
  hem: "hem",
  הם: "hem",
  ms: "ms",
  fs: "fs",
  mp: "mp",
  fp: "fp",
};

export function shapes(): ShapePreset[] {
  return [
    { id: "qatal", label: "Hebrew qatal", columns: qatal },
    { id: "yiqtol", label: "Hebrew yiqtol", columns: yiqtol },
    { id: "qotel", label: "Hebrew qotel", columns: qotel },
  ];
}

export function doc(text: string, lang: "en" | "target" = "en"): RichText {
  return {
    type: "doc",
    content: [{ type: "paragraph", content: [{ type: "text", text, lang }] }],
  };
}

export function cellID(rowID: string, colID: string): string {
  return `${rowID}/${colID}`;
}

export function plainText(value: RichText | undefined): string {
  return (value?.content ?? [])
    .flatMap((block) => block.content.map((inline) => inline.text))
    .join("");
}

export function cellState(
  def: ChartDefinition,
  row: ChartRow,
  colID: string,
): CellState {
  const override = def.cells?.[cellID(row.id, colID)]?.state;
  if (override === "given" || override === "blank" || override === "disabled") {
    return override;
  }
  if (row.state === "not_applicable") return "disabled";
  if (row.state === "given") return "given";
  if (row.state === "fill" && colID === row.given_col) return "given";
  return "blank";
}

export function verbsFromLines(text: string): ChartVerb[] {
  const verbs: ChartVerb[] = [];
  for (const line of text.split("\n")) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    const parts = trimmed.split(/[\t,]/).map((part) => part.trim());
    let lexeme = parts[0] ?? "";
    let asterisk = false;
    if (lexeme.endsWith("*")) {
      asterisk = true;
      lexeme = lexeme.slice(0, -1).trim();
    }
    if (!lexeme) continue;
    verbs.push({
      lexeme,
      gloss: parts[1] ?? "",
      root: parts[2] ?? "",
      asterisk,
    });
  }
  return verbs;
}

export function generateChart(
  shape: string,
  verbs: ChartVerb[],
): ChartDefinition {
  const preset = shapes().find((item) => item.id === shape);
  if (!preset) {
    throw new Error(`unknown chart shape ${shape}`);
  }
  if (verbs.length === 0) {
    throw new Error("a chart needs a verb");
  }
  const columns = preset.columns.map((col) => ({
    id: col.id,
    label: doc(col.label, col.lang),
  }));
  const rows: ChartRow[] = verbs.map((verb, index) => ({
    id: `r${index + 1}`,
    lexeme: verb.lexeme,
    gloss: verb.gloss || undefined,
    root: verb.root || undefined,
    state: "fill",
    given_col: columns[index % columns.length].id,
    asterisk: verb.asterisk || undefined,
  }));
  return { shape, columns, rows };
}

export function emptyKey(): ChartKey {
  return { cells: {} };
}

function isNA(value: string): boolean {
  switch (value.trim().toLowerCase()) {
    case "—":
    case "–":
    case "-":
    case "n/a":
    case "na":
    case "n.a.":
      return true;
    default:
      return false;
  }
}

function parseTable(table: string): string[][] {
  const text = table
    .replace(/^\uFEFF/, "")
    .replace(/\r\n/g, "\n")
    .replace(/\r/g, "\n");
  const delim = text.includes("\t") ? "\t" : ",";
  const grid = text
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .map((line) => line.split(delim).map((cell) => cell.trim()));
  if (grid.length < 2) {
    throw new Error("paste a header row and one verb");
  }
  return grid;
}

// chartFromTable reads a Word or Excel paste. The first row is headers.
// Given cells follow the same diagonal as generateChart; their pasted form
// is the text students see, and the other forms become the answer key.
export function chartFromTable(
  shape: string,
  table: string,
): { definition: ChartDefinition; answerKey: ChartKey } {
  const preset = shapes().find((item) => item.id === shape);
  const grid = parseTable(table);
  const headers = grid[0];
  const columns: ChartColumn[] = preset
    ? preset.columns.map((col) => ({
        id: col.id,
        label: doc(col.label, col.lang),
      }))
    : [];
  let lexemeCol = headers.findIndex((header) =>
    ["lexeme", "verb", "infinitive"].includes(header.toLowerCase()),
  );
  const glossCol = headers.findIndex((header) =>
    ["gloss", "english", "meaning"].includes(header.toLowerCase()),
  );
  const rootCol = headers.findIndex(
    (header) => header.toLowerCase() === "root",
  );
  const known = new Set(
    [lexemeCol, glossCol, rootCol].filter((index) => index >= 0),
  );
  let formCols = headers
    .map((_, index) => index)
    .filter((index) => !known.has(index));
  if (
    lexemeCol < 0 &&
    headers.length > 0 &&
    !matchHeader(headers[0], columns)
  ) {
    lexemeCol = 0;
    formCols = formCols.filter((index) => index !== 0);
  }
  if (!preset) {
    formCols.forEach((index, nth) => {
      const label = headers[index] || `c${nth + 1}`;
      const id = pronounIDs[label] ?? (idOK(label) ? label : `c${nth + 1}`);
      columns.push({
        id,
        label: doc(label, /[\u0590-\u05FF]/.test(label) ? "target" : "en"),
      });
    });
  }
  if (columns.length === 0) {
    throw new Error("the paste has no form columns");
  }
  const formIDs = new Map<number, string>();
  let matched = 0;
  for (const index of formCols) {
    const id = matchHeader(headers[index], columns);
    if (id) {
      formIDs.set(index, id);
      matched += 1;
    }
  }
  if (matched === 0 && formCols.length === columns.length) {
    formCols.forEach((index, nth) => formIDs.set(index, columns[nth].id));
  } else if (matched !== formCols.length) {
    throw new Error("a pasted column does not match the chart");
  }
  const definition: ChartDefinition = {
    shape: preset?.id ?? "custom",
    columns,
    rows: [],
    cells: {},
  };
  const answerKey = emptyKey();
  grid.slice(1).forEach((pasted, index) => {
    const row: ChartRow = {
      id: `r${index + 1}`,
      state: "fill",
      given_col: columns[index % columns.length].id,
    };
    if (lexemeCol >= 0) {
      const raw = pasted[lexemeCol] ?? "";
      if (raw.endsWith("*")) {
        row.asterisk = true;
        row.lexeme = raw.slice(0, -1).trim();
      } else if (raw) {
        row.lexeme = raw;
      }
    }
    if (glossCol >= 0 && pasted[glossCol]) row.gloss = pasted[glossCol];
    if (rootCol >= 0 && pasted[rootCol]) row.root = pasted[rootCol];
    definition.rows.push(row);
    for (const [pasteIndex, colID] of formIDs) {
      const value = pasted[pasteIndex] ?? "";
      if (!value) continue;
      const id = cellID(row.id, colID);
      if (isNA(value)) {
        definition.cells![id] = { state: "disabled" };
      } else if (colID === row.given_col) {
        definition.cells![id] = { state: "given", text: value };
      } else {
        answerKey.cells[id] = { accepted: [value] };
      }
    }
  });
  if (Object.keys(definition.cells ?? {}).length === 0) {
    delete definition.cells;
  }
  return { definition, answerKey };
}

function idOK(value: string): boolean {
  return /^[A-Za-z][A-Za-z0-9_-]*$/.test(value);
}

function matchHeader(header: string, columns: ChartColumn[]): string | null {
  const trimmed = header.trim();
  if (!trimmed) return null;
  const alias = pronounIDs[trimmed];
  if (
    alias &&
    (columns.length === 0 || columns.some((col) => col.id === alias))
  ) {
    return alias;
  }
  const found = columns.find(
    (col) =>
      col.id.toLowerCase() === trimmed.toLowerCase() ||
      plainText(col.label) === trimmed,
  );
  return found?.id ?? null;
}

// cycleCell walks a cell given → blank → disabled → given. Moving the given
// cell also moves its displayed form out of the answer key.
export function cycleCell(
  definition: ChartDefinition,
  answerKey: ChartKey,
  rowID: string,
  colID: string,
): { definition: ChartDefinition; answerKey: ChartKey } {
  const row = definition.rows.find((item) => item.id === rowID);
  if (!row) return { definition, answerKey };
  const order: CellState[] = ["given", "blank", "disabled"];
  const current = cellState(definition, row, colID);
  const next = order[(order.indexOf(current) + 1) % order.length];
  const cells = { ...(definition.cells ?? {}) };
  const id = cellID(rowID, colID);
  const key: ChartKey = { cells: { ...answerKey.cells } };
  let rows = definition.rows.map((item) => ({ ...item }));
  const cell = { ...(cells[id] ?? {}) };

  if (current === "given" && cell.text) {
    key.cells[id] = { accepted: [cell.text] };
    delete cell.text;
  }
  if (next === "given") {
    const accepted = key.cells[id]?.accepted[0];
    if (accepted) {
      cell.text = accepted;
      delete key.cells[id];
    }
    delete cell.state;
    if (row.state === "fill") {
      rows = rows.map((item) =>
        item.id === rowID ? { ...item, given_col: colID } : item,
      );
    } else {
      cell.state = "given";
    }
  } else if (next === "disabled") {
    cell.state = "disabled";
    if (row.given_col === colID) {
      rows = rows.map((item) =>
        item.id === rowID ? { ...item, given_col: undefined } : item,
      );
    }
  } else {
    delete cell.state;
    if (row.given_col === colID) {
      rows = rows.map((item) =>
        item.id === rowID ? { ...item, given_col: undefined } : item,
      );
    }
  }
  if (cell.state || cell.text) cells[id] = cell;
  else delete cells[id];
  return {
    definition: {
      ...definition,
      rows,
      cells: Object.keys(cells).length ? cells : undefined,
    },
    answerKey: key,
  };
}

export function upsertPanel(
  definition: ChartDefinition,
  kind: ChartPanel["kind"],
  text: string,
): ChartDefinition {
  const panels = (definition.panels ?? []).filter(
    (panel) => panel.kind !== kind,
  );
  if (text.trim()) {
    panels.push({ id: kind.replace(/_/g, "-"), kind, body: doc(text, "en") });
  }
  return { ...definition, panels: panels.length ? panels : undefined };
}

export function panelText(
  definition: ChartDefinition,
  kind: ChartPanel["kind"],
): string {
  const panel = definition.panels?.find((item) => item.kind === kind);
  return plainText(panel?.body);
}

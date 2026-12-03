import { plainText, blankIds } from "./richText";

const MARK_MESSAGES: Record<string, string> = {
  vowels: "Check your vowels.",
  dagesh: "Check the dagesh.",
  shin_sin_dots: "Check the shin or sin dot.",
  accents: "Check your accents.",
  breathings: "Check the breathings.",
  iota_subscript: "Check the iota subscript.",
  diaeresis: "Check the diaeresis.",
};

const REASON_MESSAGES: Record<string, string> = {
  too_many_selections: "Too many selections.",
  not_a_number: "Enter a number.",
};

export interface SlipPart {
  final_form_slip?: boolean;
  mark_slips?: string[];
  bad_format?: boolean;
}

/** Student-facing lines for one graded item. Duplicates across parts collapse. */
export function feedbackLines(
  parts: SlipPart[] | undefined,
  reason?: string,
): string[] {
  const lines: string[] = [];
  const seen = new Set<string>();
  const add = (line: string) => {
    if (!line || seen.has(line)) return;
    seen.add(line);
    lines.push(line);
  };
  if (reason && REASON_MESSAGES[reason]) add(REASON_MESSAGES[reason]);
  for (const part of parts ?? []) {
    if (part.final_form_slip) add("Check the final letter.");
    if (part.bad_format) add("That doesn't match the expected pattern.");
    for (const slip of part.mark_slips ?? []) add(MARK_MESSAGES[slip] ?? slip);
  }
  return lines;
}

export function verdictLabel(
  state: string | undefined,
  verdictSource?: string,
): string | null {
  if (verdictSource === "completion" && state === "correct") return "Done";
  if (verdictSource === "completion" && state === "incorrect")
    return "Not finished";
  switch (state) {
    case "correct":
      return "Correct";
    case "partial":
      return "Partly right";
    case "incorrect":
      return "Not quite";
    case "pending_ai":
    case "pending_teacher":
      return "Waiting for a grade";
    default:
      return null;
  }
}

function strings(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter(
    (item): item is string => typeof item === "string" && item.length > 0,
  );
}

function record(value: unknown): Record<string, unknown> | null {
  if (!value || typeof value !== "object" || Array.isArray(value)) return null;
  return value as Record<string, unknown>;
}

/**
 * Fully marked forms from a released key, in the order a student reads
 * the item. Rubrics stay with the teacher.
 */
export function keyLines(
  type: string,
  key: unknown,
  config: unknown,
): string[] {
  const body = record(key);
  if (!body) return [];
  switch (type) {
    case "response":
      return responseKey(body);
    case "cloze":
      return clozeKey(body, config);
    case "choice":
      return choiceKey(body, config);
    case "match":
      return matchKey(body, config);
    case "grid":
      return gridKey(body, config);
    case "select":
      return selectKey(body);
    default:
      return [];
  }
}

function responseKey(body: Record<string, unknown>): string[] {
  const lines: string[] = [];
  const accepted = strings(body.accepted);
  if (accepted.length > 0) lines.push(accepted.join(" · "));
  if (Array.isArray(body.targets)) {
    for (const target of body.targets) {
      const forms = strings(target);
      if (forms.length > 0) lines.push(forms[0]);
    }
  }
  const range = record(body.range);
  if (range && typeof range.min === "number" && typeof range.max === "number") {
    lines.push(
      range.min === range.max ? String(range.min) : `${range.min}–${range.max}`,
    );
  }
  if (typeof body.reference === "string" && body.reference.trim()) {
    lines.push(body.reference.trim());
  }
  return lines;
}

function clozeKey(body: Record<string, unknown>, config: unknown): string[] {
  const blanks = record(body.blanks);
  if (!blanks) return [];
  const prompt = record(config)?.prompt;
  const order = blankIds(prompt);
  const ids = order.length > 0 ? order : Object.keys(blanks);
  return ids
    .map((id) => strings(record(blanks[id])?.accepted).join(" · "))
    .filter(Boolean);
}

function choiceKey(body: Record<string, unknown>, config: unknown): string[] {
  const correct = new Set(strings(body.correct));
  const options = record(config)?.options;
  if (!Array.isArray(options)) return [...correct];
  const lines: string[] = [];
  for (const option of options) {
    const row = record(option);
    if (!row || typeof row.id !== "string" || !correct.has(row.id)) continue;
    const text = plainText(row.content);
    lines.push(text || row.id);
  }
  return lines;
}

function matchKey(body: Record<string, unknown>, config: unknown): string[] {
  const pairs = record(body.pairs);
  if (!pairs) return [];
  const labels = new Map<string, string>();
  const columns = record(config)?.columns;
  if (Array.isArray(columns)) {
    for (const column of columns) {
      const entries = record(column)?.entries;
      if (!Array.isArray(entries)) continue;
      for (const entry of entries) {
        const row = record(entry);
        if (!row || typeof row.id !== "string") continue;
        labels.set(row.id, plainText(row.content) || row.id);
      }
    }
  }
  return Object.entries(pairs)
    .filter((entry): entry is [string, string] => typeof entry[1] === "string")
    .map(
      ([from, to]) => `${labels.get(from) ?? from} → ${labels.get(to) ?? to}`,
    );
}

function gridKey(body: Record<string, unknown>, config: unknown): string[] {
  const cells = record(body.cells);
  if (!cells) return [];
  const optionText = new Map<string, string>();
  const configCells = record(record(config)?.cells);
  if (configCells) {
    for (const cell of Object.values(configCells)) {
      const options = record(cell)?.options;
      if (!Array.isArray(options)) continue;
      for (const option of options) {
        const row = record(option);
        if (!row || typeof row.id !== "string") continue;
        optionText.set(row.id, plainText(row.text) || row.id);
      }
    }
  }
  return Object.values(cells)
    .map((cell) =>
      strings(record(cell)?.accepted)
        .map((answer) => optionText.get(answer) ?? answer)
        .join(" · "),
    )
    .filter(Boolean);
}

function selectKey(body: Record<string, unknown>): string[] {
  if (!Array.isArray(body.targets)) return [];
  return body.targets
    .map((target) => {
      const text = record(target)?.text;
      return typeof text === "string" ? text : "";
    })
    .filter(Boolean);
}

import { asDoc, type RichDoc } from "./richText";

function record(value: unknown): Record<string, unknown> | null {
  if (!value || typeof value !== "object" || Array.isArray(value)) return null;
  return value as Record<string, unknown>;
}

function text(value: unknown): string | undefined {
  return typeof value === "string" && value.length > 0 ? value : undefined;
}

function whole(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value)
    ? value
    : undefined;
}

export interface ResponseConfig {
  prompt: RichDoc | null;
  language: string;
  size: "word" | "phrase" | "sentence" | "paragraph";
  answerShape: "single" | "set";
  slots: number;
  timerSeconds?: number;
  requiredWords?: { lexemes: string[]; count: number };
  personCue?: string;
}

export function responseConfig(value: unknown): ResponseConfig {
  const config = record(value);
  const size = config?.size;
  const words = record(config?.required_words);
  const lexemes = Array.isArray(words?.lexemes)
    ? words.lexemes.filter((item): item is string => typeof item === "string")
    : [];
  return {
    prompt: asDoc(config?.prompt),
    language: text(config?.language) ?? "target",
    size:
      size === "phrase" || size === "sentence" || size === "paragraph"
        ? size
        : "word",
    answerShape: config?.answer_shape === "set" ? "set" : "single",
    slots: Math.max(1, whole(config?.slots) ?? 1),
    timerSeconds: whole(config?.timer_seconds),
    requiredWords:
      lexemes.length > 0
        ? { lexemes, count: Math.max(1, whole(words?.count) ?? 1) }
        : undefined,
    personCue: text(config?.person_cue),
  };
}

export interface TaskCheck {
  id: string;
  label: RichDoc | null;
  mediaId?: number;
}

export function taskConfig(value: unknown): { checks: TaskCheck[] } {
  const checks = record(value)?.checks;
  if (!Array.isArray(checks)) return { checks: [] };
  return {
    checks: checks.flatMap((check, index) => {
      const row = record(check);
      if (!row) return [];
      return [
        {
          id: text(row.id) ?? String(index),
          label: asDoc(row.label),
          mediaId: whole(row.media_id),
        },
      ];
    }),
  };
}

export interface ChoiceOption {
  id: string;
  content: RichDoc | null;
  imageMediaId?: number;
  audioMediaId?: number;
  videoMediaId?: number;
}

export function choiceConfig(value: unknown): {
  prompt: RichDoc | null;
  options: ChoiceOption[];
  multi: boolean;
  layout: "list" | "toggle" | "grid";
  shuffle: boolean;
} {
  const config = record(value);
  const layout = config?.layout;
  const options = Array.isArray(config?.options) ? config.options : [];
  return {
    prompt: asDoc(config?.prompt),
    multi: config?.multi === true,
    layout: layout === "toggle" || layout === "grid" ? layout : "list",
    shuffle: config?.shuffle === true,
    options: options.flatMap((option, index) => {
      const row = record(option);
      if (!row) return [];
      return [
        {
          id: text(row.id) ?? String(index),
          content: asDoc(row.content),
          imageMediaId: whole(row.image_media_id),
          audioMediaId: whole(row.audio_media_id),
          videoMediaId: whole(row.video_media_id),
        },
      ];
    }),
  };
}

export interface MatchColumn {
  id: string;
  label: RichDoc | null;
  entries: { id: string; content: RichDoc | null }[];
}

export function matchConfig(value: unknown): {
  prompt: RichDoc | null;
  columns: MatchColumn[];
  shuffle: string[];
} {
  const config = record(value);
  const columns = Array.isArray(config?.columns) ? config.columns : [];
  return {
    prompt: asDoc(config?.prompt),
    shuffle: Array.isArray(config?.shuffle)
      ? config.shuffle.filter((id): id is string => typeof id === "string")
      : [],
    columns: columns.flatMap((column, index) => {
      const row = record(column);
      if (!row) return [];
      const entries = Array.isArray(row.entries) ? row.entries : [];
      return [
        {
          id: text(row.id) ?? String(index),
          label: asDoc(row.label),
          entries: entries.flatMap((entry, entryIndex) => {
            const item = record(entry);
            if (!item) return [];
            return [
              {
                id: text(item.id) ?? `${index}-${entryIndex}`,
                content: asDoc(item.content),
              },
            ];
          }),
        },
      ];
    }),
  };
}

export interface GridHeader {
  id: string;
  label: RichDoc | null;
}

export interface GridCell {
  state: "given" | "blank" | "disabled";
  text: RichDoc | null;
  input: "text" | "dropdown";
  options: { id: string; text: RichDoc | null }[];
  language?: string;
}

export interface GridConfig {
  prompt: RichDoc | null;
  language: string;
  columns: GridHeader[];
  rows: GridHeader[];
  cells: Record<string, GridCell>;
  reference: RichDoc | null;
  chartRows: string[];
}

export function gridConfig(value: unknown): GridConfig {
  const config = record(value);
  const cells = record(config?.cells) ?? {};
  const parsed: Record<string, GridCell> = {};
  for (const [id, cell] of Object.entries(cells)) {
    const row = record(cell);
    if (!row) continue;
    const options = Array.isArray(row.options) ? row.options : [];
    const state =
      row.state === "given" || row.state === "disabled" ? row.state : "blank";
    parsed[id] = {
      state: row.input ? "blank" : state,
      text: asDoc(row.text),
      input: row.input === "dropdown" ? "dropdown" : "text",
      language: text(row.language),
      options: options.flatMap((option, index) => {
        const item = record(option);
        if (!item) return [];
        return [{ id: text(item.id) ?? String(index), text: asDoc(item.text) }];
      }),
    };
  }
  const chart = record(config?.chart_ref);
  return {
    prompt: asDoc(config?.prompt),
    language: text(config?.language) ?? "target",
    columns: headers(config?.columns),
    rows: headers(config?.rows),
    cells: parsed,
    reference: asDoc(config?.reference_panel),
    chartRows: Array.isArray(chart?.rows)
      ? chart.rows.filter((id): id is string => typeof id === "string")
      : [],
  };
}

function headers(value: unknown): GridHeader[] {
  if (!Array.isArray(value)) return [];
  return value.flatMap((header, index) => {
    const row = record(header);
    if (!row) return [];
    return [{ id: text(row.id) ?? String(index), label: asDoc(row.label) }];
  });
}

export interface SelectConfig {
  prompt: RichDoc | null;
  passageId?: number;
  unit: "word" | "phrase" | "line";
  labels: { id: string; name: string }[];
  maxSelections?: number;
}

export function selectConfig(value: unknown): SelectConfig {
  const config = record(value);
  const unit = config?.unit;
  const labels = Array.isArray(config?.labels) ? config.labels : [];
  return {
    prompt: asDoc(config?.prompt),
    passageId: whole(config?.passage_id),
    unit: unit === "phrase" || unit === "line" ? unit : "word",
    maxSelections: whole(config?.max_selections),
    labels: labels.flatMap((label) => {
      const row = record(label);
      if (!row || typeof row.id !== "string") return [];
      return [{ id: row.id, name: text(row.name) ?? row.id }];
    }),
  };
}

export interface PrintPage {
  url?: string;
  mediaId?: number;
}

export function printConfig(value: unknown): {
  prompt: RichDoc | null;
  pages: PrintPage[];
} {
  const config = record(value);
  const pages = Array.isArray(config?.pages) ? config.pages : [];
  return {
    prompt: asDoc(config?.prompt),
    pages: pages.flatMap((page) => {
      const row = record(page);
      if (!row) return [];
      return [{ url: text(row.url), mediaId: whole(row.media_id) }];
    }),
  };
}

export interface GroupLegend {
  name: string;
  label: RichDoc | null;
}

export interface GroupConfig {
  stimulus: RichDoc | null;
  passageId?: number;
  legend: GroupLegend[];
  layout: "stack" | "sticky" | "columns";
  personCue?: string;
  pictureFacts?: string;
}

export function groupConfig(value: unknown): GroupConfig {
  const config = record(value);
  const layout = config?.layout;
  const legend = Array.isArray(config?.legend) ? config.legend : [];
  return {
    stimulus: asDoc(config?.stimulus),
    passageId: whole(config?.passage_id),
    layout: layout === "sticky" || layout === "columns" ? layout : "stack",
    personCue: text(config?.person_cue),
    pictureFacts: text(config?.picture_facts),
    legend: legend.flatMap((entry) => {
      const row = record(entry);
      if (!row || typeof row.name !== "string") return [];
      return [{ name: row.name, label: asDoc(row.label) }];
    }),
  };
}

export function promptOf(value: unknown): RichDoc | null {
  return asDoc(record(value)?.prompt);
}

export function clozeLanguage(value: unknown): string {
  return text(record(value)?.language) ?? "target";
}

export function personCueOf(value: unknown): string | undefined {
  return text(record(value)?.person_cue);
}

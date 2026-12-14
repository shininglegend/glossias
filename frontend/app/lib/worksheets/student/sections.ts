import type { StudentItem } from "~/types/worksheetStudent";
import type { SectionConfig } from "~/types/worksheets.generated";

export type SectionKind = NonNullable<SectionConfig.SectionConfig["kind"]>;

export interface SectionInfo {
  title: string;
  kind?: SectionKind;
  intro?: unknown;
}

const KINDS = new Set<string>([
  "learn",
  "practice",
  "charts",
  "review",
  "other",
]);

/** A section item's heading, read defensively from its config. */
export function sectionInfo(config: unknown): SectionInfo {
  const raw = (config && typeof config === "object" ? config : {}) as Record<
    string,
    unknown
  >;
  const kind =
    typeof raw.kind === "string" && KINDS.has(raw.kind)
      ? (raw.kind as SectionKind)
      : undefined;
  return {
    title: typeof raw.title === "string" ? raw.title : "",
    kind,
    intro: raw.intro,
  };
}

/** What a kind is called when its section has no title of its own. */
export const KIND_LABEL: Record<SectionKind, string> = {
  learn: "Learn & watch",
  practice: "Practice",
  charts: "Charts & audio",
  review: "Review",
  other: "Section",
};

export interface SheetPart {
  /** The section item that heads this part; none for items before the first. */
  section?: StudentItem;
  /** The top-level items in the part, in page order. */
  items: StudentItem[];
}

/**
 * Splits a sheet's top-level items at its section headings. Items before the
 * first section form a part with no heading; a sheet without sections is one
 * such part.
 */
export function splitSections(roots: StudentItem[]): SheetPart[] {
  const parts: SheetPart[] = [];
  let current: SheetPart = { items: [] };
  for (const item of roots) {
    if (item.type === "section") {
      if (current.section || current.items.length > 0) parts.push(current);
      current = { section: item, items: [] };
    } else {
      current.items.push(item);
    }
  }
  if (current.section || current.items.length > 0) parts.push(current);
  return parts;
}

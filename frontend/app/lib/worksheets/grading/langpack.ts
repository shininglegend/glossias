// Language packs and mark categories. Mirrors
// src/pkg/worksheets/grading/langpack.go; both run the fixtures in
// src/pkg/worksheets/grading/testdata.

export const MarkVowels = "vowels";
export const MarkDagesh = "dagesh";
export const MarkShinSinDots = "shin_sin_dots";
export const MarkAccents = "accents";
export const MarkBreathings = "breathings";
export const MarkIotaSubscript = "iota_subscript";
export const MarkDiaeresis = "diaeresis";

export const LanguageHebrew = "he";
export const LanguageGreek = "grc";
export const LanguageEnglish = "en";
export const LanguageTranslit = "translit";
export const LanguageNotation = "notation";
export const LanguageNumber = "number";
export const LanguageTargetName = "target";

export interface Pack {
  code: string;
  rightToLeft: boolean;
  markCategories: string[];
}

export const packs: Record<string, Pack> = {
  [LanguageHebrew]: {
    code: LanguageHebrew,
    rightToLeft: true,
    markCategories: [MarkVowels, MarkDagesh, MarkShinSinDots],
  },
  [LanguageGreek]: {
    code: LanguageGreek,
    rightToLeft: false,
    markCategories: [
      MarkAccents,
      MarkBreathings,
      MarkIotaSubscript,
      MarkDiaeresis,
    ],
  },
};

export function packFor(code: string): Pack | undefined {
  return packs[code];
}

/** The item's override when it has one (even an empty one), else the worksheet's setting. */
export function effectiveGradedMarks(
  worksheet: string[],
  itemOverride: string[] | null | undefined,
): string[] {
  return itemOverride ?? worksheet;
}

/** Keeps only categories the language has, so a Greek category on a Hebrew worksheet is ignored. */
export function gradedSet(lang: string, graded: string[] | null): Set<string> {
  const pack = packs[lang];
  const out = new Set<string>();
  if (!pack || !graded) return out;
  for (const c of graded) if (pack.markCategories.includes(c)) out.add(c);
  return out;
}

import { describe, expect, it } from "vitest";
import {
  parseQuickEntry,
  substituteTemplate,
  weeklyTemplates,
} from "./quickentry";

const pasted = [
  "מִי שָׁמַע קוֹל נָחָשׁ (1 pt)",
  "(אֵלִיָּה) אֶת־מִי הִפְקַדְתָּ | (מֹשֶׁה) אֶת־נְשִׂיאֵי הַמַּטֹּת [[הִפְקַדְתִּי]] (1 pt)",
  "{אֱמֶת / *שֶׁקֶר} הָאִשָּׁה שָׁלְחָה יַד־הָאִישׁ",
  "Who fled? * מֹשֶׁה / אַהֲרֹן / פַּרְעֹה",
  'Watch "Puppet Story 01a" [] (3 pts)',
  "Speed-read Story 01a: __ min __ sec (1 pt)",
  "= Answer each question with a full sentence.",
  "",
  "נָחָשׁ",
].join("\n");

describe("quick entry", () => {
  const drafts = parseQuickEntry(pasted);

  it("infers a type for each workbook line", () => {
    expect(drafts.map((draft) => draft.type)).toEqual([
      "response",
      "cloze",
      "choice",
      "choice",
      "task",
      "duration",
      "instruction",
    ]);
  });

  it("reads points and a following answer block", () => {
    expect(drafts[0].points).toBe(1);
    expect(drafts[0].answerKey).toEqual({ accepted: ["נָחָשׁ"] });
    expect(drafts[4].points).toBe(3);
    expect(drafts[4].mediaName).toBe("Puppet Story 01a");
    expect(drafts[6].points).toBe(0);
  });

  it("keeps a cloze answer and the starred true/false option", () => {
    expect(JSON.stringify(drafts[1].answerKey)).toContain("הִפְקַדְתִּי");
    expect(drafts[2].answerKey).toEqual({ correct: ["sheker"] });
    expect(drafts[3].answerKey).toEqual({ correct: ["o1"] });
  });

  it("fills weekly template variables", () => {
    const text = substituteTemplate(weeklyTemplates[0].body, {
      story: "02a",
      chapter: "08.1",
      cards: "91–95",
      lecture: "8.1",
    });
    expect(text).toContain("Puppet Story 02a");
    expect(text).not.toContain("{story}");
    expect(parseQuickEntry(text).length).toBeGreaterThan(3);
  });
});

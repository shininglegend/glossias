// Quick entry turns pasted lines into worksheet items. The professor confirms
// the preview before the editor asks the server to store them. The server
// parses the same text again, so this preview and the stored items follow one
// syntax.

export interface QuickDraft {
  type: string;
  points: number;
  grading: string;
  summary: string;
  config: Record<string, unknown>;
  answerKey?: Record<string, unknown> | null;
  mediaName?: string;
}

const pointPattern = String.raw`\s*\((\d+(?:\.\d+)?)\s*pts?\)`;

export function cleanPaste(text: string): string {
  return text
    .normalize("NFC")
    .replace(/[\u200e\u200f\u202a-\u202e\u2066-\u2069]/g, "")
    .replace(/[\uFB1D-\uFB4F]/g, (char) => char.normalize("NFKC"));
}

export function parseQuickEntry(text: string): QuickDraft[] {
  const { items, answers } = splitEntry(cleanPaste(text));
  const drafts = items.map(parseLine);
  applyAnswers(drafts, answers);
  return drafts;
}

export function substituteTemplate(
  body: string,
  vars: { story?: string; chapter?: string; cards?: string; lecture?: string },
): string {
  return body
    .replaceAll("{story}", vars.story ?? "")
    .replaceAll("{chapter}", vars.chapter ?? "")
    .replaceAll("{cards}", vars.cards ?? "")
    .replaceAll("{lecture}", vars.lecture ?? "");
}

export const starterLines: { label: string; text: string }[] = [
  {
    label: "Dialogue verb fill",
    text: "(אֵלִיָּה) אֶת־מִי הִפְקַדְתָּ | (מֹשֶׁה) אֶת־נְשִׂיאֵי הַמַּטֹּת [[הִפְקַדְתִּי]] (1 pt)",
  },
  {
    label: "Story comprehension question",
    text: "Who heard the snake? (1 pt)",
  },
  {
    label: "Speed-read",
    text: "Speed-read Story 01a out loud: __ min __ sec (1 pt)",
  },
  {
    label: "Watch video",
    text: 'Watch "Puppet Story 01a" [] (3 pts)',
  },
  {
    label: "True/false",
    text: "{אֱמֶת / *שֶׁקֶר} הָאִשָּׁה שָׁלְחָה יַד־הָאִישׁ",
  },
];

export const weeklyTemplates: { name: string; label: string; body: string }[] =
  [
    {
      name: "weekly-a",
      label: "Weekly a",
      body: [
        'Watch "Puppet Story {story}" [] (3 pts)',
        'Listen to "Story {story} Audio" [] (1 pt)',
        "Speed-read Story {story} out loud: __ min __ sec (1 pt)",
        "Speed-read Story {story} out loud: __ min __ sec (1 pt)",
        "= Learn the flashcards for Chapter {chapter}: {cards}.",
        'Watch "Lecture {lecture}" [] (1 pt)',
      ].join("\n"),
    },
    {
      name: "weekly-b",
      label: "Weekly b",
      body: [
        'Watch "Puppet Story {story}" [] (3 pts)',
        "Speed-read Story {story} out loud: __ min __ sec (1 pt)",
        "= Learn the flashcards for Chapter {chapter}: {cards}.",
        'Watch "Lecture {lecture}" [] (1 pt)',
      ].join("\n"),
    },
    {
      name: "weekly-c",
      label: "Weekly c",
      body: [
        'Watch "Story {story} Student Movie" [] (3 pts)',
        "= Write a sentence using the grammar from Chapter {chapter}.",
        'Watch "Lecture {lecture}" [] (1 pt)',
      ].join("\n"),
    },
  ];

function splitEntry(text: string): { items: string[]; answers: string[] } {
  const blocks: string[][] = [];
  let block: string[] = [];
  for (const raw of text.split("\n")) {
    const line = raw.trim();
    if (!line) {
      if (block.length) blocks.push(block);
      block = [];
      continue;
    }
    block.push(line);
  }
  if (block.length) blocks.push(block);
  if (!blocks.length) return { items: [], answers: [] };
  const items = [...blocks[0]];
  const answers: string[] = [];
  for (const next of blocks.slice(1)) {
    if (looksLikeItem(next[0])) items.push(...next);
    else answers.push(...next);
  }
  return { items, answers };
}

function looksLikeItem(line: string): boolean {
  const low = line.toLowerCase();
  return (
    line.startsWith("=") ||
    line.includes("[[") ||
    braceOf(line) !== "" ||
    low.includes("speed-read") ||
    low.includes("speed read") ||
    low.includes("watch") ||
    low.includes("listen") ||
    line.includes("[]") ||
    new RegExp(pointPattern, "i").test(line) ||
    (line.includes("*") && line.includes("/"))
  );
}

function parseLine(line: string): QuickDraft {
  const { text, value, explicit } = takePoints(line);
  const low = text.toLowerCase();
  if (text.startsWith("=")) return instruction(text.replace(/^=/, "").trim());
  if (text.includes("[[")) return cloze(text, value ?? 1);
  if (braceOf(text)) return brace(text, explicit ? value : 1);
  if (text.includes("*") && text.includes("/"))
    return choice(text, explicit ? value : 1);
  if (
    low.includes("speed-read") ||
    low.includes("speed read") ||
    (text.includes("__") && low.includes("min"))
  ) {
    return duration(text, explicit ? value : 1);
  }
  if (low.includes("watch") || low.includes("listen") || text.includes("[]")) {
    return task(text, explicit ? value : 1);
  }
  return response(text, explicit ? value : 1);
}

function takePoints(line: string): {
  text: string;
  value: number;
  explicit: boolean;
} {
  const found = [...line.matchAll(new RegExp(pointPattern, "gi"))];
  if (!found.length) return { text: line.trim(), value: 0, explicit: false };
  const value = Number(found[found.length - 1][1]);
  return {
    text: line
      .replace(new RegExp(pointPattern, "gi"), " ")
      .replace(/\s+/g, " ")
      .trim(),
    value,
    explicit: true,
  };
}

function applyAnswers(drafts: QuickDraft[], answers: string[]) {
  let n = 0;
  for (const draft of drafts) {
    if (n >= answers.length) return;
    if (
      draft.answerKey ||
      !["response", "choice", "cloze"].includes(draft.type)
    )
      continue;
    const answer = answers[n++]?.trim();
    if (!answer) continue;
    if (draft.type === "response") {
      draft.answerKey = { accepted: [answer] };
    }
  }
}

function instruction(text: string): QuickDraft {
  const summary = text || "Instructions.";
  return {
    type: "instruction",
    points: 0,
    grading: "none",
    summary,
    config: { prompt: doc(summary) },
  };
}

function response(text: string, pts: number): QuickDraft {
  const hebrew = /[\u0590-\u05FF]/.test(text);
  return {
    type: "response",
    points: pts,
    grading: hebrew && text.split(/\s+/).length > 6 ? "auto_then_ai" : "auto",
    summary: text,
    config: {
      prompt: doc(text),
      language: hebrew ? "target" : "en",
      size: hebrew && text.split(/\s+/).length <= 6 ? "word" : "sentence",
    },
  };
}

function cloze(text: string, pts: number): QuickDraft {
  const blanks: Record<string, { accepted: string[] }> = {};
  let n = 0;
  const paras = text.split("|").map((part) => {
    const content: Record<string, unknown>[] = [];
    const speaker = part.trim().match(/^\(([^)]+)\)\s*(.*)$/);
    let rest = part.trim();
    if (speaker && speaker[1].length < 80) {
      content.push({ type: "speaker", name: speaker[1] });
      rest = speaker[2];
    }
    const pattern = /\[\[([\s\S]*?)\]\]/g;
    let last = 0;
    for (const match of rest.matchAll(pattern)) {
      const index = match.index ?? 0;
      const pre = rest.slice(last, index).trim();
      if (pre) content.push(...runs(pre));
      n += 1;
      const id = `b${n}`;
      blanks[id] = { accepted: [match[1].trim()] };
      content.push({ type: "blank", id, width: "medium" });
      last = index + match[0].length;
    }
    const tail = rest.slice(last).trim();
    if (tail) content.push(...runs(tail));
    return { type: "paragraph", content };
  });
  return {
    type: "cloze",
    points: pts,
    grading: "auto",
    summary: text,
    config: { prompt: { type: "doc", content: paras } },
    answerKey: { credit: "all_or_nothing", blanks },
  };
}

function brace(text: string, pts: number): QuickDraft {
  const inner = braceOf(text);
  const statement = text.replace(`{${inner}}`, "").trim() || "True or false.";
  return choiceFrom(statement, inner, pts, "toggle");
}

function choice(text: string, pts: number): QuickDraft {
  const star = text.indexOf("*");
  const prompt =
    text
      .slice(0, star)
      .trim()
      .replace(/[:\s]+$/, "") || "Choose one.";
  return choiceFrom(prompt, text.slice(star), pts, "list");
}

function choiceFrom(
  prompt: string,
  raw: string,
  pts: number,
  layout: string,
): QuickDraft {
  const options = raw
    .split(/\s*[/\\]\s*/)
    .map((part) => part.trim())
    .filter(Boolean)
    .map((part, index) => {
      const starred = part.includes("*");
      const label = part.replaceAll("*", "").trim();
      const id = optionId(label, index);
      return { id, starred, label };
    });
  const correct = options
    .filter((option) => option.starred)
    .map((option) => option.id);
  return {
    type: "choice",
    points: pts,
    grading: "auto",
    summary: prompt,
    config: {
      prompt: doc(prompt),
      multi: false,
      layout,
      shuffle: false,
      options: options.map((option) => ({
        id: option.id,
        content: doc(option.label),
      })),
    },
    answerKey: correct.length ? { correct } : null,
  };
}

function task(text: string, pts: number): QuickDraft {
  const names = [...text.matchAll(/"([^"]+)"|“([^”]+)”/g)].map(
    (match) => match[1] || match[2],
  );
  const label = names[0] || text;
  return {
    type: "task",
    points: pts,
    grading: "completion",
    summary: text,
    mediaName: label,
    config: {
      boxes: 1,
      checks: [
        {
          id: "box1",
          label: doc(
            `${text.toLowerCase().includes("listen") ? "Listen to" : "Watch"} ${label}`,
          ),
        },
      ],
    },
  };
}

function duration(text: string, pts: number): QuickDraft {
  const story = text.match(/story\s+([0-9]{2}[a-c])/i);
  return {
    type: "duration",
    points: pts,
    grading: "completion",
    summary: text,
    config: {
      prompt: doc(text),
      ...(story ? { pair_key: story[1].toLowerCase() } : {}),
    },
  };
}

function braceOf(text: string): string {
  const start = text.indexOf("{");
  const end = text.indexOf("}");
  if (start < 0 || end <= start) return "";
  const inner = text.slice(start + 1, end);
  const flat = inner.normalize("NFD").replace(/[\u0591-\u05C7]/g, "");
  const low = flat.toLowerCase();
  if (
    (flat.includes("אמת") && flat.includes("שקר")) ||
    (low.includes("emet") && low.includes("sheker")) ||
    (low.includes("true") && low.includes("false"))
  ) {
    return inner;
  }
  return "";
}

function optionId(label: string, index: number): string {
  const flat = label.normalize("NFD").replace(/[\u0591-\u05C7]/g, "");
  if (flat.includes("אמת") || /^emet$/i.test(label) || /^true$/i.test(label))
    return "emet";
  if (flat.includes("שקר") || /^sheker$/i.test(label) || /^false$/i.test(label))
    return "sheker";
  return `o${index + 1}`;
}

function doc(text: string) {
  return { type: "doc", content: [{ type: "paragraph", content: runs(text) }] };
}

function runs(text: string): { type: string; text: string; lang: string }[] {
  const out: { type: string; text: string; lang: string }[] = [];
  let current = "";
  let lang = "";
  const flush = () => {
    if (!current) return;
    out.push({ type: "text", text: current, lang: lang || "en" });
    current = "";
  };
  for (const char of text) {
    const next = /[\u0590-\u05FF]/.test(char)
      ? "target"
      : /\p{L}/u.test(char)
        ? "en"
        : "";
    if (!next) {
      if (!lang) lang = "en";
      current += char;
      continue;
    }
    if (lang && next !== lang) flush();
    lang = next;
    current += char;
  }
  flush();
  return out.length ? out : [{ type: "text", text: " ", lang: "en" }];
}

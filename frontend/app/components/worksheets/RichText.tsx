import { createContext, useContext, type ReactNode } from "react";
import { cn } from "~/lib/cn";
import { worksheetDirection } from "~/lib/worksheets/student/direction";
import {
  asDoc,
  safeHref,
  type RichDoc,
  type RichInline,
} from "~/lib/worksheets/student/richText";
import { MediaClip } from "./MediaClip";
import { LanguageField } from "./LanguageField";

const PERSON_CUES: Record<string, string> = {
  "1cs": "I",
  "1cp": "we",
  "2ms": "you (m.)",
  "2fs": "you (f.)",
  "2mp": "you (m. pl.)",
  "2fp": "you (f. pl.)",
  "3ms": "he",
  "3fs": "she",
  "3mp": "they (m.)",
  "3fp": "they (f.)",
};

export function PersonCueBadge({ cue }: { cue: string }) {
  const label = PERSON_CUES[cue] ?? cue;
  return (
    <span className="mx-1 inline-flex items-center gap-1 rounded bg-slate-100 px-1.5 py-0.5 align-middle text-xs text-slate-700">
      <span className="material-icons text-sm leading-none" aria-hidden>
        back_hand
      </span>
      {label}
    </span>
  );
}

interface PassageLinkContextValue {
  openPassage: (id: number) => void;
}

export const PassageLinkContext = createContext<PassageLinkContextValue>({
  openPassage: () => undefined,
});

/** Pointed Hebrew is hard to read at body size, so worksheets draw it larger. */
const HEBREW_SIZE = "text-[1.2em]";

const BLANK_WIDTH = {
  short: "min-w-16",
  medium: "min-w-32",
  long: "min-w-56",
} as const;

interface RichTextProps {
  value: unknown;
  languageCode: string;
  className?: string;
  /** Used when a cloze blank is rendered inside the line. */
  blankLanguage?: string;
  blanks?: Record<string, string>;
  onBlank?: (id: string, text: string) => void;
  blanksLocked?: boolean;
  onMediaEnded?: () => void;
  imageAltFallback?: string;
}

/**
 * Renders a rich-text document. Each run is its own bidi isolate with the
 * language pack's direction, so Hebrew and English can share a line.
 */
export function RichText({
  value,
  languageCode,
  className,
  blankLanguage = "target",
  blanks,
  onBlank,
  blanksLocked,
  onMediaEnded,
  imageAltFallback,
}: RichTextProps) {
  const doc = asDoc(value);
  const { openPassage } = useContext(PassageLinkContext);
  if (!doc) return null;
  const targetDir = worksheetDirection(languageCode);
  // Number footnotes before render. Child components run after this function
  // returns, so collecting notes inside them would miss the list below.
  const notes: { n: number; text: string }[] = [];
  const noteNumbers = new Map<string, number>();
  doc.content.forEach((block, blockIndex) => {
    block.content.forEach((node, index) => {
      if (node.type !== "footnote") return;
      const n = notes.length + 1;
      notes.push({ n, text: node.text });
      noteNumbers.set(`${blockIndex}:${index}`, n);
    });
  });

  return (
    <div className={cn("space-y-2", className)}>
      {doc.content.map((block, blockIndex) => (
        <div
          key={blockIndex}
          dir={blockDirection(block.content, targetDir)}
          className="leading-8"
        >
          {block.content.map((node, index) => (
            <Inline
              key={index}
              node={node}
              languageCode={languageCode}
              targetDir={targetDir}
              blankLanguage={blankLanguage}
              blanks={blanks}
              onBlank={onBlank}
              blanksLocked={blanksLocked}
              onMediaEnded={onMediaEnded}
              imageAltFallback={imageAltFallback}
              openPassage={openPassage}
              noteNumber={noteNumbers.get(`${blockIndex}:${index}`)}
            />
          ))}
        </div>
      ))}
      {notes.length > 0 && (
        <ol className="space-y-1 text-sm text-slate-600">
          {notes.map((note) => (
            <li key={note.n} id={`note-${note.n}`} className="list-none">
              <span className="me-1 text-primary-700">{note.n}.</span>
              {note.text}
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}

/**
 * A line's direction, from its first run that has one. dir="auto" cannot
 * work here: it skips the <bdi> each run is drawn in, so every line would
 * be left to right and a Hebrew sentence with a blank or speaker would be
 * laid out backwards.
 */
export function blockDirection(
  content: RichInline[],
  targetDir: "rtl" | "ltr",
): "rtl" | "ltr" {
  for (const node of content) {
    if (node.type === "speaker") return targetDir;
    if (node.type === "text" && node.text.trim() !== "") {
      return node.lang === "target" ? targetDir : "ltr";
    }
  }
  return "ltr";
}

function Inline({
  node,
  languageCode,
  targetDir,
  blankLanguage,
  blanks,
  onBlank,
  blanksLocked,
  onMediaEnded,
  imageAltFallback,
  openPassage,
  noteNumber,
}: {
  node: RichInline;
  languageCode: string;
  targetDir: "rtl" | "ltr";
  blankLanguage: string;
  blanks?: Record<string, string>;
  onBlank?: (id: string, text: string) => void;
  blanksLocked?: boolean;
  onMediaEnded?: () => void;
  imageAltFallback?: string;
  openPassage: (id: number) => void;
  noteNumber?: number;
}) {
  switch (node.type) {
    case "text": {
      const target = node.lang === "target";
      const href = safeHref(node.href);
      const run = (
        <bdi
          dir={target ? targetDir : "ltr"}
          lang={target ? languageCode : "en"}
          className={cn(
            node.bold && "font-bold",
            node.italic && "italic",
            (node.underline || href) && "underline",
            target && languageCode === "he" && HEBREW_SIZE,
          )}
        >
          {node.text}
        </bdi>
      );
      if (!href) return run;
      return (
        <a
          href={href}
          target="_blank"
          rel="noopener noreferrer"
          className="text-primary-700 hover:text-primary-800"
        >
          {run}
        </a>
      );
    }
    case "grammar_ref":
      return <span className="whitespace-nowrap">§{node.section}</span>;
    case "verse_ref":
      return <span className="whitespace-nowrap">[{node.ref}]</span>;
    case "footnote":
      return (
        <sup title={node.text} className="cursor-help text-primary-700">
          {noteNumber}
        </sup>
      );
    case "media":
      return (
        <MediaClip
          kind={node.kind}
          url={node.url}
          alt={node.alt || imageAltFallback}
          startSeconds={node.start_seconds}
          endSeconds={node.end_seconds}
          overlays={node.overlays}
          onEnded={node.kind === "video" ? onMediaEnded : undefined}
        />
      );
    case "person_cue":
      return <PersonCueBadge cue={node.cue} />;
    case "legend":
      return (
        <span className="mx-1 inline-flex rounded border border-slate-200 px-1.5 align-middle text-xs">
          {node.name}
        </span>
      );
    case "speaker":
      return (
        <bdi
          dir={targetDir}
          lang={languageCode}
          className={cn(
            "me-2 text-slate-500",
            languageCode === "he" && HEBREW_SIZE,
          )}
        >
          {node.name}
        </bdi>
      );
    case "link":
      if (node.target === "passage" && node.id) {
        const id = node.id;
        return (
          <button
            type="button"
            className="mx-0.5 inline-flex items-center gap-1 rounded-full bg-primary-50 px-2.5 py-0.5 align-baseline text-sm font-medium leading-6 text-primary-700 transition-colors hover:bg-primary-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
            onClick={() => openPassage(id)}
          >
            {node.name || "Passage"}
          </button>
        );
      }
      return (
        <span className="mx-0.5 inline-flex items-center rounded-full bg-slate-100 px-2.5 py-0.5 align-baseline text-sm font-medium leading-6 text-slate-700">
          {node.name || node.target}
        </span>
      );
    case "placeholder":
      return <span aria-hidden>{"\u25CC"}</span>;
    case "blank":
      return (
        <LanguageField
          languageCode={languageCode}
          answerLanguage={blankLanguage}
          value={blanks?.[node.id] ?? ""}
          onChange={(text) => onBlank?.(node.id, text)}
          locked={blanksLocked}
          label={`Blank ${node.id}`}
          compact
          className={cn(
            "mx-1 align-baseline",
            BLANK_WIDTH[node.width ?? "medium"],
          )}
        />
      );
    default:
      return null;
  }
}

export function RichTextView({
  doc,
  languageCode,
}: {
  doc: RichDoc | null;
  languageCode: string;
}): ReactNode {
  if (!doc) return null;
  return <RichText value={doc} languageCode={languageCode} />;
}

import { cn } from "~/lib/cn";
import {
  KIND_LABEL,
  type SectionInfo,
  type SectionKind,
} from "~/lib/worksheets/student/sections";
import { CheckMark } from "./Progress";
import { RichText } from "./RichText";

const KIND_GLYPH: Record<SectionKind, string> = {
  learn: "▶",
  practice: "✎",
  charts: "♪",
  review: "↺",
  other: "•",
};

const KIND_TONE: Record<SectionKind, string> = {
  learn: "bg-sky-100 text-sky-800",
  practice: "bg-primary-100 text-primary-800",
  charts: "bg-violet-100 text-violet-800",
  review: "bg-amber-100 text-amber-900",
  other: "bg-slate-100 text-slate-700",
};

export function sectionTitle(info: SectionInfo): string {
  return info.title.trim() || (info.kind ? KIND_LABEL[info.kind] : "Section");
}

interface SectionHeadingProps {
  info: SectionInfo;
  languageCode: string;
  /** The section's place among the sheet's sections, from 1. */
  number?: number;
  /** Steps answered and steps in the section, when it has any. */
  done?: number;
  total?: number;
  id?: string;
}

/** The heading a part of the lesson starts with. */
export function SectionHeading({
  info,
  languageCode,
  number,
  done = 0,
  total = 0,
  id,
}: SectionHeadingProps) {
  const kind = info.kind ?? "other";
  const complete = total > 0 && done === total;
  return (
    <div className="flex items-start gap-3 px-1 pt-4">
      {complete ? (
        <span
          className="mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-emerald-500 text-white motion-safe:animate-check-pop"
          aria-hidden
        >
          <CheckMark className="h-4 w-4" />
        </span>
      ) : (
        <span
          className={cn(
            "mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-sm",
            KIND_TONE[kind],
          )}
          aria-hidden
        >
          {KIND_GLYPH[kind]}
        </span>
      )}
      <div className="min-w-0 flex-1">
        <h2
          id={id}
          className="text-lg font-semibold tracking-tight text-slate-900"
        >
          {number != null && (
            <span className="me-1.5 text-slate-400 tabular-nums">
              {number}.
            </span>
          )}
          <span dir="auto">{sectionTitle(info)}</span>
        </h2>
        {total > 0 && (
          <p className="text-sm text-slate-500 tabular-nums">
            {complete ? "Section complete" : `${done} of ${total} done`}
          </p>
        )}
        {info.intro != null && (
          <RichText
            value={info.intro}
            languageCode={languageCode}
            className="mt-2 text-slate-700"
          />
        )}
      </div>
    </div>
  );
}

import { cn } from "~/lib/cn";
import {
  pointsLabel,
  type SheetProgress,
} from "~/lib/worksheets/student/progress";

/** A tick that draws itself in; still for readers who prefer less motion. */
export function CheckMark({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 16 16"
      aria-hidden
      className={cn("h-3.5 w-3.5", className)}
    >
      <path
        d="M3.5 8.5l3 3 6-7"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        strokeDasharray="24"
        className="motion-safe:animate-check-draw"
      />
    </svg>
  );
}

/** The number of a step in the sheet, or a tick once it is done. */
export function StepBadge({ step, done }: { step: number; done: boolean }) {
  if (done) {
    return (
      <span
        className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-emerald-500 text-white motion-safe:animate-check-pop"
        aria-label={`Step ${step}, done`}
      >
        <CheckMark />
      </span>
    );
  }
  return (
    <span
      className="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-slate-100 text-xs font-semibold text-slate-600 tabular-nums"
      aria-label={`Step ${step}`}
    >
      {step}
    </span>
  );
}

interface ProgressBarProps {
  progress: SheetProgress;
  streak: number;
  showPoints: boolean;
  onNext?: () => void;
  /** The sheet's sections, when it has more than one. */
  sections?: { id: string; title: string; done: boolean }[];
  onSection?: (id: string) => void;
}

/** Slim bar over the sheet: steps done, points, a streak, the next step. */
export function WorksheetProgressBar({
  progress,
  streak,
  showPoints,
  onNext,
  sections,
  onSection,
}: ProgressBarProps) {
  const { done, total } = progress;
  const percent = total === 0 ? 0 : Math.round((done / total) * 100);
  const finished = total > 0 && done === total;
  return (
    <div className="sticky top-(--app-header-height,4rem) z-20 -mx-4 mb-6 border-b border-slate-200/70 bg-slate-50/85 px-4 py-2.5 backdrop-blur supports-[backdrop-filter]:bg-slate-50/70">
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
        <span className="font-medium text-slate-700 tabular-nums">
          {done} of {total} done
        </span>
        {showPoints && (
          <span className="text-slate-500 tabular-nums">
            {pointsLabel(progress.points, progress.maxPoints)}
          </span>
        )}
        {streak >= 2 && (
          <span
            key={streak}
            className="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2 py-0.5 text-xs font-medium text-amber-800 ring-1 ring-amber-200/70 motion-safe:animate-rise-in"
          >
            {streak} correct in a row
          </span>
        )}
        <span className="ms-auto">
          {finished ? (
            <span className="inline-flex items-center gap-1.5 text-sm font-medium text-emerald-700">
              <span className="inline-flex h-5 w-5 items-center justify-center rounded-full bg-emerald-500 text-white motion-safe:animate-check-pop">
                <CheckMark className="h-3 w-3" />
              </span>
              All steps answered
            </span>
          ) : (
            onNext && (
              <button
                type="button"
                onClick={onNext}
                className="inline-flex items-center gap-1 rounded-full px-3 py-1 text-sm font-medium text-primary-700 transition-colors hover:bg-primary-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
              >
                Next activity
                <span aria-hidden className="rtl:rotate-180">
                  →
                </span>
              </button>
            )
          )}
        </span>
      </div>
      {sections && sections.length > 0 && (
        <nav
          aria-label="Sections"
          className="-mx-1 mt-2 flex gap-1.5 overflow-x-auto px-1 pb-0.5"
        >
          {sections.map((section, index) => (
            <button
              key={section.id}
              type="button"
              onClick={() => onSection?.(section.id)}
              className={cn(
                "inline-flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500",
                section.done
                  ? "bg-emerald-100/80 text-emerald-800 hover:bg-emerald-100"
                  : "bg-white text-slate-600 ring-1 ring-slate-900/10 hover:bg-slate-100",
              )}
            >
              {section.done ? (
                <CheckMark className="h-3 w-3" />
              ) : (
                <span className="tabular-nums text-slate-400">{index + 1}</span>
              )}
              <span dir="auto" className="max-w-40 truncate">
                {section.title}
              </span>
            </button>
          ))}
        </nav>
      )}
      <div
        className="mt-2 h-1.5 overflow-hidden rounded-full bg-slate-200/80"
        role="progressbar"
        aria-label="Steps answered"
        aria-valuemin={0}
        aria-valuemax={total}
        aria-valuenow={done}
      >
        <div
          className={cn(
            "h-full rounded-full transition-[width] duration-500 ease-out",
            finished ? "bg-emerald-500" : "bg-primary-500",
          )}
          style={{ width: `${percent}%` }}
        />
      </div>
    </div>
  );
}

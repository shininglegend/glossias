import { useState } from "react";
import { Link } from "react-router";
import Button from "~/components/ui/Button";
import ConfirmDialog from "~/components/ui/ConfirmDialog";
import {
  formatPoints,
  isSubmitted,
  itemTree,
} from "~/lib/worksheets/student/answers";
import type { StudentItem } from "~/types/worksheetStudent";
import { isActivity, sheetProgress } from "~/lib/worksheets/student/progress";
import { sectionInfo, splitSections } from "~/lib/worksheets/student/sections";
import { ItemCard } from "./ItemCard";
import { CheckMark, WorksheetProgressBar } from "./Progress";
import { SectionHeading, sectionTitle } from "./Sections";
import { PassageLinkContext } from "./RichText";
import { PassageView } from "./PassageView";
import { StoryLink } from "./StoryLink";
import { useWorksheetSession } from "./useWorksheetSession";

const SAVE_LABEL = {
  idle: "",
  saving: "Saving…",
  saved: "Saved",
  error: "Couldn't save",
} as const;

export function WorksheetRunner({ worksheetId }: { worksheetId: number }) {
  const session = useWorksheetSession(worksheetId);
  const [confirmSubmit, setConfirmSubmit] = useState(false);
  const { sheet } = session;

  if (session.loading) {
    return <p className="text-slate-600">Loading worksheet…</p>;
  }
  if (!sheet) {
    return (
      <p className="text-rose-700" role="alert">
        {session.error || "Worksheet not found."}
      </p>
    );
  }

  const { roots, children } = itemTree(sheet.items);
  // Page order: each root, then its children. Steps number the activities.
  const ordered = roots.flatMap((root) => [
    root,
    ...(children.get(root.id) ?? []),
  ]);
  const steps = new Map<number, number>();
  for (const item of ordered) {
    if (isActivity(item)) steps.set(item.id, steps.size + 1);
  }
  const progress = sheetProgress(ordered, session.valueFor, sheet.score);
  const goToNext = () => {
    if (progress.nextId == null) return;
    const card = document.getElementById(`item-${progress.nextId}`);
    if (!card) return;
    card.scrollIntoView({ behavior: "smooth", block: "center" });
    card
      .querySelector<HTMLElement>(
        "input:not([type=hidden]), textarea, select, button",
      )
      ?.focus({ preventScroll: true });
  };
  // The lesson's parts: each section with the steps under it.
  let sectionCount = 0;
  const parts = splitSections(roots).map((part) => {
    const flat = part.items.flatMap((root) => [
      root,
      ...(children.get(root.id) ?? []),
    ]);
    const info = part.section ? sectionInfo(part.section.config) : undefined;
    return {
      ...part,
      info,
      number: part.section ? ++sectionCount : undefined,
      headingId: part.section ? `section-${part.section.id}` : undefined,
      total: flat.filter(isActivity).length,
      done: flat.filter((item) => progress.doneIds.has(item.id)).length,
    };
  });
  const goToSection = (headingId: string) =>
    document
      .getElementById(headingId)
      ?.scrollIntoView({ behavior: "smooth", block: "start" });
  const submitted = isSubmitted(sheet.score);
  const canSubmit = !submitted && !sheet.window.closed;
  const passages = [...sheet.passages].sort((a, b) => {
    if (a.id === session.activePassageId) return -1;
    if (b.id === session.activePassageId) return 1;
    return 0;
  });

  const renderItem = (item: StudentItem, className?: string) => (
    <ItemCard
      key={item.id}
      className={className}
      item={item}
      sheet={sheet}
      value={session.valueFor(item.id)}
      outcome={session.outcomes[item.id]}
      checking={session.checkingId === item.id}
      step={steps.get(item.id)}
      answered={progress.doneIds.has(item.id)}
      passages={sheet.passages}
      childItems={children.get(item.id)}
      onChange={session.update}
      onCheck={(id) => {
        void session.checkItem(id);
      }}
      renderChild={(child) => renderItem(child)}
    />
  );

  const score = sheet.score;
  // Points live in the progress bar; a sheet without activities keeps them
  // here.
  const notes = [
    progress.total === 0 && score
      ? `${formatPoints(score.points)} / ${formatPoints(score.maxPoints)}`
      : null,
    submitted ? "Submitted" : null,
    sheet.window.late && !sheet.window.closed ? "Late" : null,
    sheet.window.closed ? "Closed" : null,
    score && score.pendingCount > 0 ? "Waiting for a grade" : null,
  ].filter((note): note is string => note != null);
  const title = [sheet.worksheet.code, sheet.worksheet.title]
    .filter(Boolean)
    .join(" · ");

  return (
    <PassageLinkContext.Provider value={{ openPassage: session.openPassage }}>
      <div className="mx-auto w-full max-w-6xl">
        <div className="mb-4">
          <Link
            to={`/worksheets?course=${sheet.worksheet.courseId}`}
            className="text-sm text-slate-500 hover:text-slate-800"
          >
            Worksheets
          </Link>
          <div className="mt-1 flex flex-wrap items-start justify-between gap-3">
            <div>
              <h1 className="text-2xl font-bold tracking-tight text-slate-900">
                {title}
              </h1>
              {notes.length > 0 && (
                <p className="mt-1 text-sm text-slate-600">
                  {notes.join(" · ")}
                </p>
              )}
            </div>
            <div className="flex items-center gap-3">
              <span className="text-sm text-slate-500" aria-live="polite">
                {SAVE_LABEL[session.saveState]}
              </span>
              {canSubmit && (
                <Button type="button" onClick={() => setConfirmSubmit(true)}>
                  Submit
                </Button>
              )}
            </div>
          </div>
          <div className="mt-3">
            <StoryLink storyId={sheet.worksheet.storyId} />
          </div>
        </div>

        {progress.total > 0 && (
          <WorksheetProgressBar
            progress={progress}
            streak={session.streak}
            showPoints={progress.maxPoints > 0}
            onNext={progress.nextId != null ? goToNext : undefined}
            sections={
              sectionCount > 1
                ? parts.flatMap((part) =>
                    part.info && part.headingId
                      ? [
                          {
                            id: part.headingId,
                            title: sectionTitle(part.info),
                            done: part.total > 0 && part.done === part.total,
                          },
                        ]
                      : [],
                  )
                : undefined
            }
            onSection={goToSection}
          />
        )}

        {session.error && (
          <p className="mb-4 text-rose-700" role="alert">
            {session.error}
          </p>
        )}

        <div
          className={
            passages.length > 0
              ? "lg:grid lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start lg:gap-6"
              : ""
          }
        >
          <div className="min-w-0 space-y-10">
            {parts.map((part, index) => {
              const finished = part.total > 0 && part.done === part.total;
              const later = finished
                ? parts
                    .slice(index + 1)
                    .find((rest) => rest.headingId && rest.done < rest.total)
                : undefined;
              return (
                <section
                  key={part.section?.id ?? "lead"}
                  aria-labelledby={
                    part.headingId ? `${part.headingId}-title` : undefined
                  }
                  className="space-y-4"
                >
                  {part.info && (
                    <div className="scroll-mt-32" id={part.headingId}>
                      <SectionHeading
                        info={part.info}
                        languageCode={sheet.worksheet.languageCode}
                        number={part.number}
                        done={part.done}
                        total={part.total}
                        id={`${part.headingId}-title`}
                      />
                    </div>
                  )}
                  {part.items.map((item) => renderItem(item))}
                  {later?.info && later.headingId && (
                    <NextSection
                      title={sectionTitle(later.info)}
                      target={later.headingId}
                      onGo={goToSection}
                    />
                  )}
                </section>
              );
            })}
            {canSubmit && (
              <FinishPanel
                left={progress.total - progress.done}
                submitting={session.submitting}
                onSubmit={() => setConfirmSubmit(true)}
              />
            )}
          </div>
          {passages.length > 0 && (
            <aside className="mt-4 hidden min-w-0 lg:mt-0 lg:block">
              <div className="space-y-3 lg:sticky lg:top-20 lg:max-h-[calc(100vh-6rem)] lg:overflow-y-auto">
                {passages.map((passage) => (
                  <PassageView
                    key={passage.id}
                    passage={passage}
                    id={`passage-${passage.id}`}
                  />
                ))}
              </div>
            </aside>
          )}
        </div>

        {passages.length > 0 && (
          <>
            <Button
              type="button"
              variant="secondary"
              className="fixed bottom-4 end-4 z-30 shadow-md lg:hidden"
              onClick={() => session.setPassageOpen(true)}
            >
              Passage
            </Button>
            {session.passageOpen && (
              <div
                className="fixed inset-0 z-40 flex items-end bg-black/40 lg:hidden"
                onClick={() => session.setPassageOpen(false)}
              >
                <div
                  className="max-h-[85vh] w-full space-y-3 overflow-y-auto bg-white p-4"
                  onClick={(event) => event.stopPropagation()}
                  role="dialog"
                  aria-label="Passage"
                >
                  {passages.map((passage) => (
                    <PassageView key={passage.id} passage={passage} />
                  ))}
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => session.setPassageOpen(false)}
                  >
                    Close
                  </Button>
                </div>
              </div>
            )}
          </>
        )}

        <ConfirmDialog
          isOpen={confirmSubmit}
          variant="warning"
          title="Submit worksheet"
          message="You won't be able to change your answers."
          confirmText="Submit"
          loading={session.submitting}
          onClose={() => setConfirmSubmit(false)}
          onConfirm={() => {
            setConfirmSubmit(false);
            void session.submit();
          }}
        />
      </div>
    </PassageLinkContext.Provider>
  );
}

/** Shown under a finished section: where to go next. */
function NextSection({
  title,
  target,
  onGo,
}: {
  title: string;
  target: string;
  onGo: (headingId: string) => void;
}) {
  return (
    <div className="flex justify-end motion-safe:animate-rise-in">
      <button
        type="button"
        onClick={() => onGo(target)}
        className="inline-flex items-center gap-2 rounded-full bg-primary-50 px-4 py-2 text-sm font-medium text-primary-700 transition-colors hover:bg-primary-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
      >
        Section done. Next: <span dir="auto">{title}</span>
        <span aria-hidden className="rtl:rotate-180">
          →
        </span>
      </button>
    </div>
  );
}

/** The end of the sheet: a calm "all done" once every step has an answer. */
function FinishPanel({
  left,
  submitting,
  onSubmit,
}: {
  left: number;
  submitting: boolean;
  onSubmit: () => void;
}) {
  const done = left === 0;
  return (
    <section
      className={
        done
          ? "flex flex-wrap items-center gap-4 rounded-xl bg-emerald-50/70 p-5 ring-1 ring-emerald-900/10 motion-safe:animate-rise-in"
          : "flex flex-wrap items-center gap-4 rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-900/5"
      }
    >
      {done && (
        <span className="inline-flex h-9 w-9 items-center justify-center rounded-full bg-emerald-500 text-white motion-safe:animate-check-pop">
          <CheckMark className="h-5 w-5" />
        </span>
      )}
      <div className="min-w-0 flex-1">
        <p className="font-semibold text-slate-900">
          {done ? "Nice work, every step is answered" : "Ready when you are"}
        </p>
        <p className="text-sm text-slate-600">
          {done
            ? "Look over your answers, then submit."
            : `${left} ${left === 1 ? "step has" : "steps have"} no answer yet. You can still submit.`}
        </p>
      </div>
      <Button type="button" disabled={submitting} onClick={onSubmit}>
        {submitting ? "Submitting…" : "Submit worksheet"}
      </Button>
    </section>
  );
}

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
import { ItemCard } from "./ItemCard";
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
  const submitted = isSubmitted(sheet.score);
  const canSubmit = !submitted && !sheet.window.closed;
  const passages = [...sheet.passages].sort((a, b) => {
    if (a.id === session.activePassageId) return -1;
    if (b.id === session.activePassageId) return 1;
    return 0;
  });

  const renderItem = (item: StudentItem) => (
    <ItemCard
      key={item.id}
      item={item}
      sheet={sheet}
      value={session.valueFor(item.id)}
      outcome={session.outcomes[item.id]}
      checking={session.checkingId === item.id}
      passages={sheet.passages}
      childItems={children.get(item.id)}
      onChange={session.update}
      onCheck={(id) => {
        void session.checkItem(id);
      }}
      renderChild={renderItem}
    />
  );

  const score = sheet.score;
  const title = [sheet.worksheet.code, sheet.worksheet.title]
    .filter(Boolean)
    .join(" · ");

  return (
    <PassageLinkContext.Provider value={{ openPassage: session.openPassage }}>
      <div className="mx-auto w-full max-w-6xl overflow-x-hidden">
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
              <p className="mt-1 text-sm text-slate-600">
                {score
                  ? `${formatPoints(score.points)} / ${formatPoints(score.maxPoints)}`
                  : "Not started"}
                {sheet.window.late && !sheet.window.closed && " · Late"}
                {sheet.window.closed && " · Closed"}
                {score && score.pendingCount > 0 && " · Waiting for a grade"}
              </p>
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

        {session.error && (
          <p className="mb-4 text-rose-700" role="alert">
            {session.error}
          </p>
        )}

        <div className="lg:grid lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start lg:gap-6">
          <div className="flex min-w-0 flex-col gap-4">
            {roots.map(renderItem)}
            {canSubmit && (
              <Button
                type="button"
                className="self-start"
                disabled={session.submitting}
                onClick={() => setConfirmSubmit(true)}
              >
                {session.submitting ? "Submitting…" : "Submit worksheet"}
              </Button>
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

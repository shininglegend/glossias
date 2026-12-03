import React from "react";
import Button from "~/components/ui/Button";
import { parseQuickEntry } from "~/lib/worksheets/quickentry";

export default function QuickEntryDialog({
  onClose,
  onConfirm,
}: {
  onClose: () => void;
  onConfirm: (text: string) => Promise<void>;
}) {
  const [text, setText] = React.useState("");
  const [error, setError] = React.useState<string | null>(null);
  const [busy, setBusy] = React.useState(false);
  const drafts = text.trim() ? parseQuickEntry(text) : [];

  return (
    <div
      className="fixed inset-0 z-20 flex items-start justify-center bg-black/20 p-8"
      onClick={onClose}
    >
      <div
        className="flex w-full max-w-xl flex-col gap-3 rounded-lg bg-white p-4 shadow"
        onClick={(event) => event.stopPropagation()}
      >
        <h2 className="text-base font-semibold">Quick entry</h2>
        <p className="text-sm text-slate-600">
          One item per line. A blank line, then one answer per line, fills keys
          from top to bottom.
        </p>
        <textarea
          className="min-h-40 w-full rounded-md border border-slate-300 p-2 text-sm"
          value={text}
          onChange={(event) => setText(event.target.value)}
          placeholder={"מִי שָׁמַע (1 pt)\n= Answer in a full sentence."}
        />
        <ul className="max-h-40 overflow-auto text-sm text-slate-700">
          {drafts.map((draft, index) => (
            <li key={index}>
              {draft.type}
              {draft.points ? ` · ${draft.points} pt` : ""} — {draft.summary}
            </li>
          ))}
        </ul>
        {error && <p className="text-sm text-rose-700">{error}</p>}
        <div className="flex justify-end gap-2">
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button
            type="button"
            disabled={!drafts.length || busy}
            onClick={() => {
              setBusy(true);
              onConfirm(text)
                .then(onClose)
                .catch((err: unknown) => {
                  setError(
                    err instanceof Error ? err.message : "Could not add items",
                  );
                })
                .finally(() => setBusy(false));
            }}
          >
            Add items
          </Button>
        </div>
      </div>
    </div>
  );
}

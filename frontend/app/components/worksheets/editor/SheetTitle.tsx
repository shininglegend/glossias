import React from "react";
import Button from "~/components/ui/Button";
import Input from "~/components/ui/Input";
import type { EditorSheet } from "~/lib/worksheets/editor";

/** Week and part of a code such as "7.1", in the form the backend accepts. */
export function parseCode(code: string): { week: number; part: number } | null {
  const match = /^([1-9]\d*)\.([1-9]\d*)$/.exec(code);
  if (!match) return null;
  return { week: Number(match[1]), part: Number(match[2]) };
}

/**
 * The worksheet's code and title in the editor header. When editable, a
 * click opens a small form; the rename goes through the sheet's autosave.
 */
export function SheetTitle({
  sheet,
  editable,
  codeTaken,
  onRename,
}: {
  sheet: EditorSheet;
  editable: boolean;
  /** Resolves true when another worksheet in the course has this code. */
  codeTaken: (code: string) => Promise<boolean>;
  onRename: (patch: Partial<EditorSheet>) => void;
}) {
  const [open, setOpen] = React.useState(false);
  const [code, setCode] = React.useState(sheet.code);
  const [title, setTitle] = React.useState(sheet.title ?? "");
  const [problem, setProblem] = React.useState<string | null>(null);
  const [checking, setChecking] = React.useState(false);

  const heading = (
    <h1 className="text-lg font-semibold">
      {sheet.code} <span dir="auto">{sheet.title}</span>
    </h1>
  );
  if (!editable) return heading;

  if (!open) {
    return (
      <button
        type="button"
        className="rounded-md px-1 text-left hover:bg-slate-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
        title="Rename"
        aria-label={`Rename ${sheet.code} ${sheet.title ?? ""}`.trim()}
        onClick={() => {
          setCode(sheet.code);
          setTitle(sheet.title ?? "");
          setProblem(null);
          setOpen(true);
        }}
      >
        {heading}
      </button>
    );
  }

  async function save() {
    const nextCode = code.trim();
    const nextTitle = title.trim();
    const parsed = parseCode(nextCode);
    if (!parsed) {
      setProblem('Code must be week.part, such as "7.1".');
      return;
    }
    const patch: Partial<EditorSheet> = {};
    if (nextCode !== sheet.code) {
      setChecking(true);
      let taken = false;
      try {
        taken = await codeTaken(nextCode);
      } catch {
        // The save itself still refuses a duplicate code.
      } finally {
        setChecking(false);
      }
      if (taken) {
        setProblem(`Another worksheet in this course is already ${nextCode}.`);
        return;
      }
      Object.assign(patch, { code: nextCode, ...parsed });
    }
    if (nextTitle !== (sheet.title ?? "")) patch.title = nextTitle;
    if (Object.keys(patch).length > 0) onRename(patch);
    setOpen(false);
  }

  return (
    <form
      className="flex flex-wrap items-center gap-2"
      aria-label="Rename worksheet"
      onSubmit={(event) => {
        event.preventDefault();
        void save();
      }}
      onKeyDown={(event) => {
        if (event.key === "Escape") setOpen(false);
      }}
    >
      <Input
        aria-label="Code"
        className="h-8 w-20"
        fullWidth={false}
        value={code}
        onChange={(event) => {
          setCode(event.target.value);
          setProblem(null);
        }}
      />
      <Input
        aria-label="Title"
        className="h-8 w-64"
        fullWidth={false}
        dir="auto"
        autoFocus
        value={title}
        onChange={(event) => setTitle(event.target.value)}
      />
      <Button type="submit" size="sm" disabled={checking}>
        Save
      </Button>
      <Button
        type="button"
        size="sm"
        variant="secondary"
        onClick={() => setOpen(false)}
      >
        Cancel
      </Button>
      {problem && (
        <span className="text-sm text-red-700" role="alert">
          {problem}
        </span>
      )}
    </form>
  );
}

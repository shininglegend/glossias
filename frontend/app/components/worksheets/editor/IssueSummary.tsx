import React from "react";
import type { EditorIssue, EditorItem } from "~/lib/worksheets/editor";
import { itemTitle } from "~/lib/worksheets/editor";

/** The outline's number for every item: "3" at the top, "3.2" in a group. */
export function outlineNumbers(items: EditorItem[]): Map<number, string> {
  const byPosition = (a: EditorItem, b: EditorItem) => a.position - b.position;
  const numbers = new Map<number, string>();
  items
    .filter((row) => row.parentId == null)
    .sort(byPosition)
    .forEach((top, index) => {
      numbers.set(top.id, String(index + 1));
      items
        .filter((row) => row.parentId === top.id)
        .sort(byPosition)
        .forEach((child, childIndex) =>
          numbers.set(child.id, `${index + 1}.${childIndex + 1}`),
        );
    });
  return numbers;
}

/**
 * The worksheet's error and warning counts. Clicking them lists every issue
 * with the item it belongs to; an entry opens that item, or the worksheet
 * settings for an issue of the whole worksheet.
 */
export function IssueSummary({
  errors,
  warnings,
  items,
  onItem,
  onSheet,
}: {
  errors: EditorIssue[];
  warnings: EditorIssue[];
  items: EditorItem[];
  onItem: (id: number) => void;
  onSheet: () => void;
}) {
  const [open, setOpen] = React.useState(false);
  if (errors.length === 0 && warnings.length === 0) return null;
  const numbers = outlineNumbers(items);
  const byId = new Map(items.map((row) => [row.id, row]));

  const entry = (
    issue: EditorIssue,
    kind: "error" | "warning",
    key: string,
  ) => {
    const item = issue.itemId == null ? undefined : byId.get(issue.itemId);
    const where = item
      ? `${numbers.get(item.id) ?? "?"}. ${itemTitle(item, 28) || item.type}`
      : "Worksheet settings";
    return (
      <li key={key}>
        <button
          type="button"
          className="w-full rounded px-1 py-0.5 text-left hover:bg-slate-100"
          onClick={() => (item ? onItem(item.id) : onSheet())}
        >
          <span
            aria-hidden="true"
            className={kind === "error" ? "text-rose-700" : "text-amber-800"}
          >
            {kind === "error" ? "✖ " : "⚠ "}
          </span>
          <span className="font-medium text-slate-700" dir="auto">
            {where}
          </span>
          <span className="block ps-4 text-slate-600">{issue.message}</span>
        </button>
      </li>
    );
  };

  return (
    <div className="mt-3 text-xs">
      <button
        type="button"
        className="rounded px-1 text-slate-600 hover:bg-slate-100"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        {errors.length > 0 && (
          <span className="text-rose-700">
            ✖ {errors.length} {errors.length === 1 ? "error" : "errors"}
          </span>
        )}
        {errors.length > 0 && warnings.length > 0 && " · "}
        {warnings.length > 0 && (
          <span className="text-amber-800">
            ⚠ {warnings.length} {warnings.length === 1 ? "warning" : "warnings"}
          </span>
        )}
        <span aria-hidden="true"> {open ? "▴" : "▾"}</span>
      </button>
      {open && (
        <ul className="mt-1 flex flex-col gap-0.5" aria-label="Issues">
          {errors.map((issue, index) => entry(issue, "error", `e${index}`))}
          {warnings.map((issue, index) => entry(issue, "warning", `w${index}`))}
        </ul>
      )}
    </div>
  );
}

import type { EditorIssue, IssueSlot } from "~/lib/worksheets/editor";
import { issueSlot } from "~/lib/worksheets/editor";

export interface FieldIssueSet {
  errors: EditorIssue[];
  warnings: EditorIssue[];
}

/**
 * Issues shown directly under the field they affect. A red ✖ blocks
 * publishing; an amber ⚠ does not.
 */
export function FieldIssues({
  issues,
  slot,
}: {
  issues?: FieldIssueSet;
  slot: IssueSlot;
}) {
  if (!issues) return null;
  const errors = issues.errors.filter((issue) => issueSlot(issue) === slot);
  const warnings = issues.warnings.filter((issue) => issueSlot(issue) === slot);
  if (errors.length === 0 && warnings.length === 0) return null;
  return (
    <ul className="mt-1 flex flex-col gap-0.5 text-xs">
      {errors.map((issue, index) => (
        <li key={`e${index}`} className="text-rose-700" role="alert">
          <span aria-hidden="true">✖ </span>
          {issue.message}
        </li>
      ))}
      {warnings.map((issue, index) => (
        <li key={`w${index}`} className="text-amber-800">
          <span aria-hidden="true">⚠ </span>
          {issue.message}
        </li>
      ))}
    </ul>
  );
}

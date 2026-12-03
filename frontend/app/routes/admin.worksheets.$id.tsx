import { useParams } from "react-router";
import EditorShell from "~/components/worksheets/editor/EditorShell";
import { pageMeta } from "~/lib/pageTitle";

export function meta() {
  return pageMeta("Edit worksheet");
}

export default function AdminWorksheetEditor() {
  const { id } = useParams();
  const worksheetId = Number(id);
  if (!Number.isInteger(worksheetId) || worksheetId < 1) return null;
  return (
    <div className="mx-auto max-w-6xl p-4">
      <EditorShell worksheetId={worksheetId} />
    </div>
  );
}

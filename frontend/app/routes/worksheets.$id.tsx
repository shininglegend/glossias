import { useParams } from "react-router";
import { WorksheetRunner } from "~/components/worksheets/WorksheetRunner";

export function meta() {
  return [{ title: "Worksheet | Glossias" }];
}

export default function WorksheetRoute() {
  const { id } = useParams();
  const worksheetId = Number(id);
  if (!Number.isInteger(worksheetId) || worksheetId < 1) {
    return <p className="text-rose-700">Worksheet not found.</p>;
  }
  return <WorksheetRunner worksheetId={worksheetId} />;
}

import FullBleed from "~/components/ui/FullBleed";
import { WorksheetList } from "~/components/worksheets/WorksheetList";

export function meta() {
  return [{ title: "Worksheets | Glossias" }];
}

export default function WorksheetsRoute() {
  return (
    <FullBleed>
      <WorksheetList />
    </FullBleed>
  );
}

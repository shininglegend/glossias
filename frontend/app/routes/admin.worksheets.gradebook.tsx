import Gradebook from "~/components/worksheets/Gradebook";
import { pageMeta } from "~/lib/pageTitle";

export function meta() {
  return pageMeta("Gradebook");
}

export default function AdminWorksheetGradebook() {
  return <Gradebook />;
}

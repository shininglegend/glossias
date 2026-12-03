import { useParams } from "react-router";

import ChartBuilder from "~/components/worksheets/ChartBuilder";
import { pageMeta } from "~/lib/pageTitle";

export function meta() {
  return pageMeta("Paradigm charts");
}

export default function AdminCourseCharts() {
  const { id } = useParams();
  if (!id) {
    return null;
  }
  return (
    <div className="mx-auto max-w-6xl p-4">
      <ChartBuilder courseId={id} />
    </div>
  );
}

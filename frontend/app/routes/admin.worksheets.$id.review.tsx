import { useParams } from "react-router";
import ReviewQueue from "~/components/worksheets/ReviewQueue";
import { pageMeta } from "~/lib/pageTitle";

export function meta() {
  return pageMeta("Review queue");
}

export default function AdminWorksheetReview() {
  const { id } = useParams();
  const worksheetId = Number(id);
  if (!Number.isInteger(worksheetId) || worksheetId < 1) return null;
  return (
    <div className="mx-auto max-w-4xl p-4">
      <ReviewQueue worksheetId={worksheetId} />
    </div>
  );
}

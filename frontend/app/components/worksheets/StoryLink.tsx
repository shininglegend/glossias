import { Link } from "react-router";

/** Opens the linked Glossias story on its video page, which carries the audio. */
export function StoryLink({ storyId }: { storyId?: number }) {
  if (!storyId) {
    return <p className="text-sm text-slate-600">Use your printed text.</p>;
  }
  return (
    <Link
      to={`/stories/${storyId}/video`}
      className="inline-flex h-9 items-center rounded-md border border-slate-300 bg-white px-3 text-sm font-medium text-slate-700 hover:bg-slate-50"
    >
      Open the story
    </Link>
  );
}

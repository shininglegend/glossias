import { Link } from "react-router";

/** Opens the linked Glossias story on its video page, which carries the audio. */
export function StoryLink({ storyId }: { storyId?: number }) {
  if (!storyId) {
    return <p className="text-sm text-slate-600">Use your printed text.</p>;
  }
  return (
    <Link
      to={`/stories/${storyId}/video`}
      className="inline-flex h-9 items-center gap-2 rounded-full bg-white ps-2 pe-4 text-sm font-medium text-slate-700 shadow-sm ring-1 ring-slate-900/10 transition-[background-color,box-shadow] hover:bg-slate-50 hover:shadow focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
    >
      <span
        aria-hidden
        className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-primary-500 text-[0.6rem] text-white"
      >
        ▶
      </span>
      Watch &amp; listen to the story
    </Link>
  );
}

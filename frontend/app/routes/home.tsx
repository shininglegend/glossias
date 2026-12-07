import { Show } from "@clerk/react-router";
import { StoryList } from "../components/StoryList";
import { LandingPage } from "../components/LandingPage";
import FullBleed from "~/components/ui/FullBleed";

export function meta() {
  return [
    { title: "Interactive Language Learning | Glossias" },
    {
      name: "description",
      content:
        "Learn languages through interactive stories with video, identification, translation, writing, and recall exercises",
    },
  ];
}

export default function Home() {
  return (
    <FullBleed>
      <Show when="signed-out">
        <LandingPage />
      </Show>
      <Show when="signed-in">
        <StoryList />
      </Show>
    </FullBleed>
  );
}

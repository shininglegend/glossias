import { describe, expect, it } from "vitest";
import {
  attachMedia,
  kindForURL,
  listClips,
  newOverlay,
  setClipTimes,
  setOverlays,
} from "./mediaTools";

const picture = { id: 4, kind: "image", name: "Scene" };
const clip = {
  id: 8,
  kind: "youtube",
  name: "Puppet Story",
  url: "https://youtu.be/abcdefghijk",
};

describe("attachMedia", () => {
  it("puts a picture on a group and in its stimulus", () => {
    const config = attachMedia("group", { scoring: "sum" }, picture);
    expect(config.image_media_id).toBe(4);
    expect(listClips(config)).toMatchObject([
      { mediaId: 4, kind: "image", alt: "Scene" },
    ]);
  });

  it("keeps a YouTube address on the embedded clip", () => {
    const config = attachMedia(
      "response",
      { language: "en", size: "word" },
      clip,
    );
    expect(listClips(config)[0]).toMatchObject({
      mediaId: 8,
      kind: "video",
      url: clip.url,
    });
  });

  it("fills the first task checkbox and the first choice option", () => {
    const task = attachMedia(
      "task",
      { boxes: 1, checks: [{ id: "done", label: doc("Watch") }] },
      { id: 3, kind: "video", name: "Film" },
    );
    expect((task.checks as { media_id: number }[])[0].media_id).toBe(3);

    const choice = attachMedia(
      "choice",
      { multi: false, options: [{ id: "a" }, { id: "b" }] },
      picture,
    );
    expect(
      (choice.options as { image_media_id: number }[])[0].image_media_id,
    ).toBe(4);
  });
});

describe("trim and overlays", () => {
  it("sets start and end on the clip and drops an empty end", () => {
    const attached = attachMedia("duration", {}, clip);
    const trimmed = setClipTimes(attached, 8, 12, 40);
    expect(listClips(trimmed)[0]).toMatchObject({ start: 12, end: 40 });
    const cleared = setClipTimes(trimmed, 8, 0, undefined);
    expect(listClips(cleared)[0].start).toBeUndefined();
    expect(listClips(cleared)[0].end).toBeUndefined();
  });

  it("stores picture marks as data and removes them when the list is empty", () => {
    const attached = attachMedia("instruction", {}, picture);
    const mark = newOverlay("negation", 0.4, 0.5);
    const marked = setOverlays(attached, 4, [mark]);
    expect(listClips(marked)[0].overlays).toEqual([mark]);
    expect(listClips(setOverlays(marked, 4, []))[0].overlays).toEqual([]);
  });
});

describe("kindForURL", () => {
  it("recognizes YouTube and Populi", () => {
    expect(kindForURL("https://www.youtube.com/watch?v=abc")).toBe("youtube");
    expect(kindForURL("https://school.populiweb.com/lesson")).toBe("populi");
    expect(kindForURL("https://example.com/notes")).toBe("link");
  });
});

function doc(text: string) {
  return {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: [{ type: "text", text, lang: "en" }],
      },
    ],
  };
}

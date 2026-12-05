import { useMemo } from "react";
import {
  HIDDEN_CANTILLATION,
  HIDDEN_VOWELS,
} from "~/lib/worksheets/student/passage";
import { useWorksheetRequest } from "~/services/worksheetRequest";
import type { PassageLine } from "~/types/worksheetStudent";

export type { PassageLine };

export interface LibraryMedia {
  id: number;
  courseId: number;
  name: string;
  kind: string;
  url?: string;
  bucket?: string;
  filePath?: string;
  storyId?: number;
  missing: boolean;
}

export interface LibraryPassage {
  id: number;
  courseId: number;
  name: string;
  storyId?: number;
  lines?: PassageLine[];
  languageCode: string;
  numbering: "digit" | "hebrew";
  showVowels: boolean;
  showCantillation: boolean;
}

export interface LegendEntry {
  id: number;
  courseId: number;
  name: string;
  kind: "character" | "symbol" | "person_cue";
  label: string;
  mediaId?: number;
  position: number;
}

export interface StoryLink {
  id: number;
  code: string;
  week: number;
  part: number;
  title?: string;
  languageCode: string;
  storyId?: number;
  version: number;
}

export interface CourseStory {
  id: number;
  week: number;
  day: string;
  title: string;
}

export interface CourseLibrary {
  media: LibraryMedia[];
  missing: LibraryMedia[];
  passages: LibraryPassage[];
  legend: LegendEntry[];
  worksheets: StoryLink[];
  stories: CourseStory[];
}

export interface MediaMatch {
  fileName: string;
  mediaId?: number;
  name?: string;
  kind?: string;
  status: "matched" | "filled" | "unmatched" | "ambiguous";
}

export const MEDIA_KINDS = [
  "youtube",
  "populi",
  "video",
  "audio",
  "image",
  "flashcards",
  "reading",
  "link",
  "glossias_story",
] as const;

export function useWorksheetLibraryApi() {
  const send = useWorksheetRequest();

  return useMemo(
    () => ({
      getLibrary: (courseId: number) =>
        send<CourseLibrary>(
          `/api/admin/worksheets/library?course_id=${courseId}`,
        ),
      createMedia: (body: {
        courseId: number;
        name: string;
        kind: string;
        url?: string;
        storyId?: number;
      }) =>
        send<LibraryMedia>("/api/admin/worksheets/library/media", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        }),
      updateMedia: (
        id: number,
        body: {
          courseId: number;
          name: string;
          kind: string;
          url?: string;
          storyId?: number | null;
          clearFile?: boolean;
        },
      ) =>
        send<LibraryMedia>(`/api/admin/worksheets/library/media/${id}`, {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        }),
      deleteMedia: (courseId: number, id: number) =>
        send<void>(
          `/api/admin/worksheets/library/media/${id}?course_id=${courseId}`,
          { method: "DELETE" },
        ),
      matchFiles: (courseId: number, files: string[]) =>
        send<{ matches: MediaMatch[] }>(
          "/api/admin/worksheets/library/media/match",
          {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ courseId, files }),
          },
        ),
      requestUpload: (courseId: number, mediaId: number, fileName: string) =>
        send<{ uploadUrl: string; filePath: string; fileBucket: string }>(
          `/api/admin/worksheets/library/media/${mediaId}/upload?course_id=${courseId}`,
          {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ fileName }),
          },
        ),
      confirmFile: (
        courseId: number,
        mediaId: number,
        filePath: string,
        fileBucket: string,
      ) =>
        send<LibraryMedia>(
          `/api/admin/worksheets/library/media/${mediaId}/file?course_id=${courseId}`,
          {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ filePath, fileBucket }),
          },
        ),
      mediaURL: (courseId: number, mediaId: number) =>
        send<{ url: string }>(
          `/api/admin/worksheets/library/media/${mediaId}/url?course_id=${courseId}`,
        ),
      uploadFile: async (
        courseId: number,
        file: File,
        opts?: { mediaId?: number; name?: string; kind?: string },
      ) => {
        let mediaId = opts?.mediaId;
        if (!mediaId) {
          const created = await send<LibraryMedia>(
            "/api/admin/worksheets/library/media",
            {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({
                courseId,
                name: opts?.name || mediaNameFromFile(file.name),
                kind: opts?.kind || kindForFile(file.name),
              }),
            },
          );
          mediaId = created.id;
        }
        const minted = await send<{
          uploadUrl: string;
          filePath: string;
          fileBucket: string;
        }>(
          `/api/admin/worksheets/library/media/${mediaId}/upload?course_id=${courseId}`,
          {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ fileName: file.name }),
          },
        );
        const uploaded = await fetch(minted.uploadUrl, {
          method: "PUT",
          body: file,
          headers: {
            "Content-Type": file.type || "application/octet-stream",
          },
        });
        if (!uploaded.ok) throw new Error(`Upload failed for ${file.name}`);
        return send<LibraryMedia>(
          `/api/admin/worksheets/library/media/${mediaId}/file?course_id=${courseId}`,
          {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              filePath: minted.filePath,
              fileBucket: minted.fileBucket,
            }),
          },
        );
      },
      savePassage: (
        body: {
          courseId: number;
          name: string;
          languageCode: string;
          storyId?: number;
          text?: string;
          fromStory?: boolean;
          numbering: string;
          showVowels: boolean;
          showCantillation: boolean;
        },
        id?: number,
      ) =>
        send<LibraryPassage>(
          id
            ? `/api/admin/worksheets/library/passages/${id}`
            : "/api/admin/worksheets/library/passages",
          {
            method: id ? "PUT" : "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(body),
          },
        ),
      deletePassage: (courseId: number, id: number) =>
        send<void>(
          `/api/admin/worksheets/library/passages/${id}?course_id=${courseId}`,
          { method: "DELETE" },
        ),
      saveLegend: (
        body: {
          courseId: number;
          name: string;
          kind: LegendEntry["kind"];
          label: string;
          mediaId?: number;
          position?: number;
        },
        id?: number,
      ) =>
        send<LegendEntry>(
          id
            ? `/api/admin/worksheets/library/legend/${id}`
            : "/api/admin/worksheets/library/legend",
          {
            method: id ? "PUT" : "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(body),
          },
        ),
      deleteLegend: (courseId: number, id: number) =>
        send<void>(
          `/api/admin/worksheets/library/legend/${id}?course_id=${courseId}`,
          { method: "DELETE" },
        ),
      legendDefaults: (courseId: number) =>
        send<LegendEntry[]>("/api/admin/worksheets/library/legend/defaults", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ courseId }),
        }),
      setStory: (
        worksheetId: number,
        courseId: number,
        storyId: number | null,
        version: number,
      ) =>
        send<StoryLink>(
          `/api/admin/worksheets/library/worksheets/${worksheetId}/story`,
          {
            method: "PUT",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              courseId,
              storyId: storyId ?? undefined,
              version,
            }),
          },
        ),
    }),
    [send],
  );
}

export function kindForFile(name: string): string {
  const ext = name.slice(name.lastIndexOf(".")).toLowerCase();
  if ([".mp3", ".m4a", ".wav", ".ogg", ".aac"].includes(ext)) return "audio";
  if ([".mp4", ".webm", ".mov"].includes(ext)) return "video";
  if ([".jpg", ".jpeg", ".png", ".gif", ".webp"].includes(ext)) return "image";
  if (ext === ".pdf") return "reading";
  if (ext === ".apkg") return "flashcards";
  return "reading";
}

export function mediaNameFromFile(name: string): string {
  const base = name.split(/[/\\]/).pop() ?? name;
  const dot = base.lastIndexOf(".");
  const stem = dot > 0 ? base.slice(0, dot) : base;
  return stem.replaceAll("_", " ").replace(/\s+/g, " ").trim();
}

// Hides the mark categories the passage view is set to hide. Dagesh and
// shin/sin dots stay. Ranges match WORKSHEETS.md "Graded marks".
export function stripDisplayMarks(
  text: string,
  showVowels: boolean,
  showCantillation: boolean,
): string {
  let out = text;
  if (!showCantillation) out = out.replace(HIDDEN_CANTILLATION, "");
  if (!showVowels) out = out.replace(HIDDEN_VOWELS, "");
  return out;
}

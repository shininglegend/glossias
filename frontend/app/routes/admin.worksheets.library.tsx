import React from "react";
import CourseSelector from "~/components/ui/CourseSelector";
import { useSelectedCourse } from "~/lib/selectedCourse";
import Button from "~/components/ui/Button";
import Input from "~/components/ui/Input";
import Textarea from "~/components/ui/Textarea";
import Label from "~/components/ui/Label";
import Badge from "~/components/ui/Badge";
import { Card, CardContent, CardHeader } from "~/components/ui/Card";
import { pageMeta } from "~/lib/pageTitle";
import {
  kindForFile,
  mediaNameFromFile,
  stripDisplayMarks,
  useWorksheetLibraryApi,
  MEDIA_KINDS,
  type CourseLibrary,
  type CourseStory,
  type LegendEntry,
  type LibraryMedia,
  type LibraryPassage,
  type PassageLine,
  type StoryLink,
} from "~/services/worksheetLibraryApi";

export function meta() {
  return pageMeta("Worksheet libraries");
}

const TABS = ["Media", "Missing", "Passages", "Legend", "Stories"] as const;
type Tab = (typeof TABS)[number];

const selectClass =
  "w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500";

export default function WorksheetLibraryPage() {
  const api = useWorksheetLibraryApi();
  const [courseId, setCourseId] = useSelectedCourse();
  const [tab, setTab] = React.useState<Tab>("Media");
  const [library, setLibrary] = React.useState<CourseLibrary | null>(null);
  const [error, setError] = React.useState<string | null>(null);
  const [busy, setBusy] = React.useState(false);
  const [notice, setNotice] = React.useState<string | null>(null);

  const load = React.useCallback(
    async (id: number) => {
      setBusy(true);
      try {
        setLibrary(await api.getLibrary(id));
        setError(null);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Could not load the library",
        );
      } finally {
        setBusy(false);
      }
    },
    [api],
  );

  React.useEffect(() => {
    if (courseId) {
      void load(courseId);
    } else {
      setLibrary(null);
    }
  }, [courseId, load]);

  async function run(action: () => Promise<unknown>) {
    if (!courseId) return;
    setBusy(true);
    setNotice(null);
    try {
      await action();
      await load(courseId);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="max-w-6xl mx-auto px-4 py-6">
      <h1 className="text-2xl font-semibold text-slate-900">
        Worksheet libraries
      </h1>
      <div className="mt-4 max-w-md">
        <CourseSelector value={courseId} onChange={setCourseId} required />
      </div>
      {error && <p className="mt-3 text-sm text-rose-700">{error}</p>}
      {notice && <p className="mt-3 text-sm text-slate-600">{notice}</p>}
      {courseId && library && (
        <>
          <div className="mt-4 flex flex-wrap gap-2" role="tablist">
            {TABS.map((name) => (
              <Button
                key={name}
                type="button"
                variant={tab === name ? "primary" : "secondary"}
                size="sm"
                onClick={() => setTab(name)}
              >
                {name}
                {name === "Missing" ? ` (${library.missing.length})` : ""}
              </Button>
            ))}
          </div>
          <div className="mt-4">
            {tab === "Media" || tab === "Missing" ? (
              <MediaPanel
                courseId={courseId}
                items={tab === "Missing" ? library.missing : library.media}
                stories={library.stories}
                missingOnly={tab === "Missing"}
                busy={busy}
                onRun={run}
                onNotice={setNotice}
              />
            ) : null}
            {tab === "Passages" ? (
              <PassagePanel
                courseId={courseId}
                passages={library.passages}
                stories={library.stories}
                busy={busy}
                onRun={run}
              />
            ) : null}
            {tab === "Legend" ? (
              <LegendPanel
                courseId={courseId}
                entries={library.legend}
                images={library.media.filter((item) => item.kind === "image")}
                busy={busy}
                onRun={run}
              />
            ) : null}
            {tab === "Stories" ? (
              <StoryPanel
                courseId={courseId}
                worksheets={library.worksheets}
                stories={library.stories}
                busy={busy}
                onRun={run}
              />
            ) : null}
          </div>
        </>
      )}
    </main>
  );
}

function MediaPanel({
  courseId,
  items,
  stories,
  missingOnly,
  busy,
  onRun,
  onNotice,
}: {
  courseId: number;
  items: LibraryMedia[];
  stories: CourseStory[];
  missingOnly: boolean;
  busy: boolean;
  onRun: (action: () => Promise<unknown>) => Promise<void>;
  onNotice: (message: string | null) => void;
}) {
  const api = useWorksheetLibraryApi();
  const fileRef = React.useRef<HTMLInputElement>(null);
  const recorder = React.useRef<MediaRecorder | null>(null);
  const [dragOver, setDragOver] = React.useState(false);
  const [recording, setRecording] = React.useState(false);
  const [name, setName] = React.useState("");
  const [kind, setKind] = React.useState<string>("audio");
  const [url, setUrl] = React.useState("");
  const [storyId, setStoryId] = React.useState<number | undefined>();

  async function uploadFiles(files: File[]) {
    if (files.length === 0) return;
    await onRun(async () => {
      const { matches } = await api.matchFiles(
        courseId,
        files.map((file) => file.name),
      );
      const byName = new Map(files.map((file) => [file.name, file]));
      const skipped: string[] = [];
      for (const match of matches) {
        const file = byName.get(match.fileName);
        if (!file) continue;
        let mediaId = match.mediaId;
        if (match.status === "unmatched") {
          const created = await api.createMedia({
            courseId,
            name: mediaNameFromFile(file.name),
            kind: kindForFile(file.name),
          });
          mediaId = created.id;
        } else if (match.status !== "matched" || !mediaId) {
          skipped.push(`${match.fileName} (${match.status})`);
          continue;
        }
        const minted = await api.requestUpload(courseId, mediaId, file.name);
        const uploaded = await fetch(minted.uploadUrl, {
          method: "PUT",
          body: file,
          headers: { "Content-Type": file.type || "application/octet-stream" },
        });
        if (!uploaded.ok) {
          throw new Error(`Upload failed for ${file.name}`);
        }
        await api.confirmFile(
          courseId,
          mediaId,
          minted.filePath,
          minted.fileBucket,
        );
      }
      onNotice(
        skipped.length ? `Left as they are: ${skipped.join(", ")}` : null,
      );
    });
  }

  async function toggleRecording() {
    if (recorder.current && recording) {
      recorder.current.stop();
      setRecording(false);
      return;
    }
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    const mime = MediaRecorder.isTypeSupported("audio/webm")
      ? "audio/webm"
      : "";
    const rec = mime
      ? new MediaRecorder(stream, { mimeType: mime })
      : new MediaRecorder(stream);
    const chunks: Blob[] = [];
    rec.ondataavailable = (event) => {
      if (event.data.size > 0) chunks.push(event.data);
    };
    rec.onstop = () => {
      stream.getTracks().forEach((track) => track.stop());
      const type = rec.mimeType || "audio/webm";
      const extension = type.includes("mp4") ? "m4a" : "webm";
      const file = new File(chunks, `recording.${extension}`, { type });
      void onRun(() =>
        api.uploadFile(courseId, file, {
          kind: "audio",
          name: `Recording ${Date.now()}`,
        }),
      );
    };
    recorder.current = rec;
    rec.start();
    setRecording(true);
  }

  return (
    <div className="space-y-4">
      <Card>
        <CardHeader>
          <button
            type="button"
            className={[
              "w-full rounded-md border border-dashed px-4 py-8 text-sm text-slate-600",
              dragOver
                ? "border-primary-500 bg-primary-50"
                : "border-slate-300",
            ].join(" ")}
            onClick={() => fileRef.current?.click()}
            onDragOver={(event) => {
              event.preventDefault();
              setDragOver(true);
            }}
            onDragLeave={() => setDragOver(false)}
            onDrop={(event) => {
              event.preventDefault();
              setDragOver(false);
              void uploadFiles(Array.from(event.dataTransfer.files));
            }}
          >
            Drop files to fill matching names
          </button>
          <input
            ref={fileRef}
            type="file"
            multiple
            className="hidden"
            onChange={(event) => {
              void uploadFiles(Array.from(event.target.files ?? []));
              event.target.value = "";
            }}
          />
          <div className="px-4 pb-4">
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={busy}
              onClick={() => void toggleRecording()}
            >
              {recording ? "Stop recording" : "Record audio"}
            </Button>
          </div>
        </CardHeader>
        {!missingOnly && (
          <CardContent>
            <form
              className="grid gap-3 sm:grid-cols-2"
              onSubmit={(event) => {
                event.preventDefault();
                void onRun(() =>
                  api.createMedia({
                    courseId,
                    name: name.trim(),
                    kind,
                    url: url.trim() || undefined,
                    storyId,
                  }),
                );
              }}
            >
              <Field label="Name">
                <Input
                  value={name}
                  onChange={(event) => setName(event.target.value)}
                  required
                />
              </Field>
              <Field label="Kind">
                <KindSelect value={kind} onChange={setKind} />
              </Field>
              <Field label="URL">
                <Input
                  value={url}
                  onChange={(event) => setUrl(event.target.value)}
                />
              </Field>
              <Field label="Story">
                <StorySelect
                  stories={stories}
                  value={storyId}
                  onChange={setStoryId}
                />
              </Field>
              <div className="sm:col-span-2">
                <Button type="submit" disabled={busy}>
                  Add media
                </Button>
              </div>
            </form>
          </CardContent>
        )}
      </Card>
      <ul className="space-y-2">
        {items.map((item) => (
          <MediaRow
            key={item.id}
            courseId={courseId}
            item={item}
            stories={stories}
            busy={busy}
            onRun={onRun}
          />
        ))}
      </ul>
    </div>
  );
}

function MediaRow({
  courseId,
  item,
  stories,
  busy,
  onRun,
}: {
  courseId: number;
  item: LibraryMedia;
  stories: CourseStory[];
  busy: boolean;
  onRun: (action: () => Promise<unknown>) => Promise<void>;
}) {
  const api = useWorksheetLibraryApi();
  const [url, setUrl] = React.useState(item.url ?? "");
  const [over, setOver] = React.useState(false);
  const [storyId, setStoryId] = React.useState<number | undefined>(
    item.storyId,
  );

  React.useEffect(() => {
    setUrl(item.url ?? "");
    setStoryId(item.storyId);
  }, [item.url, item.storyId]);

  return (
    <li
      className={[
        "rounded-lg border bg-white p-3",
        over ? "border-primary-500" : "border-slate-200",
      ].join(" ")}
      onDragOver={(event) => {
        if (event.dataTransfer.types.includes("Files")) {
          event.preventDefault();
          setOver(true);
        }
      }}
      onDragLeave={() => setOver(false)}
      onDrop={(event) => {
        const file = event.dataTransfer.files[0];
        setOver(false);
        if (!file) return;
        event.preventDefault();
        void onRun(() => api.uploadFile(courseId, file, { mediaId: item.id }));
      }}
    >
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-medium text-slate-900">{item.name}</span>
        <Badge variant={item.missing ? "warning" : "success"}>
          {item.missing ? "Missing" : item.kind}
        </Badge>
      </div>
      <div className="mt-2 grid gap-2 sm:grid-cols-[1fr_12rem_auto_auto]">
        <Input
          value={url}
          placeholder="YouTube, Populi, or other link"
          onChange={(event) => setUrl(event.target.value)}
        />
        <StorySelect stories={stories} value={storyId} onChange={setStoryId} />
        <Button
          type="button"
          size="sm"
          disabled={busy}
          onClick={() =>
            void onRun(() =>
              api.updateMedia(item.id, {
                courseId,
                name: item.name,
                kind: item.kind,
                url,
                storyId: storyId ?? null,
              }),
            )
          }
        >
          Save
        </Button>
        <Button
          type="button"
          size="sm"
          variant="danger"
          disabled={busy}
          onClick={() => void onRun(() => api.deleteMedia(courseId, item.id))}
        >
          Delete
        </Button>
      </div>
    </li>
  );
}

function PassagePanel({
  courseId,
  passages,
  stories,
  busy,
  onRun,
}: {
  courseId: number;
  passages: LibraryPassage[];
  stories: CourseStory[];
  busy: boolean;
  onRun: (action: () => Promise<unknown>) => Promise<void>;
}) {
  const api = useWorksheetLibraryApi();
  const [editing, setEditing] = React.useState<LibraryPassage | null>(null);
  const [name, setName] = React.useState("");
  const [language, setLanguage] = React.useState("he");
  const [numbering, setNumbering] = React.useState<"digit" | "hebrew">("digit");
  const [showVowels, setShowVowels] = React.useState(true);
  const [showCantillation, setShowCantillation] = React.useState(false);
  const [source, setSource] = React.useState<"paste" | "story">("paste");
  const [text, setText] = React.useState("");
  const [storyId, setStoryId] = React.useState<number | undefined>();

  function edit(passage: LibraryPassage) {
    setEditing(passage);
    setName(passage.name);
    setLanguage(passage.languageCode);
    setNumbering(passage.numbering);
    setShowVowels(passage.showVowels);
    setShowCantillation(passage.showCantillation);
    setStoryId(passage.storyId);
    const lines = passage.lines ?? [];
    setText(lines.map((line) => line.text).join("\n"));
    setSource(passage.storyId && lines.length === 0 ? "story" : "paste");
  }

  function reset() {
    setEditing(null);
    setName("");
    setText("");
    setStoryId(undefined);
    setSource("paste");
  }

  const previewLines: PassageLine[] = editing?.lines ?? [];
  const dir = language === "he" ? "rtl" : "ltr";

  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <h2 className="font-medium">
            {editing ? "Edit passage" : "New passage"}
          </h2>
        </CardHeader>
        <CardContent>
          <form
            className="space-y-3"
            onSubmit={(event) => {
              event.preventDefault();
              void onRun(async () => {
                await api.savePassage(
                  {
                    courseId,
                    name: name.trim(),
                    languageCode: language,
                    storyId,
                    numbering,
                    showVowels,
                    showCantillation,
                    ...(source === "story" ? { fromStory: true } : { text }),
                  },
                  editing?.id,
                );
                reset();
              });
            }}
          >
            <Field label="Name">
              <Input
                value={name}
                onChange={(event) => setName(event.target.value)}
                required
              />
            </Field>
            <div className="grid grid-cols-2 gap-3">
              <Field label="Language">
                <select
                  className={selectClass}
                  value={language}
                  onChange={(event) => setLanguage(event.target.value)}
                >
                  <option value="he">Hebrew</option>
                  <option value="grc">Greek</option>
                </select>
              </Field>
              <Field label="Line numbers">
                <select
                  className={selectClass}
                  value={numbering}
                  onChange={(event) =>
                    setNumbering(event.target.value as "digit" | "hebrew")
                  }
                >
                  <option value="digit">1, 2, 3</option>
                  <option value="hebrew">א, ב, ג</option>
                </select>
              </Field>
            </div>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="radio"
                checked={source === "paste"}
                onChange={() => setSource("paste")}
              />
              Paste
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="radio"
                checked={source === "story"}
                onChange={() => setSource("story")}
              />
              Glossias story
            </label>
            {source === "paste" ? (
              <Textarea
                rows={8}
                value={text}
                onChange={(event) => setText(event.target.value)}
                dir={dir}
              />
            ) : (
              <StorySelect
                stories={stories}
                value={storyId}
                onChange={setStoryId}
              />
            )}
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={showVowels}
                onChange={(event) => setShowVowels(event.target.checked)}
              />
              Vowels
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={showCantillation}
                onChange={(event) => setShowCantillation(event.target.checked)}
              />
              Cantillation
            </label>
            <div className="flex gap-2">
              <Button type="submit" disabled={busy}>
                Save passage
              </Button>
              {editing && (
                <Button type="button" variant="secondary" onClick={reset}>
                  Cancel
                </Button>
              )}
            </div>
          </form>
        </CardContent>
      </Card>
      <div className="space-y-3">
        <ul className="space-y-2">
          {passages.map((passage) => (
            <li
              key={passage.id}
              className="rounded-lg border border-slate-200 bg-white p-3"
            >
              <div className="flex items-center justify-between gap-2">
                <button
                  type="button"
                  className="text-left font-medium"
                  onClick={() => edit(passage)}
                >
                  {passage.name}
                </button>
                <Button
                  type="button"
                  size="sm"
                  variant="danger"
                  disabled={busy}
                  onClick={() =>
                    void onRun(() => api.deletePassage(courseId, passage.id))
                  }
                >
                  Delete
                </Button>
              </div>
              {(passage.lines ?? []).length > 0 && (
                <ol
                  className="mt-2 space-y-1 text-sm"
                  dir={passage.languageCode === "he" ? "rtl" : "ltr"}
                  lang={passage.languageCode}
                >
                  {(passage.lines ?? []).map((line) => (
                    <li key={`${passage.id}-${line.label}`}>
                      <span className="mr-2 text-slate-500">{line.label}</span>
                      {stripDisplayMarks(
                        line.text,
                        passage.showVowels,
                        passage.showCantillation,
                      )}
                    </li>
                  ))}
                </ol>
              )}
            </li>
          ))}
        </ul>
        {previewLines.length > 0 && (
          <Card>
            <CardContent>
              <ol className="space-y-2">
                {previewLines.map((line) => (
                  <li
                    key={line.label}
                    className="flex gap-3"
                    dir={dir}
                    lang={language}
                  >
                    <span className="w-8 shrink-0 text-slate-500">
                      {line.label}
                    </span>
                    <span>
                      {stripDisplayMarks(
                        line.text,
                        showVowels,
                        showCantillation,
                      )}
                    </span>
                  </li>
                ))}
              </ol>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}

function LegendPanel({
  courseId,
  entries,
  images,
  busy,
  onRun,
}: {
  courseId: number;
  entries: LegendEntry[];
  images: LibraryMedia[];
  busy: boolean;
  onRun: (action: () => Promise<unknown>) => Promise<void>;
}) {
  const api = useWorksheetLibraryApi();
  const [name, setName] = React.useState("");
  const [label, setLabel] = React.useState("");
  const [kind, setKind] = React.useState<LegendEntry["kind"]>("character");
  const [mediaId, setMediaId] = React.useState<number | undefined>();

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          variant="secondary"
          disabled={busy}
          onClick={() =>
            void onRun(() => api.legendDefaults(courseId).then(() => undefined))
          }
        >
          Add person cues and characters
        </Button>
      </div>
      <Card>
        <CardContent>
          <form
            className="grid gap-3 sm:grid-cols-2"
            onSubmit={(event) => {
              event.preventDefault();
              void onRun(async () => {
                await api.saveLegend({
                  courseId,
                  name: name.trim(),
                  kind,
                  label: label.trim(),
                  mediaId,
                });
                setName("");
                setLabel("");
                setMediaId(undefined);
              });
            }}
          >
            <Field label="Name">
              <Input
                value={name}
                onChange={(event) => setName(event.target.value)}
                required
              />
            </Field>
            <Field label="Label">
              <Input
                value={label}
                onChange={(event) => setLabel(event.target.value)}
                required
              />
            </Field>
            <Field label="Kind">
              <select
                className={selectClass}
                value={kind}
                onChange={(event) =>
                  setKind(event.target.value as LegendEntry["kind"])
                }
              >
                <option value="character">Character</option>
                <option value="symbol">Symbol</option>
                <option value="person_cue">Person cue</option>
              </select>
            </Field>
            <Field label="Image">
              <select
                className={selectClass}
                value={mediaId ?? ""}
                onChange={(event) =>
                  setMediaId(
                    event.target.value ? Number(event.target.value) : undefined,
                  )
                }
              >
                <option value="">None</option>
                {images.map((image) => (
                  <option key={image.id} value={image.id}>
                    {image.name}
                  </option>
                ))}
              </select>
            </Field>
            <div>
              <Button type="submit" disabled={busy}>
                Add to legend
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>
      <ul className="space-y-2">
        {entries.map((entry) => (
          <li
            key={entry.id}
            className="flex items-center justify-between gap-2 rounded-lg border border-slate-200 bg-white p-3"
          >
            <span>
              <span className="font-medium">{entry.name}</span>
              <span className="ml-2 text-sm text-slate-500">{entry.label}</span>
              <Badge className="ml-2">{entry.kind}</Badge>
            </span>
            <Button
              type="button"
              size="sm"
              variant="danger"
              disabled={busy}
              onClick={() =>
                void onRun(() => api.deleteLegend(courseId, entry.id))
              }
            >
              Delete
            </Button>
          </li>
        ))}
      </ul>
    </div>
  );
}

function StoryPanel({
  courseId,
  worksheets,
  stories,
  busy,
  onRun,
}: {
  courseId: number;
  worksheets: StoryLink[];
  stories: CourseStory[];
  busy: boolean;
  onRun: (action: () => Promise<unknown>) => Promise<void>;
}) {
  const api = useWorksheetLibraryApi();
  return (
    <ul className="space-y-2">
      {worksheets.map((sheet) => (
        <StoryRow
          key={sheet.id}
          sheet={sheet}
          stories={stories}
          busy={busy}
          onSave={(storyId) =>
            onRun(() =>
              api
                .setStory(sheet.id, courseId, storyId, sheet.version)
                .then(() => undefined),
            )
          }
        />
      ))}
    </ul>
  );
}

function StoryRow({
  sheet,
  stories,
  busy,
  onSave,
}: {
  sheet: StoryLink;
  stories: CourseStory[];
  busy: boolean;
  onSave: (storyId: number | null) => Promise<void>;
}) {
  const [storyId, setStoryId] = React.useState<number | undefined>(
    sheet.storyId,
  );
  React.useEffect(() => setStoryId(sheet.storyId), [sheet.storyId]);
  return (
    <li className="grid items-center gap-2 rounded-lg border border-slate-200 bg-white p-3 sm:grid-cols-[8rem_1fr_auto]">
      <span className="font-medium">{sheet.code}</span>
      <StorySelect stories={stories} value={storyId} onChange={setStoryId} />
      <Button
        type="button"
        size="sm"
        disabled={busy}
        onClick={() => void onSave(storyId ?? null)}
      >
        Save link
      </Button>
    </li>
  );
}

function Field({
  label,
  children,
}: {
  label: string;
  children: React.ReactNode;
}) {
  return (
    <label className="block">
      <Label className="mb-1">{label}</Label>
      {children}
    </label>
  );
}

function KindSelect({
  value,
  onChange,
}: {
  value: string;
  onChange: (kind: string) => void;
}) {
  return (
    <select
      className={selectClass}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    >
      {MEDIA_KINDS.map((kind) => (
        <option key={kind} value={kind}>
          {kind}
        </option>
      ))}
    </select>
  );
}

function StorySelect({
  stories,
  value,
  onChange,
}: {
  stories: CourseStory[];
  value: number | undefined;
  onChange: (id: number | undefined) => void;
}) {
  return (
    <select
      className={selectClass}
      value={value ?? ""}
      onChange={(event) =>
        onChange(event.target.value ? Number(event.target.value) : undefined)
      }
    >
      <option value="">No story</option>
      {stories.map((story) => (
        <option key={story.id} value={story.id}>
          {story.week}
          {story.day} {story.title}
        </option>
      ))}
    </select>
  );
}

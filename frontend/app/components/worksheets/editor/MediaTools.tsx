import React from "react";
import Button from "~/components/ui/Button";
import Input from "~/components/ui/Input";
import type { EditorItem } from "~/lib/worksheets/editor";
import {
  PERSON_CUES,
  attachMedia,
  kindForURL,
  listClips,
  newOverlay,
  setClipTimes,
  setOverlays,
  type AttachedMedia,
  type Overlay,
  type OverlayKind,
} from "~/lib/worksheets/mediaTools";
import {
  useWorksheetLibraryApi,
  type LibraryMedia,
} from "~/services/worksheetLibraryApi";
import { PictureOverlays } from "../PictureOverlays";

const STAMPS: { kind: OverlayKind; label: string }[] = [
  { kind: "circle", label: "Circle" },
  { kind: "arrow", label: "Arrow" },
  { kind: "negation", label: "Negation" },
  { kind: "person_cue", label: "Person cue" },
];

export function MediaTools({
  item,
  courseId,
  onConfig,
}: {
  item: EditorItem;
  courseId: number;
  onConfig: (config: Record<string, unknown>) => void;
}) {
  const api = useWorksheetLibraryApi();
  const [link, setLink] = React.useState("");
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);
  const [over, setOver] = React.useState(false);
  const [tool, setTool] = React.useState<OverlayKind>("circle");
  const [cue, setCue] = React.useState("2ms");
  const [recording, setRecording] = React.useState(false);
  const recorder = React.useRef<MediaRecorder | null>(null);
  const fileRef = React.useRef<HTMLInputElement>(null);
  const clips = listClips(item.config);
  const image = [...clips].reverse().find((clip) => clip.kind === "image");

  async function run(action: () => Promise<Record<string, unknown>>) {
    setBusy(true);
    setError(null);
    try {
      onConfig(await action());
    } catch (err) {
      setError(err instanceof Error ? err.message : "Upload failed");
    } finally {
      setBusy(false);
    }
  }

  async function addFile(file: File, kind?: string) {
    await run(async () => {
      const saved = await api.uploadFile(courseId, file, {
        kind,
        name:
          kind === "audio" && file.name.startsWith("recording")
            ? `Recording ${Date.now()}`
            : undefined,
      });
      return attachMedia(item.type, item.config, attached(saved));
    });
  }

  return (
    <div className="flex flex-col gap-2 border-t border-slate-200 pt-3">
      <button
        type="button"
        className={[
          "rounded-md border border-dashed px-3 py-4 text-sm text-slate-600",
          over ? "border-primary-500 bg-primary-50" : "border-slate-300",
        ].join(" ")}
        onClick={() => fileRef.current?.click()}
        onDragOver={(event) => {
          event.preventDefault();
          setOver(true);
        }}
        onDragLeave={() => setOver(false)}
        onDrop={(event) => {
          event.preventDefault();
          setOver(false);
          const file = event.dataTransfer.files[0];
          if (file) void addFile(file);
        }}
      >
        Drop an image, audio, or video
      </button>
      <input
        ref={fileRef}
        type="file"
        accept="image/*,audio/*,video/*"
        className="hidden"
        onChange={(event) => {
          const file = event.target.files?.[0];
          if (file) void addFile(file);
          event.target.value = "";
        }}
      />
      <form
        className="flex gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          const url = link.trim();
          if (!url) return;
          void run(async () => {
            const saved = await api.createMedia({
              courseId,
              name: url,
              kind: kindForURL(url),
              url,
            });
            return attachMedia(item.type, item.config, attached(saved));
          });
          setLink("");
        }}
      >
        <Input
          value={link}
          placeholder="YouTube or Populi link"
          onChange={(event) => setLink(event.target.value)}
        />
        <Button type="submit" size="sm" disabled={busy || !link.trim()}>
          Embed
        </Button>
      </form>
      <Button
        type="button"
        size="sm"
        variant="outline"
        disabled={busy}
        onClick={() => void toggleRecording()}
      >
        {recording ? "Stop recording" : "Record audio"}
      </Button>
      {clips.map((clip) => (
        <div
          key={`${clip.mediaId ?? clip.url}`}
          className="flex flex-col gap-1"
        >
          <span className="text-slate-500">{clip.alt || clip.kind}</span>
          {clip.kind !== "image" && (
            <div className="flex gap-2">
              <TimeField
                label="Start"
                value={clip.start}
                onChange={(start) =>
                  clip.mediaId != null &&
                  onConfig(
                    setClipTimes(item.config, clip.mediaId, start, clip.end),
                  )
                }
              />
              <TimeField
                label="End"
                value={clip.end}
                onChange={(end) =>
                  clip.mediaId != null &&
                  onConfig(
                    setClipTimes(item.config, clip.mediaId, clip.start, end),
                  )
                }
              />
            </div>
          )}
        </div>
      ))}
      {image?.mediaId != null && (
        <ImageMarks
          courseId={courseId}
          mediaId={image.mediaId}
          url={image.url}
          overlays={image.overlays}
          tool={tool}
          cue={cue}
          onTool={setTool}
          onCue={setCue}
          onChange={(overlays) =>
            onConfig(setOverlays(item.config, image.mediaId!, overlays))
          }
        />
      )}
      {error && <p className="text-rose-700">{error}</p>}
    </div>
  );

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
      void addFile(file, "audio");
    };
    recorder.current = rec;
    rec.start();
    setRecording(true);
  }
}

function attached(media: LibraryMedia): AttachedMedia {
  return {
    id: media.id,
    kind: media.kind,
    name: media.name,
    url: media.url,
  };
}

function TimeField({
  label,
  value,
  onChange,
}: {
  label: string;
  value?: number;
  onChange: (value: number | undefined) => void;
}) {
  return (
    <label className="text-xs text-slate-500">
      {label}
      <Input
        type="number"
        min={0}
        step={0.1}
        value={value ?? ""}
        onChange={(event) => {
          const raw = event.target.value;
          onChange(raw === "" ? undefined : Number(raw));
        }}
      />
    </label>
  );
}

function ImageMarks({
  courseId,
  mediaId,
  url,
  overlays,
  tool,
  cue,
  onTool,
  onCue,
  onChange,
}: {
  courseId: number;
  mediaId: number;
  url?: string;
  overlays: Overlay[];
  tool: OverlayKind;
  cue: string;
  onTool: (tool: OverlayKind) => void;
  onCue: (cue: string) => void;
  onChange: (overlays: Overlay[]) => void;
}) {
  const api = useWorksheetLibraryApi();
  const [resolved, setResolved] = React.useState(url ?? "");
  const drag = React.useRef<{ x: number; y: number } | null>(null);

  React.useEffect(() => {
    if (url) {
      setResolved(url);
      return;
    }
    let cancelled = false;
    api
      .mediaURL(courseId, mediaId)
      .then((result) => {
        if (!cancelled) setResolved(result.url);
      })
      .catch(() => {
        if (!cancelled) setResolved("");
      });
    return () => {
      cancelled = true;
    };
  }, [api, courseId, mediaId, url]);

  function point(event: React.PointerEvent<HTMLDivElement>) {
    const rect = event.currentTarget.getBoundingClientRect();
    return {
      x: (event.clientX - rect.left) / rect.width,
      y: (event.clientY - rect.top) / rect.height,
    };
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap gap-1">
        {STAMPS.map((stamp) => (
          <Button
            key={stamp.kind}
            type="button"
            size="sm"
            variant={tool === stamp.kind ? "primary" : "secondary"}
            onClick={() => onTool(stamp.kind)}
          >
            {stamp.label}
          </Button>
        ))}
        {tool === "person_cue" && (
          <select
            className="rounded-md border border-slate-300 px-2 text-sm"
            value={cue}
            onChange={(event) => onCue(event.target.value)}
            aria-label="Person cue"
          >
            {PERSON_CUES.map((value) => (
              <option key={value} value={value}>
                {value}
              </option>
            ))}
          </select>
        )}
      </div>
      <div
        className="relative inline-block max-w-full"
        onPointerDown={(event) => {
          drag.current = point(event);
        }}
        onPointerUp={(event) => {
          const start = drag.current;
          drag.current = null;
          if (!start) return;
          const end = point(event);
          const mark =
            tool === "arrow"
              ? newOverlay("arrow", start.x, start.y, { x2: end.x, y2: end.y })
              : newOverlay(tool, end.x, end.y, { cue });
          onChange([...overlays, mark]);
        }}
      >
        {resolved ? (
          <img
            src={resolved}
            alt=""
            className="max-h-64 max-w-full rounded-md"
          />
        ) : (
          <div className="h-32 w-full rounded-md bg-slate-100" />
        )}
        <PictureOverlays overlays={overlays} />
      </div>
      {overlays.length > 0 && (
        <Button
          type="button"
          size="sm"
          variant="ghost"
          onClick={() => onChange(overlays.slice(0, -1))}
        >
          Remove last mark
        </Button>
      )}
    </div>
  );
}

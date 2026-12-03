// Attaching, trimming, and marking pictures. The bytes go through the W10
// library; this only edits the item config the editor already saves.

export const PERSON_CUES = [
  "1cs",
  "1cp",
  "2ms",
  "2fs",
  "2mp",
  "2fp",
  "3ms",
  "3fs",
  "3mp",
  "3fp",
] as const;

export type OverlayKind = "circle" | "arrow" | "negation" | "person_cue";

export interface Overlay {
  id: string;
  kind: OverlayKind;
  x: number;
  y: number;
  x2?: number;
  y2?: number;
  r?: number;
  cue?: string;
}

export interface AttachedMedia {
  id: number;
  kind: string;
  name: string;
  url?: string;
}

export interface MediaClipRef {
  mediaId?: number;
  kind: "image" | "audio" | "video";
  url?: string;
  alt?: string;
  start?: number;
  end?: number;
  overlays: Overlay[];
}

type Doc = { type: "doc"; content: { type: "paragraph"; content: Inline[] }[] };
type Inline = Record<string, unknown>;
type Config = Record<string, unknown>;

export function clipKind(kind: string): "image" | "audio" | "video" {
  if (kind === "image") return "image";
  if (kind === "audio") return "audio";
  return "video";
}

export function kindForURL(url: string): string {
  const value = url.trim().toLowerCase();
  if (value.includes("youtube.com") || value.includes("youtu.be"))
    return "youtube";
  if (value.includes("populi")) return "populi";
  return "link";
}

export function attachMedia(
  type: string,
  config: Config,
  media: AttachedMedia,
): Config {
  const next = structuredClone(config);
  const node = mediaNode(media);
  if (type === "group") {
    const field =
      node.kind === "image"
        ? "image_media_id"
        : node.kind === "audio"
          ? "audio_media_id"
          : "video_media_id";
    next[field] = media.id;
    next.stimulus = appendNode(asDoc(next.stimulus), node);
    return next;
  }
  if (type === "choice") {
    const options = arrayOf(next.options);
    if (options[0]) {
      const field =
        node.kind === "image"
          ? "image_media_id"
          : node.kind === "audio"
            ? "audio_media_id"
            : "video_media_id";
      options[0] = {
        ...options[0],
        [field]: media.id,
        content: appendNode(asDoc(options[0].content), node),
      };
      next.options = options;
    }
    next.prompt = appendNode(asDoc(next.prompt), node);
    return next;
  }
  if (type === "task") {
    const checks = arrayOf(next.checks);
    if (checks[0]) {
      checks[0] = {
        ...checks[0],
        media_id: media.id,
        label: appendNode(asDoc(checks[0].label), node),
      };
      next.checks = checks;
    }
    return next;
  }
  if (type === "duration") next.media_id = media.id;
  if (type === "print") {
    const pages = Array.isArray(next.pages) ? [...next.pages] : [];
    pages.push({ media_id: media.id });
    next.pages = pages;
  }
  next.prompt = appendNode(asDoc(next.prompt), node);
  return next;
}

export function listClips(config: Config): MediaClipRef[] {
  const clips: MediaClipRef[] = [];
  eachMedia(config, (node) => {
    clips.push(clipOf(node));
  });
  return clips;
}

export function setClipTimes(
  config: Config,
  mediaId: number,
  start: number | undefined,
  end: number | undefined,
): Config {
  const next = structuredClone(config);
  eachMedia(next, (node) => {
    if (node.media_id !== mediaId) return;
    if (start == null || start <= 0) delete node.start_seconds;
    else node.start_seconds = start;
    if (end == null || end <= 0) delete node.end_seconds;
    else node.end_seconds = end;
  });
  return next;
}

export function setOverlays(
  config: Config,
  mediaId: number,
  overlays: Overlay[],
): Config {
  const next = structuredClone(config);
  eachMedia(next, (node) => {
    if (node.media_id !== mediaId || node.kind !== "image") return;
    if (overlays.length === 0) delete node.overlays;
    else node.overlays = overlays;
  });
  return next;
}

export function newOverlay(
  kind: OverlayKind,
  x: number,
  y: number,
  extra?: { x2?: number; y2?: number; cue?: string },
): Overlay {
  const overlay: Overlay = {
    id: `${kind}-${Math.round(x * 1000)}-${Math.round(y * 1000)}-${Math.random().toString(36).slice(2, 8)}`,
    kind,
    x: clamp(x),
    y: clamp(y),
  };
  if (kind === "circle" || kind === "negation") overlay.r = 0.08;
  if (kind === "arrow") {
    overlay.x2 = clamp(extra?.x2 ?? x + 0.12);
    overlay.y2 = clamp(extra?.y2 ?? y);
  }
  if (kind === "person_cue") overlay.cue = extra?.cue ?? "2ms";
  return overlay;
}

function mediaNode(media: AttachedMedia): Inline {
  const node: Inline = {
    type: "media",
    kind: clipKind(media.kind),
    media_id: media.id,
    alt: media.name,
  };
  if (media.url) node.url = media.url;
  return node;
}

function clipOf(node: Inline): MediaClipRef {
  const overlays = Array.isArray(node.overlays)
    ? (node.overlays as Overlay[])
    : [];
  return {
    mediaId: typeof node.media_id === "number" ? node.media_id : undefined,
    kind: clipKind(String(node.kind ?? "video")),
    url: typeof node.url === "string" ? node.url : undefined,
    alt: typeof node.alt === "string" ? node.alt : undefined,
    start:
      typeof node.start_seconds === "number" ? node.start_seconds : undefined,
    end: typeof node.end_seconds === "number" ? node.end_seconds : undefined,
    overlays,
  };
}

function eachMedia(config: Config, visit: (node: Inline) => void) {
  const docs = [
    config.prompt,
    config.stimulus,
    ...arrayOf(config.checks).map((check) => check.label),
    ...arrayOf(config.options).map((option) => option.content),
  ];
  for (const value of docs) {
    const doc = asDoc(value);
    if (!doc) continue;
    for (const block of doc.content) {
      for (const node of block.content) {
        if (node.type === "media") visit(node);
      }
    }
  }
}

function appendNode(doc: Doc | null, node: Inline): Doc {
  const paragraph = { type: "paragraph" as const, content: [node] };
  if (!doc) return { type: "doc", content: [paragraph] };
  return { ...doc, content: [...doc.content, paragraph] };
}

function asDoc(value: unknown): Doc | null {
  if (!value || typeof value !== "object") return null;
  const doc = value as Doc;
  if (doc.type !== "doc" || !Array.isArray(doc.content)) return null;
  return doc;
}

function arrayOf(value: unknown): Config[] {
  if (!Array.isArray(value)) return [];
  return value.filter(
    (item): item is Config => !!item && typeof item === "object",
  );
}

function clamp(value: number): number {
  if (!Number.isFinite(value)) return 0;
  return Math.min(1, Math.max(0, value));
}

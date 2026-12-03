import { useEffect, useId, useRef, type RefObject } from "react";
import type { Overlay } from "~/lib/worksheets/mediaTools";
import { PictureOverlays } from "./PictureOverlays";

interface MediaClipProps {
  kind: "image" | "audio" | "video";
  url?: string;
  alt?: string;
  startSeconds?: number;
  endSeconds?: number;
  overlays?: Overlay[];
  /** Fires when playback reaches the clip's end. Task items tick their box. */
  onEnded?: () => void;
}

const YOUTUBE =
  /(?:youtube\.com\/(?:watch\?v=|embed\/|shorts\/)|youtu\.be\/)([a-zA-Z0-9_-]{11})/;

function youtubeId(url: string): string | null {
  return url.match(YOUTUBE)?.[1] ?? null;
}

interface YouTubeGlobal {
  YT?: {
    Player: new (
      element: HTMLElement,
      options: {
        videoId: string;
        playerVars?: Record<string, number | string>;
        events?: { onStateChange?: (event: { data: number }) => void };
      },
    ) => { destroy?: () => void };
  };
  onYouTubeIframeAPIReady?: () => void;
}

let youtubeApi: Promise<void> | null = null;

function loadYouTubeApi(): Promise<void> {
  const host = window as Window & YouTubeGlobal;
  if (host.YT?.Player) return Promise.resolve();
  if (!youtubeApi) {
    youtubeApi = new Promise((resolve, reject) => {
      const previous = host.onYouTubeIframeAPIReady;
      host.onYouTubeIframeAPIReady = () => {
        previous?.();
        resolve();
      };
      const script = document.createElement("script");
      script.src = "https://www.youtube.com/iframe_api";
      script.onerror = () => reject(new Error("youtube"));
      document.head.appendChild(script);
    });
  }
  return youtubeApi;
}

function useTrimmedMedia(
  ref: RefObject<HTMLMediaElement | null>,
  startSeconds: number | undefined,
  endSeconds: number | undefined,
  onEnded: (() => void) | undefined,
) {
  const endedRef = useRef(onEnded);
  endedRef.current = onEnded;
  useEffect(() => {
    const media = ref.current;
    if (!media) return;
    const start = startSeconds ?? 0;
    const onMeta = () => {
      if (start > 0 && media.currentTime < start) media.currentTime = start;
    };
    const onTime = () => {
      if (endSeconds == null || media.currentTime < endSeconds) return;
      media.pause();
      endedRef.current?.();
    };
    const onEnd = () => {
      if (endSeconds == null) endedRef.current?.();
    };
    media.addEventListener("loadedmetadata", onMeta);
    media.addEventListener("timeupdate", onTime);
    media.addEventListener("ended", onEnd);
    return () => {
      media.removeEventListener("loadedmetadata", onMeta);
      media.removeEventListener("timeupdate", onTime);
      media.removeEventListener("ended", onEnd);
    };
  }, [ref, startSeconds, endSeconds]);
}

function YouTubeClip({
  url,
  video,
  alt,
  startSeconds,
  endSeconds,
  onEnded,
}: {
  url: string;
  video: string;
  alt?: string;
  startSeconds?: number;
  endSeconds?: number;
  onEnded?: () => void;
}) {
  const hostRef = useRef<HTMLDivElement>(null);
  const endedRef = useRef(onEnded);
  endedRef.current = onEnded;
  const params = new URLSearchParams({ rel: "0" });
  if (startSeconds) params.set("start", String(Math.floor(startSeconds)));
  if (endSeconds) params.set("end", String(Math.floor(endSeconds)));
  const embed = `https://www.youtube.com/embed/${video}?${params}`;

  useEffect(() => {
    if (!onEnded) return;
    const host = hostRef.current;
    if (!host) return;
    let player: { destroy?: () => void } | undefined;
    let cancelled = false;
    loadYouTubeApi()
      .then(() => {
        if (cancelled || !hostRef.current) return;
        const Player = (window as Window & YouTubeGlobal).YT?.Player;
        if (!Player) return;
        const vars: Record<string, number | string> = { rel: 0 };
        if (startSeconds) vars.start = Math.floor(startSeconds);
        if (endSeconds) vars.end = Math.floor(endSeconds);
        player = new Player(hostRef.current, {
          videoId: video,
          playerVars: vars,
          events: {
            onStateChange: (event) => {
              if (event.data === 0) endedRef.current?.();
            },
          },
        });
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
      player?.destroy?.();
    };
  }, [onEnded, startSeconds, endSeconds, video]);

  if (!onEnded) {
    return (
      <iframe
        title={alt || "Video"}
        src={embed}
        className="my-2 aspect-video w-full max-w-xl rounded-md"
        allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
      />
    );
  }

  return (
    <div className="my-2 aspect-video w-full max-w-xl overflow-hidden rounded-md bg-slate-900">
      <div ref={hostRef} className="h-full w-full" data-video-url={url} />
    </div>
  );
}

/** Image, audio, or video embedded in a prompt, trimmed to the clip an item needs. */
export function MediaClip({
  kind,
  url,
  alt,
  startSeconds,
  endSeconds,
  overlays,
  onEnded,
}: MediaClipProps) {
  const labelId = useId();
  const mediaRef = useRef<HTMLMediaElement>(null);
  useTrimmedMedia(mediaRef, startSeconds, endSeconds, onEnded);

  if (!url) {
    return alt ? <span className="text-slate-500">{alt}</span> : null;
  }
  if (kind === "image") {
    return (
      <span className="relative my-2 inline-block max-w-full">
        <img
          src={url}
          alt={alt ?? ""}
          className="max-h-80 max-w-full rounded-md"
        />
        <PictureOverlays overlays={overlays} />
      </span>
    );
  }
  const video = kind === "video" ? youtubeId(url) : null;
  if (video) {
    return (
      <YouTubeClip
        url={url}
        video={video}
        alt={alt}
        startSeconds={startSeconds}
        endSeconds={endSeconds}
        onEnded={onEnded}
      />
    );
  }
  if (kind === "audio") {
    return (
      <audio
        ref={mediaRef as RefObject<HTMLAudioElement>}
        id={labelId}
        controls
        preload="metadata"
        src={url}
        className="my-2 w-full max-w-md"
        aria-label={alt}
      />
    );
  }
  return (
    <video
      ref={mediaRef as RefObject<HTMLVideoElement>}
      controls
      playsInline
      preload="metadata"
      src={url}
      className="my-2 max-h-80 w-full max-w-xl rounded-md"
      aria-label={alt}
    />
  );
}

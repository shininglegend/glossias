import { useId } from "react";
import type { Overlay } from "~/lib/worksheets/mediaTools";

const CUE_LABEL: Record<string, string> = {
  "1cs": "I",
  "1cp": "we",
  "2ms": "you (m.)",
  "2fs": "you (f.)",
  "2mp": "you (m. pl.)",
  "2fp": "you (f. pl.)",
  "3ms": "he",
  "3fs": "she",
  "3mp": "they (m.)",
  "3fp": "they (f.)",
};

/** Marks drawn over a picture. Positions are fractions of the image. */
export function PictureOverlays({ overlays }: { overlays?: Overlay[] }) {
  const marker = `worksheet-arrow-${useId().replace(/:/g, "")}`;
  if (!overlays || overlays.length === 0) return null;
  return (
    <svg
      className="pointer-events-none absolute inset-0 h-full w-full"
      viewBox="0 0 100 100"
      preserveAspectRatio="none"
      aria-hidden
    >
      <defs>
        <marker
          id={marker}
          markerWidth="6"
          markerHeight="6"
          refX="5"
          refY="3"
          orient="auto"
        >
          <path d="M0,0 L6,3 L0,6 Z" fill="#b91c1c" />
        </marker>
      </defs>
      {overlays.map((mark) => (
        <OverlayShape key={mark.id} mark={mark} marker={marker} />
      ))}
    </svg>
  );
}

function OverlayShape({ mark, marker }: { mark: Overlay; marker: string }) {
  const x = mark.x * 100;
  const y = mark.y * 100;
  if (mark.kind === "arrow") {
    return (
      <line
        x1={x}
        y1={y}
        x2={(mark.x2 ?? mark.x) * 100}
        y2={(mark.y2 ?? mark.y) * 100}
        stroke="#b91c1c"
        strokeWidth={1.5}
        markerEnd={`url(#${marker})`}
      />
    );
  }
  const r = (mark.r ?? 0.08) * 100;
  if (mark.kind === "person_cue") {
    return (
      <g>
        <circle
          cx={x}
          cy={y}
          r={r}
          fill="#fff7ed"
          stroke="#c2410c"
          strokeWidth={1}
        />
        <text
          x={x}
          y={y}
          textAnchor="middle"
          dominantBaseline="middle"
          fontSize={4}
          fill="#9a3412"
        >
          {CUE_LABEL[mark.cue ?? ""] ?? mark.cue}
        </text>
      </g>
    );
  }
  return (
    <g>
      <circle
        cx={x}
        cy={y}
        r={r}
        fill="none"
        stroke="#b91c1c"
        strokeWidth={1.5}
      />
      {mark.kind === "negation" && (
        <line
          x1={x - r}
          y1={y + r}
          x2={x + r}
          y2={y - r}
          stroke="#b91c1c"
          strokeWidth={1.5}
        />
      )}
    </g>
  );
}

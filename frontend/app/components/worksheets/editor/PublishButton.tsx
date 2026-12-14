import React from "react";
import Button from "~/components/ui/Button";

/** How long "Published" stays on the button after a publish. */
export const PUBLISHED_FLASH_MS = 3000;

/**
 * The editor's Publish button. It waits for unsaved edits and the request
 * ("Publishing…"), then says "Published ✓" for a moment. `onPublish`
 * resolves true when the worksheet was published; when it was refused, the
 * editor shows why and the button returns to "Publish".
 */
export function PublishButton({
  onPublish,
}: {
  onPublish: () => Promise<boolean>;
}) {
  const [state, setState] = React.useState<"idle" | "busy" | "done">("idle");
  const timer = React.useRef<number | null>(null);
  React.useEffect(
    () => () => {
      if (timer.current != null) window.clearTimeout(timer.current);
    },
    [],
  );

  async function click() {
    if (timer.current != null) window.clearTimeout(timer.current);
    setState("busy");
    const published = await onPublish().catch(() => false);
    setState(published ? "done" : "idle");
    if (published) {
      timer.current = window.setTimeout(
        () => setState("idle"),
        PUBLISHED_FLASH_MS,
      );
    }
  }

  return (
    <Button
      type="button"
      size="sm"
      variant={state === "done" ? "secondary" : "primary"}
      disabled={state === "busy"}
      aria-live="polite"
      onClick={() => void click()}
    >
      {state === "busy"
        ? "Publishing…"
        : state === "done"
          ? "Published ✓"
          : "Publish"}
    </Button>
  );
}

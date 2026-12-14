import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { PUBLISHED_FLASH_MS, PublishButton } from "./PublishButton";

afterEach(() => vi.useRealTimers());

describe("PublishButton", () => {
  it("shows the publish in progress, then that it worked", async () => {
    vi.useFakeTimers();
    let finish!: (ok: boolean) => void;
    render(
      <PublishButton
        onPublish={() => new Promise<boolean>((done) => (finish = done))}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Publish" }));
    expect(screen.getByRole("button", { name: "Publishing…" })).toBeDisabled();
    await act(async () => finish(true));
    expect(screen.getByRole("button", { name: "Published ✓" })).toBeEnabled();
    act(() => vi.advanceTimersByTime(PUBLISHED_FLASH_MS));
    expect(screen.getByRole("button", { name: "Publish" })).toBeEnabled();
  });

  it("returns to Publish when the publish is refused", async () => {
    render(<PublishButton onPublish={async () => false} />);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Publish" }));
    });
    expect(screen.getByRole("button", { name: "Publish" })).toBeEnabled();
  });
});

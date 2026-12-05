import { describe, expect, it } from "vitest";

import { WorksheetRequestError, readEnvelope } from "./worksheetRequest";

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

describe("readEnvelope", () => {
  it("returns the data of a successful envelope", async () => {
    await expect(
      readEnvelope(json(200, { success: true, data: { id: 3 } })),
    ).resolves.toEqual({ id: 3 });
  });

  it("returns nothing for 204", async () => {
    await expect(
      readEnvelope(new Response(null, { status: 204 })),
    ).resolves.toBeUndefined();
  });

  it("keeps the status, error and data of a failure", async () => {
    const failure = await readEnvelope(
      json(409, {
        success: false,
        error: "edit conflict",
        data: { version: 4 },
      }),
    ).catch((err: unknown) => err);
    expect(failure).toBeInstanceOf(WorksheetRequestError);
    expect(failure).toMatchObject({
      status: 409,
      error: "edit conflict",
      message: "edit conflict",
      data: { version: 4 },
    });
  });

  it("names the status when the body is not JSON", async () => {
    const failure = await readEnvelope(
      new Response("oops", { status: 502 }),
    ).catch((err: unknown) => err);
    expect(failure).toMatchObject({ status: 502, error: "HTTP 502" });
  });
});

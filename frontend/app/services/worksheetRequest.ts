import { useCallback } from "react";
import { useAuthenticatedFetch } from "~/lib/authFetch";

/**
 * A worksheet API call that failed. `error` is the server's error string
 * (or `HTTP <status>`), and `data` is whatever the envelope carried with it,
 * such as a 409's current version or a blocked publish's checklist.
 */
export class WorksheetRequestError extends Error {
  status: number;
  error: string;
  data: unknown;

  constructor(status: number, error: string, data?: unknown) {
    super(error);
    this.name = "WorksheetRequestError";
    this.status = status;
    this.error = error;
    this.data = data;
  }
}

interface Envelope<T> {
  success?: boolean;
  data?: T;
  error?: string;
}

/** Unwraps the `{success, data, error}` envelope or throws. */
export async function readEnvelope<T>(response: Response): Promise<T> {
  if (response.status === 204) return undefined as T;
  const body = (await response.json().catch(() => null)) as Envelope<T> | null;
  if (!response.ok || body?.success === false) {
    throw new WorksheetRequestError(
      response.status,
      body?.error || `HTTP ${response.status}`,
      body?.data,
    );
  }
  return body?.data as T;
}

export function requestErrorMessage(err: unknown, fallback: string): string {
  return err instanceof Error && err.message ? err.message : fallback;
}

/**
 * The one authenticated fetch wrapper the worksheet services share. `path`
 * is the full path (`/api/...`). A string body is sent as JSON.
 */
export function useWorksheetRequest() {
  const authenticatedFetch = useAuthenticatedFetch();
  return useCallback(
    async <T>(path: string, init: RequestInit = {}): Promise<T> => {
      const response = await authenticatedFetch(path, {
        ...init,
        headers: {
          Accept: "application/json",
          ...(typeof init.body === "string"
            ? { "Content-Type": "application/json" }
            : {}),
          ...(init.headers ?? {}),
        },
      });
      return readEnvelope<T>(response);
    },
    [authenticatedFetch],
  );
}

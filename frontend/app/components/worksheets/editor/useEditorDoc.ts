import React from "react";
import type { EditorItem, EditorSheet } from "~/lib/worksheets/editor";
import {
  EditorRequestError,
  type EditorDoc,
  type PointLoss,
  type useWorksheetEditorApi,
} from "~/services/worksheetEditorApi";
import { requestErrorMessage } from "~/services/worksheetRequest";

type EditorApi = ReturnType<typeof useWorksheetEditorApi>;

export type SaveStatus = "saved" | "saving" | "error" | "conflict" | "confirm";

/** An item save the server refused because it lowers awarded points. */
export interface PendingPointLoss {
  itemId: number;
  losses: PointLoss[];
}

export const CONFLICT_MESSAGE =
  "This worksheet was changed somewhere else (another tab or another editor).";

export const LANGUAGE_LOCKED_MESSAGE =
  "Students have answered this worksheet, so its language can't change: their marks and answer checks depend on it.";

export const DUPLICATE_CODE_MESSAGE =
  "Another worksheet in this course already has that code. Rename it to a free code to keep saving.";

const SAVE_DEBOUNCE_MS = 700;
const RETRY_MS = 5000;
const UNDO_DEPTH = 30;

/** Pending edits that must reach the server before anything else runs. */
export class UnsavedEditsError extends Error {
  constructor() {
    super("Your latest changes aren't saved yet.");
    this.name = "UnsavedEditsError";
  }
}

function sameJSON(a: unknown, b: unknown): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

function sheetContent(sheet: EditorSheet): EditorSheet {
  return { ...sheet, version: 0, updatedAt: undefined };
}

/**
 * Owns the editor's document and its autosave.
 *
 * Every edit marks the entity it touched (the sheet, or one item) dirty and
 * bumps that entity's edit counter. Saves run one at a time through a single
 * chain, each sending the latest version. When a save returns, its content
 * is applied only if nothing was edited since it was sent; otherwise only the
 * new version is taken and the entity stays dirty for the next round.
 * Structural operations (insert, reorder, publish...) run on the same chain
 * after every pending save has landed.
 */
export function useEditorDoc(api: EditorApi, worksheetId: number) {
  const [doc, setDocState] = React.useState<EditorDoc | null>(null);
  const [status, setStatus] = React.useState<SaveStatus>("saved");
  const [conflict, setConflict] = React.useState<string | null>(null);
  const [error, setError] = React.useState<string | null>(null);
  const [pointLoss, setPointLoss] = React.useState<PendingPointLoss | null>(
    null,
  );

  const docRef = React.useRef<EditorDoc | null>(null);
  const dirtySheet = React.useRef(false);
  const dirtyItems = React.useRef(new Set<number>());
  const edits = React.useRef(new Map<string, number>());
  const undoStack = React.useRef<EditorDoc[]>([]);
  const redoStack = React.useRef<EditorDoc[]>([]);
  const [depths, setDepths] = React.useState({ undo: 0, redo: 0 });
  const timer = React.useRef<number | null>(null);
  const retryTimer = React.useRef<number | null>(null);
  const chain = React.useRef<Promise<unknown>>(Promise.resolve());
  const blocked = React.useRef(false);

  const commit = React.useCallback(
    (update: (current: EditorDoc) => EditorDoc | null) => {
      const current = docRef.current;
      if (!current) return;
      docRef.current = update(current);
      setDocState(docRef.current);
    },
    [],
  );

  const replace = React.useCallback((next: EditorDoc | null) => {
    docRef.current = next;
    setDocState(next);
  }, []);

  const hasDirty = () => dirtySheet.current || dirtyItems.current.size > 0;

  const bump = (key: string) =>
    edits.current.set(key, (edits.current.get(key) ?? 0) + 1);

  const clearDirty = () => {
    dirtySheet.current = false;
    dirtyItems.current.clear();
  };

  const serial = React.useCallback(<T>(work: () => Promise<T>): Promise<T> => {
    const run = chain.current.then(work);
    chain.current = run.catch(() => undefined);
    return run;
  }, []);

  const clearTimers = () => {
    if (timer.current != null) window.clearTimeout(timer.current);
    if (retryTimer.current != null) window.clearTimeout(retryTimer.current);
    timer.current = null;
    retryTimer.current = null;
  };

  /** Send every dirty entity. Resolves true when nothing is left. */
  const saveDirty = React.useCallback(async (): Promise<boolean> => {
    while (hasDirty()) {
      if (blocked.current) return false;
      const current = docRef.current;
      if (!current) return false;
      const sheetTurn = dirtySheet.current;
      const itemId = sheetTurn
        ? null
        : dirtyItems.current.values().next().value!;
      const key = sheetTurn ? "sheet" : `item:${itemId}`;
      const seq = edits.current.get(key) ?? 0;
      if (sheetTurn) dirtySheet.current = false;
      else dirtyItems.current.delete(itemId!);
      const markDirty = () => {
        if (sheetTurn) dirtySheet.current = true;
        else dirtyItems.current.add(itemId!);
      };
      try {
        if (sheetTurn) {
          const saved = await api.saveSheet(current.worksheet);
          commit((now) => {
            const unchanged = (edits.current.get(key) ?? 0) === seq;
            return {
              ...now,
              worksheet: unchanged
                ? {
                    ...now.worksheet,
                    ...saved,
                    settings: saved.settings ?? now.worksheet.settings,
                  }
                : { ...now.worksheet, version: saved.version },
            };
          });
        } else {
          const item = current.items.find((row) => row.id === itemId);
          if (!item) continue;
          const saved = await api.saveItem(
            current.worksheet.id,
            current.worksheet.version,
            item,
          );
          commit((now) => {
            const unchanged = (edits.current.get(key) ?? 0) === seq;
            return {
              ...now,
              worksheet: {
                ...now.worksheet,
                version: now.worksheet.version + 1,
              },
              items: unchanged
                ? now.items.map((row) =>
                    row.id === saved.id ? { ...row, ...saved } : row,
                  )
                : now.items,
            };
          });
        }
      } catch (err) {
        markDirty();
        if (err instanceof EditorRequestError && err.pointLoss && itemId) {
          // Nothing more is sent until the professor confirms or reloads.
          blocked.current = true;
          setPointLoss({ itemId, losses: err.pointLoss });
          setStatus("confirm");
          return false;
        }
        if (err instanceof EditorRequestError && err.languageLocked) {
          // Put the stored language and its graded marks back; the other
          // sheet edits stay dirty and go with the next save.
          const locked = err.languageLocked;
          commit((now) => ({
            ...now,
            started: Math.max(now.started, 1),
            worksheet: {
              ...now.worksheet,
              languageCode: locked.languageCode ?? now.worksheet.languageCode,
              settings: {
                ...now.worksheet.settings,
                graded_marks:
                  locked.settings?.graded_marks ??
                  now.worksheet.settings.graded_marks,
              },
            },
          }));
          setStatus("error");
          setError(LANGUAGE_LOCKED_MESSAGE);
          return false;
        }
        if (err instanceof EditorRequestError && err.duplicateCode) {
          // Not an edit conflict: the sheet stays dirty and goes with the
          // next edit, once the code is changed.
          setStatus("error");
          setError(DUPLICATE_CODE_MESSAGE);
          return false;
        }
        if (err instanceof EditorRequestError && err.status === 409) {
          blocked.current = true;
          setConflict(CONFLICT_MESSAGE);
          setStatus("conflict");
          return false;
        }
        setStatus("error");
        setError(requestErrorMessage(err, "Could not save"));
        // A 4xx means the content itself was refused: wait for the next
        // edit. Anything else (offline, 5xx) is retried.
        const status = err instanceof EditorRequestError ? err.status : 0;
        if (status < 400 || status >= 500) {
          if (retryTimer.current != null) {
            window.clearTimeout(retryTimer.current);
          }
          retryTimer.current = window.setTimeout(() => {
            retryTimer.current = null;
            void flushRef.current();
          }, RETRY_MS);
        }
        return false;
      }
    }
    setStatus("saved");
    setError(null);
    return true;
  }, [api, commit]);

  const flush = React.useCallback(() => {
    if (timer.current != null) {
      window.clearTimeout(timer.current);
      timer.current = null;
    }
    return serial(saveDirty);
  }, [saveDirty, serial]);

  const flushRef = React.useRef(flush);
  flushRef.current = flush;

  const schedule = React.useCallback(() => {
    if (blocked.current) return;
    setStatus("saving");
    if (timer.current != null) window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => {
      timer.current = null;
      void flushRef.current();
    }, SAVE_DEBOUNCE_MS);
  }, []);

  const load = React.useCallback(async () => {
    const next = await serial(() => api.load(worksheetId));
    clearTimers();
    clearDirty();
    blocked.current = false;
    undoStack.current = [];
    redoStack.current = [];
    setDepths({ undo: 0, redo: 0 });
    replace(next);
    setConflict(null);
    setPointLoss(null);
    setError(null);
    setStatus("saved");
  }, [api, replace, serial, worksheetId]);

  React.useEffect(() => {
    load().catch((err: unknown) =>
      setError(requestErrorMessage(err, "Could not load the worksheet")),
    );
  }, [load]);

  // Send what is pending when the tab is hidden and when the editor closes.
  React.useEffect(() => {
    const onHide = () => {
      if (document.visibilityState === "hidden") void flushRef.current();
    };
    document.addEventListener("visibilitychange", onHide);
    window.addEventListener("pagehide", onHide);
    return () => {
      document.removeEventListener("visibilitychange", onHide);
      window.removeEventListener("pagehide", onHide);
      void flushRef.current();
    };
  }, []);

  const syncDepths = React.useCallback(
    () =>
      setDepths({
        undo: undoStack.current.length,
        redo: redoStack.current.length,
      }),
    [],
  );

  const pushUndo = React.useCallback((snapshot: EditorDoc) => {
    undoStack.current = [
      ...undoStack.current.slice(-(UNDO_DEPTH - 1)),
      snapshot,
    ];
  }, []);

  /** A new edit: remember where it started, and drop the redo branch. */
  const remember = React.useCallback(() => {
    const current = docRef.current;
    if (!current) return;
    pushUndo(structuredClone(current));
    redoStack.current = [];
    syncDepths();
  }, [pushUndo, syncDepths]);

  const patchSheet = React.useCallback(
    (patch: Partial<EditorSheet>) => {
      remember();
      commit((current) => ({
        ...current,
        worksheet: { ...current.worksheet, ...patch },
      }));
      dirtySheet.current = true;
      bump("sheet");
      schedule();
    },
    [commit, remember, schedule],
  );

  const patchItem = React.useCallback(
    (id: number, patch: Partial<EditorItem>) => {
      remember();
      commit((current) => ({
        ...current,
        items: current.items.map((row) =>
          row.id === id ? { ...row, ...patch } : row,
        ),
      }));
      dirtyItems.current.add(id);
      bump(`item:${id}`);
      schedule();
    },
    [commit, remember, schedule],
  );

  /**
   * Put a remembered snapshot's content back. The version stays current (the
   * undone edit may already be saved), and every entity whose content changes
   * is saved again. Items inserted or removed since then are left as they are
   * on the server.
   */
  const restore = React.useCallback(
    (snapshot: EditorDoc) => {
      commit((current) => {
        const before = new Map(snapshot.items.map((row) => [row.id, row]));
        const items = current.items.map((row) => {
          const old = before.get(row.id);
          if (!old || sameJSON(old, row)) return row;
          dirtyItems.current.add(row.id);
          bump(`item:${row.id}`);
          return old;
        });
        let worksheet = current.worksheet;
        if (
          !sameJSON(
            sheetContent(snapshot.worksheet),
            sheetContent(current.worksheet),
          )
        ) {
          worksheet = {
            ...snapshot.worksheet,
            version: current.worksheet.version,
            updatedAt: current.worksheet.updatedAt,
          };
          dirtySheet.current = true;
          bump("sheet");
        }
        return { ...current, worksheet, items };
      });
      if (hasDirty()) schedule();
    },
    [commit, schedule],
  );

  /** Bring back the content before the last edit. */
  const undo = React.useCallback(() => {
    const previous = undoStack.current.pop();
    const current = docRef.current;
    if (!previous || !current) return;
    redoStack.current = [...redoStack.current, structuredClone(current)];
    restore(previous);
    syncDepths();
  }, [restore, syncDepths]);

  /** Re-apply the edit that the last undo took back. */
  const redo = React.useCallback(() => {
    const next = redoStack.current.pop();
    const current = docRef.current;
    if (!next || !current) return;
    pushUndo(structuredClone(current));
    restore(next);
    syncDepths();
  }, [pushUndo, restore, syncDepths]);

  /**
   * Overlay the entities still waiting to be saved on a document the server
   * sent back, so an edit made while a request was in flight survives it.
   */
  const adopt = React.useCallback(
    (next: EditorDoc) => {
      const mine = docRef.current;
      if (!mine || !hasDirty()) {
        replace(next);
        return;
      }
      const local = new Map(mine.items.map((row) => [row.id, row]));
      replace({
        ...next,
        worksheet: dirtySheet.current
          ? { ...mine.worksheet, version: next.worksheet.version }
          : next.worksheet,
        items: next.items.map((row) =>
          dirtyItems.current.has(row.id) ? (local.get(row.id) ?? row) : row,
        ),
      });
    },
    [replace],
  );

  /**
   * Keep the local edits after a conflict: take the server's current
   * document and version, put the unsaved entities back on top, and send
   * them again.
   */
  const keepMine = React.useCallback(async () => {
    const current = docRef.current;
    if (!current) return;
    try {
      const reloaded = await api.load(current.worksheet.id);
      blocked.current = false;
      setConflict(null);
      adopt(reloaded);
      setStatus("saving");
      await flush();
    } catch (err) {
      setError(requestErrorMessage(err, "Could not reload the worksheet"));
    }
  }, [adopt, api, flush]);

  /**
   * Accept the point loss: send the refused item again with the
   * confirmation, then the rest of the pending edits.
   */
  const confirmPointLoss = React.useCallback(
    () =>
      serial(async () => {
        const pending = pointLoss;
        const current = docRef.current;
        if (!pending || !current) return;
        const item = current.items.find((row) => row.id === pending.itemId);
        try {
          if (item) {
            const key = `item:${item.id}`;
            const seq = edits.current.get(key) ?? 0;
            const saved = await api.saveItem(
              current.worksheet.id,
              current.worksheet.version,
              item,
              true,
            );
            if ((edits.current.get(key) ?? 0) === seq) {
              dirtyItems.current.delete(item.id);
            }
            commit((now) => ({
              ...now,
              worksheet: {
                ...now.worksheet,
                version: now.worksheet.version + 1,
              },
              items:
                (edits.current.get(key) ?? 0) === seq
                  ? now.items.map((row) =>
                      row.id === saved.id ? { ...row, ...saved } : row,
                    )
                  : now.items,
            }));
          }
          blocked.current = false;
          setPointLoss(null);
          await saveDirty();
        } catch (err) {
          reportErrorRef.current(err);
        }
      }),
    [api, commit, pointLoss, saveDirty, serial],
  );

  /**
   * Run a structural operation after all pending saves have landed, with the
   * then-current document. Throws UnsavedEditsError if a save failed.
   */
  const run = React.useCallback(
    <T>(op: (current: EditorDoc) => Promise<T>): Promise<T> => {
      if (timer.current != null) {
        window.clearTimeout(timer.current);
        timer.current = null;
      }
      return serial(async () => {
        const saved = await saveDirty();
        const current = docRef.current;
        if (!saved || !current) throw new UnsavedEditsError();
        return op(current);
      });
    },
    [saveDirty, serial],
  );

  /** Mark an item dirty without an undo step (used after duplicate). */
  const markItemDirty = React.useCallback(
    (id: number) => {
      dirtyItems.current.add(id);
      bump(`item:${id}`);
      schedule();
    },
    [schedule],
  );

  const reportError = React.useCallback((err: unknown) => {
    if (err instanceof EditorRequestError && err.pointLoss) {
      setError(pointLossMessage(err.pointLoss));
      return;
    }
    if (err instanceof UnsavedEditsError) {
      setError(err.message);
      return;
    }
    if (err instanceof EditorRequestError && err.languageLocked) {
      setError(LANGUAGE_LOCKED_MESSAGE);
      return;
    }
    if (err instanceof EditorRequestError && err.status === 409) {
      blocked.current = true;
      setConflict(CONFLICT_MESSAGE);
      setStatus("conflict");
      return;
    }
    setError(requestErrorMessage(err, "Something went wrong"));
  }, []);

  const reportErrorRef = React.useRef(reportError);
  reportErrorRef.current = reportError;

  const latest = React.useCallback(() => docRef.current, []);

  return {
    doc,
    latest,
    status,
    conflict,
    pointLoss,
    confirmPointLoss,
    error,
    setError,
    unsaved: status !== "saved",
    load,
    commit,
    adopt,
    replace,
    patchSheet,
    patchItem,
    markItemDirty,
    undo,
    redo,
    canUndo: depths.undo > 0,
    canRedo: depths.redo > 0,
    keepMine,
    flush,
    run,
    reportError,
  };
}

/** "This change lowers 3 students' points." */
export function pointLossMessage(losses: PointLoss[]): string {
  const n = losses.length;
  return n === 1
    ? "This change lowers 1 student's points."
    : `This change lowers ${n} students' points.`;
}

import { useCallback, useEffect, useRef, useState } from "react";
import {
  asAnswer,
  isItemLocked,
  isSubmitted,
  mergeGrade,
  mergeSave,
  responseFor,
  sameAnswer,
} from "~/lib/worksheets/student/answers";
import { useWorksheetsApi, worksheetError } from "~/services/worksheetsApi";
import type {
  AnswerValue,
  ItemOutcome,
  StudentSheet,
} from "~/types/worksheetStudent";

export type SaveState = "idle" | "saving" | "saved" | "error";

/** Errors after which the sheet can no longer take answers: reload it. */
const SESSION_ENDED = new Set(["not_open", "closed", "already_submitted"]);

export const UNSAVED_SUBMIT_ERROR =
  "Your latest answers aren't saved yet. Check your connection and try again.";

const SAVE_DEBOUNCE_MS = 700;
const RETRY_BASE_MS = 2000;
const RETRY_MAX_MS = 30000;
/** Rounds saveQueue sends before giving up on a student who keeps typing. */
const SAVE_ROUNDS = 3;

export function useWorksheetSession(worksheetId: number) {
  const api = useWorksheetsApi();
  const [sheet, setSheetState] = useState<StudentSheet | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [drafts, setDraftsState] = useState<Record<number, AnswerValue>>({});
  const [outcomes, setOutcomes] = useState<Record<number, ItemOutcome>>({});
  const [saveState, setSaveState] = useState<SaveState>("idle");
  const [checkingId, setCheckingId] = useState<number | null>(null);
  /** Correct checks in a row this session; a wrong or partial one resets it. */
  const [streak, setStreak] = useState(0);
  const [submitting, setSubmitting] = useState(false);
  const [passageOpen, setPassageOpen] = useState(false);
  const [activePassageId, setActivePassageId] = useState<number | null>(null);

  // The refs are updated synchronously with the state so async callbacks
  // never compare against a snapshot from before the last render.
  const sheetRef = useRef(sheet);
  const draftsRef = useRef(drafts);
  /** Answers changed since the last value the server stored or is storing. */
  const queue = useRef(new Map<number, AnswerValue>());
  /** Values sent to the server whose answer has not come back yet. */
  const inFlight = useRef(new Map<number, AnswerValue>());
  const timer = useRef<number | null>(null);
  const retryTimer = useRef<number | null>(null);
  const retries = useRef(0);
  const chain = useRef<Promise<unknown>>(Promise.resolve());

  const apiRef = useRef(api);
  apiRef.current = api;

  const setSheet = useCallback(
    (update: (previous: StudentSheet | null) => StudentSheet | null) => {
      sheetRef.current = update(sheetRef.current);
      setSheetState(sheetRef.current);
    },
    [],
  );

  const setDrafts = useCallback(
    (
      update: (
        previous: Record<number, AnswerValue>,
      ) => Record<number, AnswerValue>,
    ) => {
      draftsRef.current = update(draftsRef.current);
      setDraftsState(draftsRef.current);
    },
    [],
  );

  const dropDraft = useCallback(
    (itemId: number) => {
      setDrafts((previous) => {
        if (!(itemId in previous)) return previous;
        const next = { ...previous };
        delete next[itemId];
        return next;
      });
    },
    [setDrafts],
  );

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setDrafts(() => ({}));
    setOutcomes({});
    queue.current.clear();
    void api.get(worksheetId).then((result) => {
      if (cancelled) return;
      if (!result.success || !result.data) {
        setSheet(() => null);
        setError(worksheetError(result.error));
      } else {
        const data = result.data;
        setSheet(() => data);
        setError(null);
      }
      setLoading(false);
    });
    return () => {
      cancelled = true;
    };
  }, [api, worksheetId, setDrafts, setSheet]);

  /** Run work after everything already queued, one at a time. */
  const serial = useCallback(<T>(work: () => Promise<T>): Promise<T> => {
    const run = chain.current.then(work);
    chain.current = run.catch(() => undefined);
    return run;
  }, []);

  /**
   * The sheet can no longer take answers (closed, not open, submitted
   * elsewhere). Reload it so the items lock and Submit goes away, and drop
   * what can no longer be saved.
   */
  const endSession = useCallback(
    async (code: string | undefined) => {
      queue.current.clear();
      inFlight.current.clear();
      if (retryTimer.current != null) window.clearTimeout(retryTimer.current);
      setError(worksheetError(code));
      const current = sheetRef.current;
      if (!current) return;
      const result = await apiRef.current.get(current.worksheet.id);
      if (result.success && result.data) {
        const data = result.data;
        setSheet(() => data);
        setDrafts(() => ({}));
        setSaveState("idle");
      }
    },
    [setDrafts, setSheet],
  );

  const scheduleRetry = useCallback(() => {
    if (retryTimer.current != null) window.clearTimeout(retryTimer.current);
    const delay = Math.min(RETRY_BASE_MS * 2 ** retries.current, RETRY_MAX_MS);
    retries.current += 1;
    retryTimer.current = window.setTimeout(() => {
      retryTimer.current = null;
      void flushRef.current();
    }, delay);
  }, []);

  /** Send the queue. Resolves true when nothing is left unsaved. */
  const saveQueue = useCallback(
    async (keepalive: boolean): Promise<boolean> => {
      for (let round = 0; round < SAVE_ROUNDS; round++) {
        const current = sheetRef.current;
        if (!current) return queue.current.size === 0;
        if (queue.current.size === 0) return true;
        const batch = new Map(queue.current);
        for (const [id, value] of batch) inFlight.current.set(id, value);
        setSaveState("saving");
        const answers = [...batch.entries()].map(([itemId, value]) => ({
          itemId,
          value,
        }));
        const result = await apiRef.current.save(
          current.worksheet.id,
          answers,
          keepalive,
        );
        for (const id of batch.keys()) inFlight.current.delete(id);
        if (!result.success || !result.data) {
          if (SESSION_ENDED.has(result.error ?? "")) {
            await endSession(result.error);
            return false;
          }
          setSaveState("error");
          setError(worksheetError(result.error));
          scheduleRetry();
          return false;
        }
        retries.current = 0;
        const saved = result.data;
        setSheet((previous) =>
          previous ? mergeSave(previous, saved) : previous,
        );
        const locked = new Set(saved.locked);
        const savedIds = new Set(saved.saved.map((row) => row.itemId));
        for (const [id, value] of batch) {
          if (locked.has(id)) {
            queue.current.delete(id);
            continue;
          }
          const latest = queue.current.get(id);
          if (savedIds.has(id) && latest && sameAnswer(latest, value)) {
            queue.current.delete(id);
          }
        }
        for (const id of locked) dropDraft(id);
        setError(null);
        if (queue.current.size === 0) {
          setSaveState("saved");
          return true;
        }
      }
      return queue.current.size === 0;
    },
    [dropDraft, endSession, scheduleRetry, setSheet],
  );

  const flush = useCallback(
    (keepalive = false) => {
      if (timer.current != null) {
        window.clearTimeout(timer.current);
        timer.current = null;
      }
      return serial(() => saveQueue(keepalive));
    },
    [saveQueue, serial],
  );

  const flushRef = useRef(flush);
  flushRef.current = flush;

  const schedule = useCallback(() => {
    if (timer.current != null) window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => {
      timer.current = null;
      void flushRef.current();
    }, SAVE_DEBOUNCE_MS);
  }, []);

  useEffect(() => {
    const onHide = () => {
      void flushRef.current(true);
    };
    const onVisibility = () => {
      if (document.visibilityState === "hidden") onHide();
    };
    document.addEventListener("visibilitychange", onVisibility);
    window.addEventListener("pagehide", onHide);
    return () => {
      document.removeEventListener("visibilitychange", onVisibility);
      window.removeEventListener("pagehide", onHide);
      if (retryTimer.current != null) window.clearTimeout(retryTimer.current);
      void flushRef.current(true);
    };
  }, []);

  const lockedNow = useCallback((itemId: number): boolean => {
    const current = sheetRef.current;
    if (!current) return true;
    const item = current.items.find((candidate) => candidate.id === itemId);
    if (!item) return true;
    return isItemLocked(
      item,
      responseFor(current.responses, itemId),
      current.settings,
      current.score,
      current.window,
    );
  }, []);

  const update = useCallback(
    (itemId: number, value: AnswerValue) => {
      const current = sheetRef.current;
      if (!current || lockedNow(itemId)) return;
      setDrafts((previous) => ({ ...previous, [itemId]: value }));
      setOutcomes((previous) => {
        if (!previous[itemId]) return previous;
        const next = { ...previous };
        delete next[itemId];
        return next;
      });
      // Compare with what the server will hold once the request in flight
      // lands, not with the stored value it is about to replace.
      const baseline = inFlight.current.has(itemId)
        ? inFlight.current.get(itemId)!
        : asAnswer(responseFor(current.responses, itemId)?.value);
      if (sameAnswer(value, baseline)) queue.current.delete(itemId);
      else queue.current.set(itemId, value);
      schedule();
    },
    [lockedNow, schedule, setDrafts],
  );

  const valueFor = useCallback(
    (itemId: number): AnswerValue => {
      if (Object.prototype.hasOwnProperty.call(drafts, itemId)) {
        return drafts[itemId];
      }
      return asAnswer(responseFor(sheet?.responses, itemId)?.value);
    },
    [drafts, sheet],
  );

  const rememberOutcomes = (items: ItemOutcome[]) => {
    setOutcomes((previous) => {
      const next = { ...previous };
      for (const item of items) next[item.itemId] = item;
      return next;
    });
  };

  const checkItem = useCallback(
    (itemId: number) =>
      serial(async () => {
        const current = sheetRef.current;
        if (!current) return;
        if (timer.current != null) {
          window.clearTimeout(timer.current);
          timer.current = null;
        }
        await saveQueue(false);
        const value = Object.prototype.hasOwnProperty.call(
          draftsRef.current,
          itemId,
        )
          ? draftsRef.current[itemId]
          : asAnswer(responseFor(sheetRef.current?.responses, itemId)?.value);
        setCheckingId(itemId);
        inFlight.current.set(itemId, value);
        const result = await apiRef.current.check(
          current.worksheet.id,
          [itemId],
          [{ itemId, value }],
        );
        inFlight.current.delete(itemId);
        setCheckingId(null);
        if (!result.success || !result.data) {
          if (SESSION_ENDED.has(result.error ?? "")) {
            await endSession(result.error);
          } else {
            setError(worksheetError(result.error));
          }
          return;
        }
        setError(null);
        const outcome = result.data;
        setSheet((previous) =>
          previous ? mergeGrade(previous, outcome) : previous,
        );
        rememberOutcomes(outcome.items);
        const verdict = outcome.items.find((it) => it.itemId === itemId)?.state;
        if (verdict === "correct") setStreak((n) => n + 1);
        else if (verdict === "incorrect" || verdict === "partial") setStreak(0);
        // Keep anything typed while the check was in flight, unless the
        // check locked the item.
        const pending = queue.current.get(itemId);
        const draft = draftsRef.current[itemId];
        if (lockedNow(itemId)) {
          queue.current.delete(itemId);
          dropDraft(itemId);
          return;
        }
        if (pending && sameAnswer(pending, value)) queue.current.delete(itemId);
        if (draft === undefined || sameAnswer(draft, value)) dropDraft(itemId);
      }),
    [dropDraft, endSession, lockedNow, saveQueue, serial, setSheet],
  );

  const submit = useCallback(async () => {
    const current = sheetRef.current;
    if (!current) return;
    setSubmitting(true);
    const saved = await flush();
    if (!saved || queue.current.size > 0) {
      setSubmitting(false);
      // endSession already explained a closed or submitted sheet.
      const now = sheetRef.current;
      if (now && !now.window.closed && !isSubmitted(now.score)) {
        setError(UNSAVED_SUBMIT_ERROR);
      }
      return;
    }
    const result = await apiRef.current.submit(current.worksheet.id);
    setSubmitting(false);
    if (!result.success || !result.data) {
      if (SESSION_ENDED.has(result.error ?? "")) {
        await endSession(result.error);
      } else {
        setError(worksheetError(result.error));
      }
      return;
    }
    setError(null);
    const outcome = result.data;
    setSheet((previous) =>
      previous ? mergeGrade(previous, outcome) : previous,
    );
    rememberOutcomes(outcome.items);
    queue.current.clear();
    setDrafts(() => ({}));
  }, [endSession, flush, setDrafts, setSheet]);

  const openPassage = useCallback((id: number) => {
    setActivePassageId(id);
    const element = document.getElementById(`passage-${id}`);
    if (element && element.getClientRects().length > 0) {
      element.scrollIntoView({ behavior: "smooth", block: "nearest" });
      return;
    }
    setPassageOpen(true);
  }, []);

  return {
    sheet,
    loading,
    error,
    saveState,
    checkingId,
    streak,
    submitting,
    passageOpen,
    setPassageOpen,
    activePassageId,
    outcomes,
    valueFor,
    update,
    checkItem,
    submit,
    openPassage,
  };
}

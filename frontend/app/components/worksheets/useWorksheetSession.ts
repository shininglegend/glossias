import { useCallback, useEffect, useRef, useState } from "react";
import {
  asAnswer,
  isItemLocked,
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

export function useWorksheetSession(worksheetId: number) {
  const api = useWorksheetsApi();
  const [sheet, setSheet] = useState<StudentSheet | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [drafts, setDrafts] = useState<Record<number, AnswerValue>>({});
  const [outcomes, setOutcomes] = useState<Record<number, ItemOutcome>>({});
  const [saveState, setSaveState] = useState<SaveState>("idle");
  const [checkingId, setCheckingId] = useState<number | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [passageOpen, setPassageOpen] = useState(false);
  const [activePassageId, setActivePassageId] = useState<number | null>(null);

  const sheetRef = useRef(sheet);
  const draftsRef = useRef(drafts);
  const queue = useRef(new Map<number, AnswerValue>());
  const timer = useRef<number | null>(null);
  const chain = useRef(Promise.resolve());
  sheetRef.current = sheet;
  draftsRef.current = drafts;

  const apiRef = useRef(api);
  apiRef.current = api;

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setDrafts({});
    setOutcomes({});
    queue.current.clear();
    void api.get(worksheetId).then((result) => {
      if (cancelled) return;
      if (!result.success || !result.data) {
        setSheet(null);
        setError(worksheetError(result.error));
      } else {
        setSheet(result.data);
        setError(null);
      }
      setLoading(false);
    });
    return () => {
      cancelled = true;
    };
  }, [api, worksheetId]);

  const flush = useCallback((keepalive = false) => {
    const run = chain.current.then(() => saveQueue(keepalive));
    chain.current = run.then(
      () => undefined,
      () => undefined,
    );
    return run;
  }, []);

  const flushRef = useRef(flush);
  flushRef.current = flush;

  async function saveQueue(keepalive: boolean) {
    const current = sheetRef.current;
    if (!current || queue.current.size === 0) return;
    const batch = new Map(queue.current);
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
    if (!result.success || !result.data) {
      setSaveState("error");
      setError(worksheetError(result.error));
      return;
    }
    const saved = result.data;
    setSheet((previous) => (previous ? mergeSave(previous, saved) : previous));
    const locked = new Set(saved.locked);
    const savedIds = new Set(saved.saved.map((response) => response.itemId));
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
    if (locked.size > 0) {
      setDrafts((previous) => {
        const next = { ...previous };
        let changed = false;
        for (const id of locked) {
          if (id in next) {
            delete next[id];
            changed = true;
          }
        }
        return changed ? next : previous;
      });
    }
    setSaveState(queue.current.size === 0 ? "saved" : "saving");
    if (queue.current.size > 0) void flushRef.current(keepalive);
  }

  const schedule = useCallback(() => {
    if (timer.current != null) window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => {
      void flushRef.current();
    }, 700);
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
      if (timer.current != null) window.clearTimeout(timer.current);
      void flushRef.current(true);
    };
  }, []);

  const update = useCallback(
    (itemId: number, value: AnswerValue) => {
      const current = sheetRef.current;
      if (!current) return;
      const item = current.items.find((candidate) => candidate.id === itemId);
      if (!item) return;
      if (
        isItemLocked(
          item,
          responseFor(current.responses, itemId),
          current.settings,
          current.score,
          current.window,
        )
      ) {
        return;
      }
      setDrafts((previous) => ({ ...previous, [itemId]: value }));
      setOutcomes((previous) => {
        if (!previous[itemId]) return previous;
        const next = { ...previous };
        delete next[itemId];
        return next;
      });
      const server = asAnswer(responseFor(current.responses, itemId)?.value);
      if (sameAnswer(value, server)) queue.current.delete(itemId);
      else queue.current.set(itemId, value);
      schedule();
    },
    [schedule],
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

  const checkItem = useCallback(async (itemId: number) => {
    const current = sheetRef.current;
    if (!current) return;
    await flushRef.current();
    const value =
      draftsRef.current[itemId] ??
      asAnswer(responseFor(sheetRef.current?.responses, itemId)?.value);
    setCheckingId(itemId);
    const result = await apiRef.current.check(
      current.worksheet.id,
      [itemId],
      [{ itemId, value }],
    );
    setCheckingId(null);
    if (!result.success || !result.data) {
      setError(worksheetError(result.error));
      return;
    }
    setError(null);
    setSheet((previous) =>
      previous ? mergeGrade(previous, result.data!) : previous,
    );
    rememberOutcomes(result.data.items);
    queue.current.delete(itemId);
    setDrafts((previous) => {
      if (!(itemId in previous)) return previous;
      const next = { ...previous };
      delete next[itemId];
      return next;
    });
  }, []);

  const submit = useCallback(async () => {
    const current = sheetRef.current;
    if (!current) return;
    await flushRef.current();
    setSubmitting(true);
    const result = await apiRef.current.submit(current.worksheet.id);
    setSubmitting(false);
    if (!result.success || !result.data) {
      setError(worksheetError(result.error));
      return;
    }
    setError(null);
    setSheet((previous) =>
      previous ? mergeGrade(previous, result.data!) : previous,
    );
    rememberOutcomes(result.data.items);
    queue.current.clear();
    setDrafts({});
  }, []);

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

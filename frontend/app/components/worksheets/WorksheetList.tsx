import { useEffect, useMemo, useRef, useState } from "react";
import { useAuth, Show, SignInButton } from "~/lib/clerk";
import { useNavigate, useSearchParams } from "react-router";
import Button from "~/components/ui/Button";
import { Card, CardContent } from "~/components/ui/Card";
import PageContainer from "~/components/ui/PageContainer";
import { useUserContext } from "~/contexts/UserContext";
import { formatPoints } from "~/lib/worksheets/student/answers";
import { useWorksheetsApi, worksheetError } from "~/services/worksheetsApi";
import type { SheetSummary } from "~/types/worksheetStudent";

interface CourseOption {
  id: number;
  name: string;
}

function coursesFor(
  user: ReturnType<typeof useUserContext>["userInfo"],
): CourseOption[] {
  const names = new Map<number, string>();
  for (const course of user?.enrolled_courses ?? []) {
    names.set(course.course_id, course.name || course.course_number);
  }
  for (const course of user?.course_admin_rights ?? []) {
    if (!names.has(course.course_id)) {
      names.set(course.course_id, course.course_name || course.course_number);
    }
  }
  return [...names.entries()].map(([id, name]) => ({ id, name }));
}

function statusLabel(sheet: SheetSummary): string {
  if (!sheet.window.open) return "Not open yet";
  switch (sheet.status) {
    case "in_progress":
      return "In progress";
    case "submitted":
      return "Submitted";
    case "graded":
      return "Graded";
    default:
      return "Not started";
  }
}

function formatWhen(iso?: string): string | null {
  if (!iso) return null;
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return null;
  return date.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });
}

export function WorksheetList() {
  const { isLoaded, isSignedIn } = useAuth();
  if (!isLoaded)
    return (
      <PageContainer>
        <p className="text-slate-600">Loading worksheets…</p>
      </PageContainer>
    );
  if (!isSignedIn) {
    return (
      <PageContainer>
        <Show when="signed-out">
          <SignInButton>
            <Button type="button">Sign in</Button>
          </SignInButton>
        </Show>
      </PageContainer>
    );
  }
  return <SignedInList />;
}

function SignedInList() {
  const { userInfo, loading: userLoading } = useUserContext();
  const api = useWorksheetsApi();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const courses = useMemo(() => coursesFor(userInfo), [userInfo]);
  const requested = Number(params.get("course"));
  const courseId = courses.some((course) => course.id === requested)
    ? requested
    : courses.length === 1
      ? courses[0].id
      : undefined;
  const [sheets, setSheets] = useState<SheetSummary[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Bumped only by the "Try again" button.
  const [attempt, setAttempt] = useState(0);
  // The list loads once per course (and per explicit retry), never because
  // `api` changed identity: a failed or rate-limited request must not be
  // able to re-trigger itself through a re-render.
  const apiRef = useRef(api);
  apiRef.current = api;

  useEffect(() => {
    if (!courseId) return;
    let cancelled = false;
    setLoading(true);
    void apiRef.current.list(courseId).then((result) => {
      if (cancelled) return;
      if (!result.success || !result.data) {
        setError(worksheetError(result.error));
        setSheets([]);
      } else {
        setSheets(result.data);
        setError(null);
      }
      setLoading(false);
    });
    return () => {
      cancelled = true;
    };
  }, [courseId, attempt]);

  const weeks = useMemo(() => {
    const grouped = new Map<number, SheetSummary[]>();
    for (const sheet of sheets) {
      const rows = grouped.get(sheet.week) ?? [];
      rows.push(sheet);
      grouped.set(sheet.week, rows);
    }
    return [...grouped.entries()];
  }, [sheets]);

  return (
    <PageContainer>
      <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
        <h1 className="text-3xl font-bold tracking-tight text-slate-900">
          Worksheets
        </h1>
        {courses.length > 1 && (
          <label className="text-sm text-slate-600">
            Course
            <select
              className="mt-1 block rounded-md border border-slate-300 bg-white px-2 py-1"
              value={courseId ?? ""}
              onChange={(event) => {
                const next = new URLSearchParams(params);
                if (event.target.value) next.set("course", event.target.value);
                else next.delete("course");
                setParams(next);
              }}
            >
              <option value="">Select a course</option>
              {courses.map((course) => (
                <option key={course.id} value={course.id}>
                  {course.name}
                </option>
              ))}
            </select>
          </label>
        )}
      </div>

      {userLoading ? (
        <p className="text-slate-600">Loading worksheets…</p>
      ) : courses.length === 0 ? (
        <p className="text-slate-600">No course yet.</p>
      ) : !courseId ? (
        <p className="text-slate-600">Select a course.</p>
      ) : loading ? (
        <p className="text-slate-600">Loading worksheets…</p>
      ) : error ? (
        <div role="alert" className="flex flex-col items-start gap-3">
          <p className="text-rose-700">{error}</p>
          <Button
            type="button"
            variant="secondary"
            onClick={() => setAttempt((n) => n + 1)}
          >
            Try again
          </Button>
        </div>
      ) : sheets.length === 0 ? (
        <p className="text-slate-600">No worksheets yet.</p>
      ) : (
        weeks.map(([week, rows]) => (
          <section key={week} className="mb-8">
            <h2 className="mb-3 text-xl font-semibold text-slate-900">
              Week {week}
            </h2>
            <div className="grid gap-4 sm:grid-cols-2">
              {rows.map((sheet) => (
                <SheetCard
                  key={sheet.id}
                  sheet={sheet}
                  onOpen={() => navigate(`/worksheets/${sheet.id}`)}
                />
              ))}
            </div>
          </section>
        ))
      )}
    </PageContainer>
  );
}

function SheetCard({
  sheet,
  onOpen,
}: {
  sheet: SheetSummary;
  onOpen: () => void;
}) {
  const due = formatWhen(sheet.window.dueAt);
  const open = sheet.window.open;
  const scored = sheet.status !== "not_started";
  return (
    <Card>
      <CardContent className="flex flex-col gap-3 p-5">
        <div>
          <h3 className="text-lg font-semibold text-slate-900">
            {sheet.code}
            {sheet.title ? ` · ${sheet.title}` : ""}
          </h3>
          <p className="mt-1 text-sm text-slate-500">
            {statusLabel(sheet)}
            {scored &&
              ` · ${formatPoints(sheet.points)} / ${formatPoints(sheet.maxPoints)}`}
            {sheet.pendingCount > 0 && " · Waiting for a grade"}
            {sheet.window.late && !sheet.window.closed && " · Late"}
            {due && ` · Due ${due}`}
          </p>
        </div>
        <Button
          type="button"
          className="self-start"
          variant={open ? "primary" : "secondary"}
          disabled={!open}
          onClick={onOpen}
        >
          {open ? "Open" : "Not open yet"}
        </Button>
      </CardContent>
    </Card>
  );
}

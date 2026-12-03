import { useEffect, useState } from "react";
import { useUserContext, isUserAdminOfCourses } from "~/contexts/UserContext";
import { useAuthenticatedFetch } from "~/lib/authFetch";
import { useCoursesApi, type CourseSection } from "~/services/coursesApi";
import CourseSelector from "~/components/ui/CourseSelector";
import Button from "~/components/ui/Button";
import { Card } from "~/components/ui/Card";
import Label from "~/components/ui/Label";
import Badge from "~/components/ui/Badge";

type Cell = {
  worksheet_id: number;
  status?: string;
  points?: number;
  max_points?: number;
  pending_count?: number;
  submitted_at?: string;
};

type WorksheetColumn = {
  id: number;
  code: string;
  title?: string;
  expected_points?: number;
  total_points: number;
  total_max: number;
};

type StudentRow = {
  user_id: string;
  email: string;
  name: string;
  cells: Cell[];
  total_points: number;
  total_max: number;
};

type Matrix = {
  course_id: number;
  section: string;
  worksheets: WorksheetColumn[];
  students: StudentRow[];
  total_points: number;
  total_max: number;
};

type AnswerPart = {
  part_key?: string;
  value?: unknown;
  state?: string;
  feedback?: string;
  points_awarded?: number;
};

type Answer = {
  item_id: number;
  position: number;
  type: string;
  points: number;
  prompt?: string;
  answer_key?: unknown;
  deleted?: boolean;
  parts: AnswerPart[];
};

type Detail = {
  worksheet: WorksheetColumn;
  student: StudentRow;
  score?: Cell;
  answers: Answer[];
};

type Reading = {
  user_id: string;
  email?: string;
  name?: string;
  worksheet_id: number;
  code: string;
  label?: string;
  pair_key?: string;
  minutes: number;
  seconds: number;
  total_seconds: number;
};

function pointsText(points: number | undefined, max: number | undefined) {
  if (points == null) return "—";
  if (max == null) return String(points);
  return `${points}/${max}`;
}

function answerText(value: unknown) {
  if (value == null) return "";
  if (typeof value === "string") return value;
  return JSON.stringify(value);
}

export default function Gradebook() {
  const { userInfo, loading } = useUserContext();
  const authenticatedFetch = useAuthenticatedFetch();
  const coursesApi = useCoursesApi();
  const [courseId, setCourseId] = useState<number | undefined>();
  const [sections, setSections] = useState<CourseSection[]>([]);
  const [section, setSection] = useState("all");
  const [matrix, setMatrix] = useState<Matrix | null>(null);
  const [speeds, setSpeeds] = useState<Reading[]>([]);
  const [detail, setDetail] = useState<Detail | null>(null);
  const [selected, setSelected] = useState<{
    userId: string;
    worksheetId: number;
  } | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!courseId) {
      setSections([]);
      setSection("all");
      return;
    }
    let cancelled = false;
    coursesApi
      .getCourseSections(courseId)
      .then((res) => {
        if (!cancelled) setSections(res.sections ?? []);
      })
      .catch(() => {
        if (!cancelled) setSections([]);
      });
    return () => {
      cancelled = true;
    };
  }, [courseId, coursesApi]);

  useEffect(() => {
    if (!courseId) {
      setMatrix(null);
      setSpeeds([]);
      setDetail(null);
      setSelected(null);
      return;
    }
    let cancelled = false;
    setBusy(true);
    setError(null);
    setDetail(null);
    setSelected(null);
    const sectionQuery = encodeURIComponent(section || "all");
    const matrixURL = `/api/admin/worksheets/gradebook?course_id=${courseId}&section=${sectionQuery}`;
    const speedURL = `/api/admin/worksheets/gradebook/reading-speed?course_id=${courseId}&section=${sectionQuery}`;
    Promise.all([authenticatedFetch(matrixURL), authenticatedFetch(speedURL)])
      .then(async ([matrixRes, speedRes]) => {
        const matrixJSON = await matrixRes.json();
        const speedJSON = await speedRes.json();
        if (cancelled) return;
        if (!matrixRes.ok || !matrixJSON.success) {
          throw new Error(matrixJSON.error || `HTTP ${matrixRes.status}`);
        }
        if (!speedRes.ok || !speedJSON.success) {
          throw new Error(speedJSON.error || `HTTP ${speedRes.status}`);
        }
        setMatrix(matrixJSON.data);
        setSpeeds(speedJSON.data ?? []);
      })
      .catch((err: unknown) => {
        if (cancelled) return;
        setMatrix(null);
        setSpeeds([]);
        setError(
          err instanceof Error ? err.message : "Failed to load gradebook",
        );
      })
      .finally(() => {
        if (!cancelled) setBusy(false);
      });
    return () => {
      cancelled = true;
    };
  }, [courseId, section, authenticatedFetch]);

  async function openCell(userId: string, worksheetId: number) {
    if (!courseId) return;
    setSelected({ userId, worksheetId });
    setError(null);
    const res = await authenticatedFetch(
      `/api/admin/worksheets/${worksheetId}/students/${encodeURIComponent(userId)}?course_id=${courseId}`,
    );
    const json = await res.json();
    if (!res.ok || !json.success) {
      setDetail(null);
      setError(json.error || `HTTP ${res.status}`);
      return;
    }
    setDetail(json.data);
  }

  async function exportCSV() {
    if (!courseId) return;
    const sectionQuery = encodeURIComponent(section || "all");
    const res = await authenticatedFetch(
      `/api/admin/worksheets/gradebook.csv?course_id=${courseId}&section=${sectionQuery}`,
    );
    if (!res.ok) {
      const text = await res.text();
      setError(text || `HTTP ${res.status}`);
      return;
    }
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `gradebook-${courseId}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  }

  if (loading) {
    return (
      <main className="mx-auto max-w-6xl px-4 py-6">
        <p>Loading...</p>
      </main>
    );
  }

  if (!userInfo || !isUserAdminOfCourses(userInfo)) {
    return (
      <main className="mx-auto max-w-6xl px-4 py-6">
        <h1 className="text-2xl font-semibold">Gradebook</h1>
        <p className="mt-2 text-slate-600">Course admin privileges required.</p>
      </main>
    );
  }

  const visibleSpeeds = selected
    ? speeds.filter((row) => row.user_id === selected.userId)
    : speeds;

  return (
    <main className="mx-auto max-w-6xl px-4 py-6">
      <div className="mb-4 flex flex-wrap items-end justify-between gap-4">
        <h1 className="text-3xl font-semibold tracking-tight">Gradebook</h1>
        <Button
          variant="outline"
          disabled={!courseId || busy}
          onClick={() => void exportCSV()}
        >
          Export for Populi
        </Button>
      </div>

      <Card className="mb-4 p-4">
        <div className="grid gap-4 sm:grid-cols-2">
          <CourseSelector
            id="gradebook-course"
            label="Course"
            parentsOnly
            value={courseId}
            onChange={(id) => {
              setCourseId(id);
              setSection("all");
            }}
          />
          {sections.length > 0 && (
            <div>
              <Label htmlFor="gradebook-section" className="mb-2">
                Section
              </Label>
              <select
                id="gradebook-section"
                value={section}
                onChange={(e) => setSection(e.target.value)}
                className="w-full rounded-md border border-gray-300 px-3 py-2 shadow-sm focus:border-primary-500 focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="all">All Sections</option>
                <option value="unassigned">Unassigned</option>
                {sections.map((item) => (
                  <option key={item.course_id} value={item.course_id}>
                    {item.course_number} — {item.name}
                  </option>
                ))}
              </select>
            </div>
          )}
        </div>
      </Card>

      {error && <p className="mb-4 text-sm text-rose-700">{error}</p>}
      {busy && <p className="mb-4 text-sm text-slate-500">Loading...</p>}

      {matrix && (
        <div className="overflow-x-auto">
          <table className="w-full border-collapse border border-gray-300 bg-white text-sm">
            <thead>
              <tr className="bg-gray-100">
                <th className="border border-gray-300 p-2 text-left">
                  Student
                </th>
                {matrix.worksheets.map((sheet) => (
                  <th
                    key={sheet.id}
                    className="border border-gray-300 p-2 text-center"
                    title={sheet.title || sheet.code}
                  >
                    {sheet.code}
                  </th>
                ))}
                <th className="border border-gray-300 p-2 text-center">
                  Total
                </th>
              </tr>
            </thead>
            <tbody>
              {matrix.students.length === 0 ? (
                <tr>
                  <td
                    className="border border-gray-300 p-3 text-slate-500"
                    colSpan={matrix.worksheets.length + 2}
                  >
                    No students.
                  </td>
                </tr>
              ) : (
                matrix.students.map((student) => (
                  <tr key={student.user_id} className="hover:bg-gray-50">
                    <td className="border border-gray-300 p-2">
                      <div className="font-medium">
                        {student.name || student.email}
                      </div>
                      <div className="text-xs text-slate-500">
                        {student.email}
                      </div>
                    </td>
                    {student.cells.map((cell) => (
                      <td
                        key={cell.worksheet_id}
                        className="border border-gray-300 p-1 text-center"
                      >
                        <button
                          type="button"
                          className="w-full rounded px-2 py-1 hover:bg-primary-50"
                          onClick={() =>
                            void openCell(student.user_id, cell.worksheet_id)
                          }
                          aria-label={`Answers for ${student.name || student.email} on ${matrix.worksheets.find((sheet) => sheet.id === cell.worksheet_id)?.code ?? cell.worksheet_id}`}
                        >
                          {pointsText(cell.points, cell.max_points)}
                          {cell.pending_count ? (
                            <Badge variant="warning" className="ml-1">
                              {cell.pending_count}
                            </Badge>
                          ) : null}
                        </button>
                      </td>
                    ))}
                    <td className="border border-gray-300 p-2 text-center font-medium">
                      {pointsText(student.total_points, student.total_max)}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
            {matrix.students.length > 0 && (
              <tfoot>
                <tr className="bg-gray-50 font-medium">
                  <td className="border border-gray-300 p-2">Total</td>
                  {matrix.worksheets.map((sheet) => (
                    <td
                      key={sheet.id}
                      className="border border-gray-300 p-2 text-center"
                    >
                      {pointsText(sheet.total_points, sheet.total_max)}
                    </td>
                  ))}
                  <td className="border border-gray-300 p-2 text-center">
                    {pointsText(matrix.total_points, matrix.total_max)}
                  </td>
                </tr>
              </tfoot>
            )}
          </table>
        </div>
      )}

      {detail && (
        <Card className="mt-6 p-4">
          <h2 className="text-lg font-semibold">
            {detail.student.name || detail.student.email} ·{" "}
            {detail.worksheet.code}
          </h2>
          {detail.score?.status && (
            <p className="mt-1 text-sm text-slate-500">
              {pointsText(detail.score.points, detail.score.max_points)}{" "}
              {detail.score.status}
            </p>
          )}
          <ul className="mt-4 flex flex-col gap-3">
            {detail.answers.map((answer) => (
              <li
                key={answer.item_id}
                className="border-t border-slate-200 pt-3"
              >
                <div className="flex flex-wrap items-center gap-2 text-sm">
                  <span className="font-medium">
                    {answer.position}. {answer.type}
                  </span>
                  {answer.deleted && <Badge variant="muted">Removed</Badge>}
                  <span className="text-slate-500">{answer.points} pt</span>
                </div>
                {answer.prompt && <p className="mt-1">{answer.prompt}</p>}
                {answer.parts.length === 0 ? (
                  <p className="mt-1 text-sm text-slate-500">No answer</p>
                ) : (
                  answer.parts.map((part, index) => (
                    <div
                      key={`${answer.item_id}-${part.part_key ?? index}`}
                      className="mt-1 text-sm"
                    >
                      {part.part_key && (
                        <span className="mr-2 text-slate-500">
                          {part.part_key}
                        </span>
                      )}
                      <span>{answerText(part.value) || "No answer"}</span>
                      {part.state && (
                        <span className="ml-2 text-slate-500">
                          {part.state}
                        </span>
                      )}
                      {part.points_awarded != null && (
                        <span className="ml-2">{part.points_awarded}</span>
                      )}
                      {part.feedback && (
                        <p className="text-slate-600">{part.feedback}</p>
                      )}
                    </div>
                  ))
                )}
                {answer.answer_key != null && (
                  <p className="mt-1 text-xs text-slate-500">
                    Key: {answerText(answer.answer_key)}
                  </p>
                )}
              </li>
            ))}
          </ul>
        </Card>
      )}

      {matrix && (
        <section className="mt-8">
          <h2 className="mb-3 text-lg font-semibold">Reading speed</h2>
          {visibleSpeeds.length === 0 ? (
            <p className="text-sm text-slate-500">No reading times.</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full border-collapse border border-gray-300 bg-white text-sm">
                <thead>
                  <tr className="bg-gray-100">
                    <th className="border border-gray-300 p-2 text-left">
                      Student
                    </th>
                    <th className="border border-gray-300 p-2 text-left">
                      Worksheet
                    </th>
                    <th className="border border-gray-300 p-2 text-left">
                      Reading
                    </th>
                    <th className="border border-gray-300 p-2 text-right">
                      Time
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {visibleSpeeds.map((row) => (
                    <tr
                      key={`${row.user_id}-${row.worksheet_id}-${row.label}-${row.pair_key}`}
                    >
                      <td className="border border-gray-300 p-2">
                        {row.name || row.email}
                      </td>
                      <td className="border border-gray-300 p-2">{row.code}</td>
                      <td className="border border-gray-300 p-2">
                        {row.label}
                        {row.pair_key ? ` (${row.pair_key})` : ""}
                      </td>
                      <td className="border border-gray-300 p-2 text-right">
                        {row.minutes} min {row.seconds} sec
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}
    </main>
  );
}

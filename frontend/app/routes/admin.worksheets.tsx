import React from "react";
import { Link, useNavigate } from "react-router";
import Button from "~/components/ui/Button";
import CourseSelector from "~/components/ui/CourseSelector";
import Input from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import { Card, CardContent } from "~/components/ui/Card";
import { pageMeta } from "~/lib/pageTitle";
import { useSelectedCourse } from "~/lib/selectedCourse";
import { useWorksheetEditorApi } from "~/services/worksheetEditorApi";
import { worksheetLanguages, type EditorSheet } from "~/lib/worksheets/editor";
import { weeklyTemplates } from "~/lib/worksheets/quickentry";

export function meta() {
  return pageMeta("Worksheet editor");
}

export default function AdminWorksheets() {
  const api = useWorksheetEditorApi();
  const navigate = useNavigate();
  const [courseId, setCourseId] = useSelectedCourse();
  const [sheets, setSheets] = React.useState<EditorSheet[]>([]);
  const [code, setCode] = React.useState("");
  const [title, setTitle] = React.useState("");
  // Empty until the teacher picks one or the course's worksheets show it:
  // a worksheet is never silently made Hebrew.
  const [language, setLanguage] = React.useState("");
  const [loaded, setLoaded] = React.useState(false);
  const [template, setTemplate] = React.useState("weekly-a");
  const [story, setStory] = React.useState("");
  const [chapter, setChapter] = React.useState("");
  const [cards, setCards] = React.useState("");
  const [lecture, setLecture] = React.useState("");
  const [sourceId, setSourceId] = React.useState("");
  const [destCourse, setDestCourse] = React.useState<number | undefined>();
  const [error, setError] = React.useState<string | null>(null);

  React.useEffect(() => {
    if (!courseId) return;
    // A late answer for a course no longer selected must not set this
    // course's list or default language.
    let live = true;
    api
      .list(courseId)
      .then((page) => {
        if (!live) return;
        const rows = page.worksheets ?? [];
        setSheets(rows);
        setLoaded(true);
        const known = rows.find((row) => row.languageCode)?.languageCode;
        if (known) setLanguage((picked) => picked || known);
      })
      .catch((err: unknown) => {
        if (!live) return;
        setError(
          err instanceof Error ? err.message : "Could not load worksheets",
        );
      });
    return () => {
      live = false;
    };
  }, [api, courseId]);

  function pickCourse(id: number | undefined) {
    setCourseId(id);
    setSourceId("");
    setSheets([]);
    setLoaded(false);
    setLanguage("");
  }

  // One row per week, its parts side by side.
  const byWeek = React.useMemo(() => {
    const weeks = new Map<number, EditorSheet[]>();
    for (const sheet of sheets) {
      weeks.set(sheet.week, [...(weeks.get(sheet.week) ?? []), sheet]);
    }
    return [...weeks.entries()]
      .sort(([a], [b]) => a - b)
      .map(([week, rows]): [number, EditorSheet[]] => [
        week,
        rows.sort((a, b) => a.part - b.part),
      ]);
  }, [sheets]);

  const courseLanguage = sheets.find((row) => row.languageCode)?.languageCode;

  async function create() {
    if (!courseId || !code.trim() || !language) return;
    try {
      const sheet = await api.create(
        courseId,
        code.trim(),
        title.trim(),
        language,
      );
      navigate(`/admin/worksheets/${sheet.id}`);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not create the worksheet",
      );
    }
  }

  async function fromTemplate() {
    if (!courseId || !code.trim() || !language) return;
    try {
      const doc = await api.fromTemplate(
        courseId,
        template,
        code.trim(),
        title.trim(),
        language,
        { story, chapter, cards, lecture },
      );
      navigate(`/admin/worksheets/${doc.worksheet.id}`);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not apply the template",
      );
    }
  }

  async function copySheet() {
    if (!courseId || !sourceId || !code.trim()) return;
    try {
      const sheet = await api.copySheet(
        Number(sourceId),
        code.trim(),
        courseId,
        title.trim(),
      );
      navigate(`/admin/worksheets/${sheet.id}`);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not copy the worksheet",
      );
    }
  }

  async function copySet() {
    if (!courseId || !destCourse) return;
    try {
      await api.copySet(courseId, destCourse);
      setError(null);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not copy the worksheets",
      );
    }
  }

  return (
    <div className="mx-auto flex max-w-7xl flex-col gap-4 p-4">
      <CourseSelector value={courseId} onChange={pickCourse} />
      {error && <p className="text-sm text-rose-700">{error}</p>}
      <div className="grid items-start gap-4 md:grid-cols-[minmax(0,24rem)_minmax(0,1fr)]">
        <Card>
          <CardContent className="flex flex-col gap-3">
            <div>
              <Label htmlFor="new-code">Code</Label>
              <Input
                id="new-code"
                placeholder="Week.part, e.g. 7.3 (unique in the course)"
                value={code}
                onChange={(event) => setCode(event.target.value)}
              />
            </div>
            <div>
              <Label htmlFor="new-title">Title</Label>
              <Input
                id="new-title"
                value={title}
                onChange={(event) => setTitle(event.target.value)}
              />
            </div>
            <div>
              <Label htmlFor="new-language">Language</Label>
              <select
                id="new-language"
                className="h-9 w-full rounded-md border border-slate-300 px-2 text-sm"
                value={language}
                onChange={(event) => setLanguage(event.target.value)}
              >
                <option value="" disabled>
                  Choose a language
                </option>
                {worksheetLanguages.map((row) => (
                  <option key={row.code} value={row.code}>
                    {row.label}
                  </option>
                ))}
              </select>
            </div>
            {courseId && !language && loaded && (
              <p className="text-xs text-slate-600">
                This course has no worksheets yet. Choose the language for new
                worksheets and templates.
              </p>
            )}
            {courseId && language && courseLanguage && (
              <p className="text-xs text-slate-600">
                {language === courseLanguage
                  ? "Matches this course's other worksheets."
                  : "This course's other worksheets use a different language."}
              </p>
            )}
            <Button
              type="button"
              onClick={() => void create()}
              disabled={!courseId || !language}
            >
              New worksheet
            </Button>
            <div>
              <Label htmlFor="weekly-template">Weekly template</Label>
              <select
                id="weekly-template"
                className="h-9 w-full rounded-md border border-slate-300 px-2 text-sm"
                value={template}
                onChange={(event) => setTemplate(event.target.value)}
              >
                {weeklyTemplates.map((item) => (
                  <option key={item.name} value={item.name}>
                    {item.label}
                  </option>
                ))}
              </select>
            </div>
            <div className="grid gap-2 sm:grid-cols-2">
              <Input
                aria-label="Story"
                placeholder="Story, such as 02a"
                value={story}
                onChange={(event) => setStory(event.target.value)}
              />
              <Input
                aria-label="Chapter"
                placeholder="Chapter"
                value={chapter}
                onChange={(event) => setChapter(event.target.value)}
              />
              <Input
                aria-label="Cards"
                placeholder="Flashcards"
                value={cards}
                onChange={(event) => setCards(event.target.value)}
              />
              <Input
                aria-label="Lecture"
                placeholder="Lecture"
                value={lecture}
                onChange={(event) => setLecture(event.target.value)}
              />
            </div>
            <Button
              type="button"
              variant="secondary"
              onClick={() => void fromTemplate()}
              disabled={!courseId || !language}
            >
              New from template
            </Button>
            <div>
              <Label htmlFor="copy-source">
                Copy from an existing worksheet
              </Label>
              <select
                id="copy-source"
                className="h-9 w-full rounded-md border border-slate-300 px-2 text-sm"
                value={sourceId}
                onChange={(event) => setSourceId(event.target.value)}
              >
                <option value="" disabled>
                  Choose a worksheet
                </option>
                {sheets.map((sheet) => (
                  <option key={sheet.id} value={sheet.id}>
                    {sheet.code} {sheet.title}
                  </option>
                ))}
              </select>
              <p className="mt-1 text-xs text-slate-600">
                Uses the Code above (and the Title, if filled in). The copy is a
                draft with the same items and language; answers are not copied.
              </p>
            </div>
            <Button
              type="button"
              variant="secondary"
              onClick={() => void copySheet()}
              disabled={!courseId || !sourceId || !code.trim()}
            >
              New from existing worksheet
            </Button>
            <div>
              <Label htmlFor="dest-course">
                Copy this course's worksheets to
              </Label>
              <CourseSelector value={destCourse} onChange={setDestCourse} />
            </div>
            <Button
              type="button"
              variant="outline"
              onClick={() => void copySet()}
              disabled={!courseId || !destCourse}
            >
              Copy set
            </Button>
          </CardContent>
        </Card>
        <section aria-label="Worksheets">
          <h2 className="mb-2 text-lg font-semibold text-slate-900">
            Worksheets
          </h2>
          {sheets.length === 0 ? (
            <p className="text-sm text-slate-600">
              {courseId
                ? "No worksheets"
                : "Choose a course to see its worksheets."}
            </p>
          ) : (
            <ol className="flex flex-col gap-2">
              {byWeek.map(([week, rows]) => (
                <li
                  key={week}
                  className="grid items-stretch gap-2 sm:grid-cols-[4.5rem_repeat(3,minmax(0,1fr))]"
                >
                  <span className="whitespace-nowrap pt-2 text-sm font-medium text-slate-500">
                    Week {week}
                  </span>
                  {rows.map((sheet) => (
                    <div
                      key={sheet.id}
                      className="flex flex-col rounded-md border border-slate-200 px-3 py-2 text-sm"
                    >
                      <Link
                        className="font-medium text-slate-900"
                        to={`/admin/worksheets/${sheet.id}`}
                      >
                        {sheet.code} {sheet.title}
                      </Link>
                      <span className="mt-auto flex items-center justify-between gap-2 pt-1 text-xs text-slate-500">
                        {sheet.status}
                        <Link
                          className="text-primary-700 underline"
                          to={`/admin/worksheets/${sheet.id}/review`}
                        >
                          Review answers
                        </Link>
                      </span>
                    </div>
                  ))}
                </li>
              ))}
            </ol>
          )}
        </section>
      </div>
    </div>
  );
}

import React from "react";
import { Link, useNavigate } from "react-router";
import Button from "~/components/ui/Button";
import CourseSelector from "~/components/ui/CourseSelector";
import Input from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import { Card, CardContent } from "~/components/ui/Card";
import { pageMeta } from "~/lib/pageTitle";
import { useWorksheetEditorApi } from "~/services/worksheetEditorApi";
import { worksheetLanguages, type EditorSheet } from "~/lib/worksheets/editor";
import { weeklyTemplates } from "~/lib/worksheets/quickentry";

export function meta() {
  return pageMeta("Worksheet editor");
}

export default function AdminWorksheets() {
  const api = useWorksheetEditorApi();
  const navigate = useNavigate();
  const [courseId, setCourseId] = React.useState<number | undefined>();
  const [sheets, setSheets] = React.useState<EditorSheet[]>([]);
  const [code, setCode] = React.useState("");
  const [title, setTitle] = React.useState("");
  const [language, setLanguage] = React.useState("he");
  const [template, setTemplate] = React.useState("weekly-a");
  const [story, setStory] = React.useState("");
  const [chapter, setChapter] = React.useState("");
  const [cards, setCards] = React.useState("");
  const [lecture, setLecture] = React.useState("");
  const [destCourse, setDestCourse] = React.useState<number | undefined>();
  const [error, setError] = React.useState<string | null>(null);

  React.useEffect(() => {
    if (!courseId) return;
    api
      .list(courseId)
      .then((page) => setSheets(page.worksheets ?? []))
      .catch((err: unknown) => {
        setError(
          err instanceof Error ? err.message : "Could not load worksheets",
        );
      });
  }, [api, courseId]);

  async function create() {
    if (!courseId || !code.trim()) return;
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
    if (!courseId || !code.trim()) return;
    try {
      const doc = await api.fromTemplate(
        courseId,
        template,
        code.trim(),
        title.trim(),
        { story, chapter, cards, lecture },
      );
      navigate(`/admin/worksheets/${doc.worksheet.id}`);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not apply the template",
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
    <div className="mx-auto flex max-w-3xl flex-col gap-4 p-4">
      <CourseSelector value={courseId} onChange={setCourseId} />
      {error && <p className="text-sm text-rose-700">{error}</p>}
      <ul className="flex flex-col gap-2">
        {sheets.map((sheet) => (
          <li key={sheet.id}>
            <Link
              className="block rounded-md border border-slate-200 px-3 py-2"
              to={`/admin/worksheets/${sheet.id}`}
            >
              {sheet.code} {sheet.title}{" "}
              <span className="text-slate-500">{sheet.status}</span>
            </Link>
          </li>
        ))}
      </ul>
      <Card>
        <CardContent className="flex flex-col gap-3">
          <div>
            <Label htmlFor="new-code">Code</Label>
            <Input
              id="new-code"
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
              {worksheetLanguages.map((row) => (
                <option key={row.code} value={row.code}>
                  {row.label}
                </option>
              ))}
            </select>
          </div>
          <Button
            type="button"
            onClick={() => void create()}
            disabled={!courseId}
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
            disabled={!courseId || language !== "he"}
          >
            New from template
          </Button>
          {language !== "he" && (
            <p className="text-xs text-slate-600">
              The weekly templates are Hebrew only.
            </p>
          )}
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
    </div>
  );
}

import React from "react";
import { Link, useNavigate } from "react-router";
import Button from "~/components/ui/Button";
import CourseSelector from "~/components/ui/CourseSelector";
import Input from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import { Card, CardContent } from "~/components/ui/Card";
import { pageMeta } from "~/lib/pageTitle";
import { useWorksheetEditorApi } from "~/services/worksheetEditorApi";
import type { EditorSheet } from "~/lib/worksheets/editor";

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
    const sheet = await api.create(courseId, code.trim(), title.trim(), "he");
    navigate(`/admin/worksheets/${sheet.id}`);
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
          <Button
            type="button"
            onClick={() => void create()}
            disabled={!courseId}
          >
            New worksheet
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}

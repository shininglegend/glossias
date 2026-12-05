import React from "react";

import { cn } from "~/lib/cn";
import Button from "~/components/ui/Button";
import { Card, CardContent, CardHeader } from "~/components/ui/Card";
import Input from "~/components/ui/Input";
import Label from "~/components/ui/Label";
import Textarea from "~/components/ui/Textarea";
import { pointLossMessage } from "~/components/worksheets/editor/useEditorDoc";
import {
  POINT_LOSS_ERROR,
  type PointLoss,
} from "~/services/worksheetEditorApi";
import {
  useWorksheetRequest,
  WorksheetRequestError,
} from "~/services/worksheetRequest";
import {
  cellID,
  cellState,
  chartFromTable,
  cycleCell,
  emptyKey,
  generateChart,
  panelText,
  shapes,
  upsertPanel,
  verbsFromLines,
  type ChartDefinition,
  type ChartKey,
  type ChartPanel,
} from "~/lib/worksheets/charts";

interface ApiChart {
  id: number;
  courseId: number;
  key: string;
  definition: ChartDefinition;
  answerKey: ChartKey;
}

interface Props {
  courseId: string;
}

const panels: { kind: ChartPanel["kind"]; label: string }[] = [
  { kind: "vowel_template", label: "Vowel template" },
  { kind: "model", label: "Model paradigm" },
  { kind: "infinitive", label: "Infinitive and imperative" },
];

export default function ChartBuilder({ courseId }: Props) {
  const request = useWorksheetRequest();
  const [charts, setCharts] = React.useState<ApiChart[]>([]);
  const [chartId, setChartId] = React.useState<number | null>(null);
  const [chartKey, setChartKey] = React.useState("");
  const [shape, setShape] = React.useState("qatal");
  const [verbs, setVerbs] = React.useState("");
  const [paste, setPaste] = React.useState("");
  const [definition, setDefinition] = React.useState<ChartDefinition | null>(
    null,
  );
  const [answerKey, setAnswerKey] = React.useState<ChartKey>(emptyKey());
  const [hintRows, setHintRows] = React.useState("");
  const [hintText, setHintText] = React.useState("");
  const [hintLink, setHintLink] = React.useState("");
  const [hintAfter, setHintAfter] = React.useState(true);
  const [message, setMessage] = React.useState<string | null>(null);
  const [error, setError] = React.useState<string | null>(null);
  const [busy, setBusy] = React.useState(false);

  const load = React.useCallback(async () => {
    const data = await request<{ charts?: ApiChart[] }>(
      `/api/admin/courses/${courseId}/charts`,
    );
    setCharts(data?.charts ?? []);
  }, [request, courseId]);

  React.useEffect(() => {
    load().catch((err: unknown) =>
      setError(err instanceof Error ? err.message : "Could not load charts"),
    );
  }, [load]);

  function openChart(chart: ApiChart) {
    setChartId(chart.id);
    setChartKey(chart.key);
    setShape(chart.definition.shape || "custom");
    setDefinition(chart.definition);
    setAnswerKey(chart.answerKey ?? emptyKey());
    setMessage(null);
    setError(null);
  }

  function startNew() {
    setChartId(null);
    setChartKey("");
    setDefinition(null);
    setAnswerKey(emptyKey());
    setVerbs("");
    setPaste("");
    setMessage(null);
    setError(null);
  }

  function onGenerate() {
    try {
      setDefinition(generateChart(shape, verbsFromLines(verbs)));
      setAnswerKey(emptyKey());
      setError(null);
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Could not build the chart",
      );
    }
  }

  function onPaste() {
    try {
      const built = chartFromTable(shape, paste);
      setDefinition(built.definition);
      setAnswerKey(built.answerKey);
      setShape(built.definition.shape);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not read the paste");
    }
  }

  function onCycle(rowID: string, colID: string) {
    if (!definition) return;
    const next = cycleCell(definition, answerKey, rowID, colID);
    setDefinition(next.definition);
    setAnswerKey(next.answerKey);
  }

  function addHint() {
    if (!definition || !hintText.trim()) return;
    const hints = [...(definition.hints ?? [])];
    hints.push({
      id: `h${hints.length + 1}`,
      rows: hintRows
        .split(/[\s,]+/)
        .map((row) => row.trim())
        .filter(Boolean),
      show: hintAfter ? "after_grading" : "always",
      body: {
        type: "doc",
        content: [
          {
            type: "paragraph",
            content: [{ type: "text", text: hintText.trim(), lang: "en" }],
          },
        ],
      },
      link: hintLink.trim()
        ? { chart_key: hintLink.trim(), label: hintLink.trim() }
        : undefined,
    });
    setDefinition({ ...definition, hints });
    setHintText("");
    setHintRows("");
    setHintLink("");
  }

  async function onSave(confirmPointLoss = false) {
    if (!definition || !chartKey.trim()) {
      setError("A chart key is required");
      return;
    }
    setBusy(true);
    setError(null);
    setMessage(null);
    try {
      const path = chartId
        ? `/api/admin/courses/${courseId}/charts/${chartId}`
        : `/api/admin/courses/${courseId}/charts`;
      const saved = await request<ApiChart>(path, {
        method: chartId ? "PUT" : "POST",
        body: JSON.stringify({
          key: chartKey.trim(),
          definition,
          answerKey,
          confirmPointLoss,
        }),
      });
      setChartId(saved.id);
      setMessage("Saved");
      await load();
    } catch (err) {
      // A key change that lowers points students already earned is refused
      // until the teacher confirms it.
      if (
        err instanceof WorksheetRequestError &&
        err.status === 409 &&
        err.error === POINT_LOSS_ERROR &&
        !confirmPointLoss &&
        window.confirm(
          `${pointLossMessage((err.data as PointLoss[]) ?? [])} Save the chart anyway?`,
        )
      ) {
        setBusy(false);
        await onSave(true);
        return;
      }
      setError(err instanceof Error ? err.message : "Could not save");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="grid gap-4 lg:grid-cols-[16rem_1fr]">
      <Card>
        <CardHeader className="flex items-center justify-between gap-2">
          <span className="font-medium">Charts</span>
          <Button
            type="button"
            size="sm"
            variant="secondary"
            onClick={startNew}
          >
            New
          </Button>
        </CardHeader>
        <CardContent className="flex flex-col gap-1">
          {charts.map((chart) => (
            <Button
              key={chart.id}
              type="button"
              variant={chart.id === chartId ? "primary" : "ghost"}
              className="justify-start"
              onClick={() => openChart(chart)}
            >
              {chart.key}
            </Button>
          ))}
        </CardContent>
      </Card>

      <div className="flex flex-col gap-4">
        <Card>
          <CardContent className="flex flex-col gap-3">
            <div>
              <Label htmlFor="chart-key">Chart key</Label>
              <Input
                id="chart-key"
                value={chartKey}
                onChange={(event) => setChartKey(event.target.value)}
              />
            </div>
            <div className="flex flex-wrap gap-2">
              {shapes().map((preset) => (
                <Button
                  key={preset.id}
                  type="button"
                  size="sm"
                  variant={shape === preset.id ? "primary" : "outline"}
                  onClick={() => setShape(preset.id)}
                >
                  {preset.label}
                </Button>
              ))}
              <Button
                type="button"
                size="sm"
                variant={shape === "custom" ? "primary" : "outline"}
                onClick={() => setShape("custom")}
              >
                Custom
              </Button>
            </div>
            <div>
              <Label htmlFor="chart-verbs">Verbs</Label>
              <Textarea
                id="chart-verbs"
                rows={4}
                value={verbs}
                onChange={(event) => setVerbs(event.target.value)}
              />
            </div>
            <div className="flex gap-2">
              <Button type="button" onClick={onGenerate}>
                Generate
              </Button>
            </div>
            <div>
              <Label htmlFor="chart-paste">Paste from Word or Excel</Label>
              <Textarea
                id="chart-paste"
                rows={4}
                value={paste}
                onChange={(event) => setPaste(event.target.value)}
              />
            </div>
            <Button type="button" variant="secondary" onClick={onPaste}>
              Use pasted table
            </Button>
          </CardContent>
        </Card>

        {definition && (
          <Card>
            <CardContent className="overflow-x-auto">
              <table className="w-full border-collapse text-sm">
                <thead>
                  <tr>
                    <th className="border border-slate-200 p-2 text-left" />
                    {definition.columns.map((col) => (
                      <th
                        key={col.id}
                        className="border border-slate-200 p-2 text-center"
                        lang="he"
                        dir="rtl"
                      >
                        {col.label.content[0]?.content
                          .map((run) => run.text)
                          .join("")}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {definition.rows.map((row) => (
                    <tr key={row.id}>
                      <th
                        className="border border-slate-200 p-2 text-right font-medium"
                        lang="he"
                        dir="rtl"
                      >
                        {row.asterisk ? "* " : ""}
                        {row.lexeme || row.id}
                      </th>
                      {definition.columns.map((col) => {
                        const state = cellState(definition, row, col.id);
                        const id = cellID(row.id, col.id);
                        const text =
                          definition.cells?.[id]?.text ||
                          answerKey.cells[id]?.accepted[0] ||
                          "";
                        return (
                          <td
                            key={col.id}
                            className="border border-slate-200 p-0"
                          >
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              className={cn(
                                "h-10 w-full rounded-none",
                                state === "given" && "bg-slate-100",
                                state === "disabled" &&
                                  "bg-slate-50 text-slate-400 line-through",
                              )}
                              lang="he"
                              dir="rtl"
                              onClick={() => onCycle(row.id, col.id)}
                            >
                              {text || state}
                            </Button>
                          </td>
                        );
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        )}

        {definition && (
          <Card>
            <CardHeader className="font-medium">Reference and hints</CardHeader>
            <CardContent className="flex flex-col gap-3">
              {panels.map((panel) => (
                <div key={panel.kind}>
                  <Label htmlFor={`panel-${panel.kind}`}>{panel.label}</Label>
                  <Textarea
                    id={`panel-${panel.kind}`}
                    rows={2}
                    value={panelText(definition, panel.kind)}
                    onChange={(event) =>
                      setDefinition(
                        upsertPanel(definition, panel.kind, event.target.value),
                      )
                    }
                  />
                </div>
              ))}
              <div className="grid gap-2 sm:grid-cols-2">
                <div>
                  <Label htmlFor="hint-rows">Hint rows</Label>
                  <Input
                    id="hint-rows"
                    value={hintRows}
                    onChange={(event) => setHintRows(event.target.value)}
                  />
                </div>
                <div>
                  <Label htmlFor="hint-link">Chart link</Label>
                  <Input
                    id="hint-link"
                    value={hintLink}
                    onChange={(event) => setHintLink(event.target.value)}
                  />
                </div>
              </div>
              <div>
                <Label htmlFor="hint-text">Hint</Label>
                <Textarea
                  id="hint-text"
                  rows={2}
                  value={hintText}
                  onChange={(event) => setHintText(event.target.value)}
                />
              </div>
              <div className="flex flex-wrap gap-2">
                <Button
                  type="button"
                  size="sm"
                  variant={hintAfter ? "primary" : "outline"}
                  onClick={() => setHintAfter((value) => !value)}
                >
                  After grading
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="secondary"
                  onClick={addHint}
                >
                  Add hint
                </Button>
              </div>
              <ul className="text-sm text-slate-700">
                {(definition.hints ?? []).map((hint) => (
                  <li key={hint.id}>
                    {hint.id}
                    {hint.rows?.length ? ` (${hint.rows.join(", ")})` : ""}
                    {hint.show === "after_grading" ? " after grading" : ""}
                    {hint.link ? ` → ${hint.link.chart_key}` : ""}
                  </li>
                ))}
              </ul>
            </CardContent>
          </Card>
        )}

        {error && <p className="text-sm text-rose-700">{error}</p>}
        {message && <p className="text-sm text-slate-700">{message}</p>}
        <div>
          <Button
            type="button"
            onClick={() => void onSave()}
            disabled={busy || !definition}
          >
            Save chart
          </Button>
        </div>
      </div>
    </div>
  );
}

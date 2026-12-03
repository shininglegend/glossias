import { useState } from "react";
import { RichText } from "~/components/worksheets/RichText";
import { RichTextEditor } from "~/components/worksheets/editor";
import { pageMeta } from "~/lib/pageTitle";
import type { RichDoc } from "~/lib/worksheets/student/richText";
import { emptyDoc } from "~/lib/worksheets/richtext/convert";

export function meta() {
  return pageMeta("Rich text");
}

export default function RichTextEditorPage() {
  const [languageCode, setLanguageCode] = useState("he");
  const [doc, setDoc] = useState<RichDoc>(emptyDoc());
  const [answer, setAnswer] = useState("");

  return (
    <main className="mx-auto max-w-3xl space-y-4 px-4 py-6">
      <div className="flex items-center gap-3">
        <h1 className="text-2xl font-semibold text-slate-900">Rich text</h1>
        <select
          className="h-9 rounded-md border border-slate-300 bg-white px-2 text-sm"
          value={languageCode}
          onChange={(event) => setLanguageCode(event.target.value)}
          aria-label="Language"
        >
          <option value="he">Hebrew</option>
          <option value="grc">Greek</option>
        </select>
      </div>
      <RichTextEditor
        value={doc}
        onChange={setDoc}
        languageCode={languageCode}
        onAnswerText={setAnswer}
      />
      <RichText value={doc} languageCode={languageCode} />
      {answer && <p className="text-sm text-slate-600">{answer}</p>}
    </main>
  );
}

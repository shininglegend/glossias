package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"strconv"
	"strings"
	"testing"

	"glossias/src/pkg/worksheets"
)

func TestHebrewFixture(t *testing.T) {
	png4 := solidPNG(t, 4, 4)
	body := "" +
		para(runText("Worksheet 7.1 (Story 01a)")) +
		para(runText(`Watch "Puppet Story 01a" [] (3 pts)`)) +
		para(runText("Speed-read Story 01a out loud: __ min __ sec (1 pt)")) +
		para(runText("= Answer each question with a full sentence.")) +
		para(runText("מִי שָׁמַע (1 pt)"), runRed("שָׁמַע")) +
		para(runText("(אֵלִיָּה) אֶת־מִי | (מֹשֶׁה) [[הִפְקַדְתִּי]] (1 pt)")) +
		para(runText("{אֱמֶת / *שֶׁקֶר} הָאִשָּׁה (1 pt)")) +
		para(runText("Who fled? * מֹשֶׁה / אַהֲרֹן (1 pt)")) +
		para(runText("Learn flashcards 126–120 (1 pt)")) +
		para(runText("Passage:")) +
		para(runText("יוֹשְׁבֶיהָ בָּאָרֶץ")) +
		para(runText("Find the form in the passage. (1 pt)"), runRed("יוֹשְׁבֶיהָ")) +
		para(runText(`Fill in the qatal verb chart and listen to "07a Verb Answers": מָצָא (2 pts)`)) +
		para(runText(""), drawing("People behind a table", "rId1", 0, 0, 50000, 50000)) +
		para(runText("מִי זֶה (1 pt)"), runRed("זֶה")) +
		para(runText("1.1")) +
		para(runText("Draw a line from the letter to its name.")) +
		para(runText("ג - gimel")) +
		para(runText("ד - dalet")) +
		para(runText("Write the English sound of בָּ (1 pt)"), runRed("bah")) +
		para(runText("Trace the alef-bet.")) +
		para(runText("07 Verb Answers")) +
		para(runText("Qatal")) +
		tableXML()
	raw := zipDocx(t, body, map[string][]byte{"word/media/image1.png": png4})
	out, err := ReadWorkbook(raw, ReadOptions{Name: "hebrew-fixture.docx"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Drafts) != 3 {
		t.Fatalf("drafts = %d, want worksheet 7.1, worksheet 1.1, and charts", len(out.Drafts))
	}
	main := sheetByCode(t, out.Drafts, "7.1")
	if main.Worksheet.LanguageCode != "he" || main.Worksheet.ExpectedPoints == nil || *main.Worksheet.ExpectedPoints != 20 {
		t.Fatalf("worksheet header %+v", main.Worksheet)
	}
	assertTypes(t, main, "task", "duration", "instruction", "response", "cloze", "choice", "choice", "task", "select", "grid", "group", "response")
	heard := itemOfType(t, main, "response")
	if keyText(heard) == "" || !strings.Contains(keyText(heard), "שָׁמַע") {
		t.Fatalf("week 7 response key = %s", keyText(heard))
	}
	if hasFlag(heard, "needs_key") {
		t.Fatal("week 7 typed key flagged needs_key")
	}
	cloze := itemByTypeNth(main, "cloze", 0)
	if !strings.Contains(keyText(cloze), "הִפְקַדְתִּי") {
		t.Fatalf("cloze key = %s", keyText(cloze))
	}
	choice := itemByTypeNth(main, "choice", 0)
	if !strings.Contains(keyText(choice), "sheker") {
		t.Fatalf("true/false key = %s", keyText(choice))
	}
	cards := itemByTypeNth(main, "task", 1)
	if !hasFlag(cards, "source_typo") || !strings.Contains(string(cards.Config), "126–130") {
		t.Fatalf("typo task = %s flags %v", cards.Config, cards.ReviewFlags)
	}
	sel := itemByTypeNth(main, "select", 0)
	if sel.PassageName == "" || !strings.Contains(keyText(sel), "יוֹשְׁבֶיהָ") {
		t.Fatalf("select = %+v", sel)
	}
	group := itemByTypeNth(main, "group", 0)
	if !hasFlag(group, "crop_check") || !strings.Contains(string(group.Config), "People behind a table") || !strings.Contains(string(group.Config), "2×2") {
		t.Fatalf("group = %s", group.Config)
	}
	var cropped []byte
	for path, raw := range out.Files {
		if strings.Contains(path, "picture") {
			cropped = raw
		}
	}
	if cropped == nil {
		t.Fatal("no cropped picture")
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(cropped))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 2 || cfg.Height != 2 {
		t.Fatalf("crop = %dx%d, want 2x2", cfg.Width, cfg.Height)
	}
	early := sheetByCode(t, out.Drafts, "1.1")
	if early.Worksheet.ExpectedPoints != nil {
		t.Fatal("picture workbook should not invent expected points")
	}
	sound := itemByTypeNth(early, "response", 0)
	if keyText(sound) != "" || !hasFlag(sound, "needs_key") {
		t.Fatalf("week 1 key = %q flags %v", keyText(sound), sound.ReviewFlags)
	}
	match := itemByTypeNth(early, "match", 0)
	if !hasFlag(match, "needs_key") || keyText(match) != "" || !strings.Contains(string(match.Config), "gimel") {
		t.Fatalf("match = %s %s", match.Config, keyText(match))
	}
	for _, draft := range out.Drafts {
		for _, it := range draft.Items {
			if err := worksheets.ValidateItem(worksheets.Item{
				Type: it.Type, Config: it.Config, AnswerKey: it.AnswerKey,
				Points: it.Points, Grading: it.Grading, ReviewFlags: it.ReviewFlags,
			}); err != nil {
				t.Errorf("%s %s: %v", draft.Worksheet.Code, it.Type, err)
			}
		}
	}
	charts := out.Drafts[2]
	if len(charts.Charts) != 1 || charts.Charts[0].Key != "07-paal-qatal" {
		t.Fatalf("charts = %+v", charts.Charts)
	}
	if !strings.Contains(string(charts.Charts[0].AnswerKey), "מָצָאתָ") {
		t.Fatalf("chart key = %s", charts.Charts[0].AnswerKey)
	}
	// Regression: charts were written with string columns, Hebrew ids, and
	// extra properties, and the server stored them anyway.
	if err := worksheets.ValidateChart(charts.Charts[0].Definition, charts.Charts[0].AnswerKey); err != nil {
		t.Fatalf("chart does not match the chart schemas: %v\n%s\n%s", err, charts.Charts[0].Definition, charts.Charts[0].AnswerKey)
	}
}

func TestGreekRejected(t *testing.T) {
	raw := zipDocx(t, para(runText("λόγος")), nil)
	_, err := ReadWorkbook(raw, ReadOptions{Name: "greek.docx"})
	if err == nil || !strings.Contains(err.Error(), "Hebrew only") {
		t.Fatalf("err = %v", err)
	}
}

func TestSealRetriesThenInstruction(t *testing.T) {
	bad := worksheets.ImportItem{Type: "choice", Grading: "auto", Points: 1, Config: json.RawMessage(`{}`)}
	retried := finish(7, bad, "Who fled?")
	if retried.Type != worksheets.TypeResponse {
		t.Fatalf("retry type = %s", retried.Type)
	}
	fallen := finish(7, bad, "   ")
	if fallen.Type != worksheets.TypeInstruction || !hasFlag(fallen, "low_confidence") || fallen.Points != 0 {
		t.Fatalf("fallback = %+v", fallen)
	}
}

func sheetByCode(t *testing.T, drafts []worksheets.ImportRequest, code string) worksheets.ImportRequest {
	t.Helper()
	for _, d := range drafts {
		if d.Worksheet != nil && d.Worksheet.Code == code {
			return d
		}
	}
	t.Fatalf("no worksheet %s", code)
	return worksheets.ImportRequest{}
}

func assertTypes(t *testing.T, draft worksheets.ImportRequest, want ...string) {
	t.Helper()
	var got []string
	for _, it := range draft.Items {
		got = append(got, it.Type)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("types = %s\nwant %s", strings.Join(got, ","), strings.Join(want, ","))
	}
}

func itemOfType(t *testing.T, draft worksheets.ImportRequest, typ string) worksheets.ImportItem {
	t.Helper()
	return itemByTypeNth(draft, typ, 0)
}

func itemByTypeNth(draft worksheets.ImportRequest, typ string, n int) worksheets.ImportItem {
	seen := 0
	for _, it := range draft.Items {
		if it.Type == typ {
			if seen == n {
				return it
			}
			seen++
		}
	}
	return worksheets.ImportItem{}
}

func keyText(it worksheets.ImportItem) string {
	if len(it.AnswerKey) == 0 || string(it.AnswerKey) == "null" {
		return ""
	}
	return string(it.AnswerKey)
}

func hasFlag(it worksheets.ImportItem, flag string) bool {
	for _, f := range it.ReviewFlags {
		if f == flag {
			return true
		}
	}
	return false
}

func runText(s string) string {
	return `<w:r><w:t xml:space="preserve">` + xmlEscape(s) + `</w:t></w:r>`
}

func runRed(s string) string {
	return `<w:r><w:rPr><w:color w:val="FF0000"/></w:rPr><w:t xml:space="preserve">` + xmlEscape(s) + `</w:t></w:r>`
}

func para(inner ...string) string {
	return `<w:p>` + strings.Join(inner, "") + `</w:p>`
}

func drawing(descr, embed string, l, t, r, b int) string {
	return `<w:r><w:drawing><wp:docPr id="1" name="Picture" descr="` + xmlEscape(descr) + `"/>` +
		`<a:srcRect l="` + itoa(l) + `" t="` + itoa(t) + `" r="` + itoa(r) + `" b="` + itoa(b) + `"/>` +
		`<a:blip r:embed="` + embed + `"/></w:drawing></w:r>`
}

func tableXML() string {
	cell := func(text, color string) string {
		rpr := ""
		if color != "" {
			rpr = `<w:rPr><w:color w:val="` + color + `"/></w:rPr>`
		}
		return `<w:tc><w:p><w:r>` + rpr + `<w:t>` + xmlEscape(text) + `</w:t></w:r></w:p></w:tc>`
	}
	return `<w:tbl><w:tr>` + cell("", "") + cell("אתה", "") + `</w:tr><w:tr>` +
		cell("מָצָא", "") + cell("מָצָאתָ", "FF0000") + `</w:tr></w:tbl>`
}

func zipDocx(t *testing.T, body string, media map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	write("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="xml" ContentType="application/xml"/>
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="png" ContentType="image/png"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`)
	write("word/document.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><w:body>`+body+`</w:body></w:document>`)
	write("word/_rels/document.xml.rels", `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image1.png"/>
</Relationships>`)
	for name, raw := range media {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(raw); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func solidPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, `&`, "&amp;")
	s = strings.ReplaceAll(s, `<`, "&lt;")
	s = strings.ReplaceAll(s, `>`, "&gt;")
	return s
}

func itoa(n int) string { return strconv.Itoa(n) }

// Regression: a red answer followed by punctuation keyed the select item to
// word 0, and a miss did too.
func TestTokenIndexIgnoresPunctuation(t *testing.T) {
	lines := []string{"וַיֵּשְׁבוּ בָּאָרֶץ יוֹשְׁבֶיהָ."}
	if got := tokenIndex(lines, "יוֹשְׁבֶיהָ"); got != 2 {
		t.Fatalf("token after period = %d, want 2", got)
	}
	if got := tokenIndex([]string{"אֶת־הָאָרֶץ טוֹבָה"}, "הָאָרֶץ"); got != 0 {
		t.Fatalf("maqaf part = %d, want 0", got)
	}
	if got := tokenIndex(lines, "מֶלֶךְ"); got != -1 {
		t.Fatalf("miss = %d, want -1", got)
	}
}

// Regression: two passage blocks in one worksheet shared one name, and the
// server's upsert failed with a 500.
func TestSecondPassageGetsItsOwnName(t *testing.T) {
	b := &sheetBuilder{code: "19.1", week: 19, part: 1, files: map[string][]byte{}}
	b.consume([]line{
		{runs: []run{{text: "Passage:"}}},
		{runs: []run{{text: "וַיֵּשְׁבוּ בָּאָרֶץ"}}},
		{},
		{runs: []run{{text: "Passage:"}}},
		{runs: []run{{text: "יוֹשְׁבֶיהָ בָּאָרֶץ"}}},
		{},
	})
	b.flushPassage()
	if len(b.passages) != 2 || b.passages[0].Name == b.passages[1].Name {
		t.Fatalf("passages = %+v", b.passages)
	}
}

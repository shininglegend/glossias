package main

import (
	"encoding/json"
	"strings"
	"testing"

	"glossias/src/pkg/worksheets"
)

func runTab() string { return `<w:r><w:tab/></w:r>` }

// TestDialogueLine imports the workbook's two-column dialogue line the way
// Word stores it: speakers, parentheses and points split across runs, a tab
// gap between question and answer, and the key from a different year whose
// lines do not sit at the same positions.
func TestDialogueLine(t *testing.T) {
	gray := func(s string) string {
		return `<w:r><w:rPr><w:color w:val="7F7F7F"/></w:rPr><w:t xml:space="preserve">` + xmlEscape(s) + `</w:t></w:r>`
	}
	question := func(answerRuns ...string) string {
		runs := []string{
			gray("("), gray("אֵלִיָּה"), gray(")"), runText(" "), runText("מַה־לֹּא מְצָאתֶם"),
			runTab(), runTab(), runTab(),
			gray("("), gray("הָאִישׁ "), gray("וְהָ"), gray("אִשָּׁה"), gray(")"), runText(" "), runText("כֶּבֶשׂ לֹא"),
		}
		runs = append(runs, answerRuns...)
		return para(runs...)
	}
	blank := zipDocx(t, ""+
		para(runText("Worksheet 7.1 (Story 01a)"))+
		para(runText("מִי שָׁמַע ___________ (1 pt)"))+
		question(runText(" ________"), runText("__ "), runText("("), runText(".5"), runText(" pt)")),
		nil)
	key := zipDocx(t, ""+
		para(runText("Worksheet 7.1 (Story 01a)"))+
		para(runText("A line only the key has (1 pt)"), runRed("wrong"))+
		para(runText("מִי שָׁמַע __"), runRed("הָאִישׁ"), runText(" "), runRed("שָׁמַע"), runText("__ (1 pt)"))+
		question(runText(" _"), runRed("מָצָאנוּ"), runText("_ (1 pt)")),
		nil)

	out, err := ReadWorkbook(blank, ReadOptions{Name: "7.1.docx", Keys: [][]byte{key}})
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByCode(t, out.Drafts, "7.1")
	assertTypes(t, sheet, "cloze", "cloze")

	heard := sheet.Items[0]
	if got := blankAnswers(t, heard); strings.Join(got, "|") != "הָאִישׁ שָׁמַע" {
		t.Fatalf("first cloze answers = %q: the key was not paired by text", got)
	}

	dialogue := sheet.Items[1]
	if dialogue.Points != 0.5 {
		t.Fatalf("points = %v, want the blank workbook's .5", dialogue.Points)
	}
	if got := blankAnswers(t, dialogue); len(got) != 1 || got[0] != "מָצָאנוּ" {
		t.Fatalf("answers = %q, want one blank keyed מָצָאנוּ", got)
	}
	var cfg struct {
		Prompt struct {
			Content []struct {
				Content []map[string]any `json:"content"`
			} `json:"content"`
		} `json:"prompt"`
	}
	if err := json.Unmarshal(dialogue.Config, &cfg); err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, p := range cfg.Prompt.Content {
		var b strings.Builder
		for _, node := range p.Content {
			switch node["type"] {
			case "speaker":
				b.WriteString("[" + node["name"].(string) + "]")
			case "blank":
				b.WriteString("{" + node["id"].(string) + "}")
			case "text":
				b.WriteString(node["text"].(string))
			}
		}
		lines = append(lines, b.String())
	}
	want := []string{"[אֵלִיָּה]מַה־לֹּא מְצָאתֶם", "[הָאִישׁ וְהָאִשָּׁה]כֶּבֶשׂ לֹא {b1}"}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("prompt lines:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

func TestInsertRedsJoinsSplitUnderscores(t *testing.T) {
	runs := insertReds([]run{
		{text: "Find 2: ______"}, {text: "__, ____"}, {text: "__ "},
	}, []string{"א", "ב"})
	var b strings.Builder
	for _, r := range runs {
		if r.red {
			b.WriteString("[" + r.text + "]")
		} else {
			b.WriteString(r.text)
		}
	}
	if got := b.String(); got != "Find 2: ________[א], ______[ב] " {
		t.Fatalf("got %q", got)
	}
}

func blankAnswers(t *testing.T, it worksheets.ImportItem) []string {
	t.Helper()
	var key struct {
		Blanks map[string]struct {
			Accepted []string `json:"accepted"`
		} `json:"blanks"`
	}
	if err := json.Unmarshal(it.AnswerKey, &key); err != nil {
		t.Fatalf("key %s: %v", it.AnswerKey, err)
	}
	var out []string
	for i := 1; i <= len(key.Blanks); i++ {
		out = append(out, strings.Join(key.Blanks["b"+itoa(i)].Accepted, "/"))
	}
	return out
}

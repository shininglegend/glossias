package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"glossias/src/pkg/worksheets"
)

// TestWorkbookLayouts covers the 2025 workbook's other line shapes: a
// right-to-left true/false brace keyed by a red option, the story-retelling
// word checkboxes, an open question whose points sit on its last writing
// line, sentence-writing lines, notes worth nothing, a checkbox line and a
// binyan spelled with an apostrophe.
func TestWorkbookLayouts(t *testing.T) {
	blank := zipDocx(t, ""+
		para(runText("Worksheet 17.1 (Story 11a)"))+
		para(runText("}"), runText("אֱמֶת"), runText(`\`), runText("שֶׁקֶר"), runText("{ הָאִשָּׁה שָׁלְחָה (1 pt)"))+
		para(runText("Use “11a Pictures” PDF to write Story 11a from memory, using all five Hebrew words below:"))+
		para(runText("בִּקֵּשׁ: □ (.5 pt)"))+
		para(runText("מָצָא: □    ______ (.5 pt)"))+
		para(runText("______________"))+
		para(runText("In what other contexts are they paired?"))+
		para(runText("______________"))+
		para(runText("______________ (3 pts)"))+
		para(runText("(Hebrew)_____________"))+
		para(runText("Remember: these verbs were originally 3rd י verbs."))+
		para(runText("Complete steps for “Story 11a supplement” □ (4 pts)"))+
		para(runText("Fill in the Pi’el verb charts & listen to “17a Verb Answers”:שִׁלַּח הִלֵּל □ (2 pts)")),
		nil)
	key := zipDocx(t, ""+
		para(runText("Worksheet 17.1 (Story 11a)"))+
		para(runText("}"), runText("אֱמֶת"), runText(`\`), runRed("שֶׁקֶר"), runText("{ הָאִשָּׁה שָׁלְחָה (1 pt)")),
		nil)
	out, err := ReadWorkbook(blank, ReadOptions{Name: "17.1.docx", Keys: [][]byte{key}})
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheetByCode(t, out.Drafts, "17.1")
	assertTypes(t, sheet, "choice", "response", "task", "response", "response", "instruction", "task", "grid")

	if got := keyText(sheet.Items[0]); got != `{"correct":["sheker"]}` {
		t.Fatalf("true/false key = %s", got)
	}
	retell := sheet.Items[1]
	if retell.Grading != worksheets.GradingTeacher || retell.Points != 0 {
		t.Fatalf("retelling = %s %v, want teacher-read and worth 0", retell.Grading, retell.Points)
	}
	words := sheet.Items[2]
	if words.Points != 1 || !strings.Contains(string(words.Config), "בִּקֵּשׁ") || !strings.Contains(string(words.Config), `"boxes":2`) {
		t.Fatalf("word boxes = %v %s", words.Points, words.Config)
	}
	open := sheet.Items[3]
	if open.Points != 3 || open.Grading != worksheets.GradingAI || configField(t, open, "language") != "en" || configField(t, open, "size") != "paragraph" {
		t.Fatalf("open question = %v %s %s", open.Points, open.Grading, open.Config)
	}
	sentence := sheet.Items[4]
	if sentence.Grading != worksheets.GradingTeacher || configField(t, sentence, "language") != "target" {
		t.Fatalf("(Hebrew) line = %s %s", sentence.Grading, sentence.Config)
	}
	for _, it := range sheet.Items {
		if strings.Contains(string(it.Config), "□") {
			t.Fatalf("checkbox glyph left in %s", it.Config)
		}
	}
	grid := sheet.Items[7]
	var cfg struct {
		ChartRef struct {
			ChartKey string   `json:"chart_key"`
			Rows     []string `json:"rows"`
		} `json:"chart_ref"`
	}
	if err := json.Unmarshal(grid.Config, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.ChartRef.ChartKey != "17-piel-qatal" || !slices.Equal(cfg.ChartRef.Rows, []string{"שִׁלַּח", "הִלֵּל"}) {
		t.Fatalf("chart ref = %+v", cfg.ChartRef)
	}
}

func configField(t *testing.T, it worksheets.ImportItem, name string) string {
	t.Helper()
	var cfg map[string]any
	if err := json.Unmarshal(it.Config, &cfg); err != nil {
		t.Fatal(err)
	}
	s, _ := cfg[name].(string)
	return s
}

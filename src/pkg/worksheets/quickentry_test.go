package worksheets

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseQuickEntrySyntax(t *testing.T) {
	text := strings.Join([]string{
		"מִי שָׁמַע קוֹל נָחָשׁ (1 pt)",
		"(אֵלִיָּה) אֶת־מִי הִפְקַדְתָּ | (מֹשֶׁה) אֶת־נְשִׂיאֵי הַמַּטֹּת [[הִפְקַדְתִּי]] (1 pt)",
		"{אֱמֶת / *שֶׁקֶר} הָאִשָּׁה שָׁלְחָה יַד־הָאִישׁ",
		"Who fled? * מֹשֶׁה / אַהֲרֹן / פַּרְעֹה",
		`Watch "Puppet Story 01a" [] (3 pts)`,
		"Speed-read Story 01a: __ min __ sec (1 pt)",
		"= Answer each question with a full sentence.",
		"",
		"נָחָשׁ",
	}, "\n")
	drafts, err := ParseQuickEntry(text)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{TypeResponse, TypeCloze, TypeChoice, TypeChoice, TypeTask, TypeDuration, TypeInstruction}
	if len(drafts) != len(want) {
		t.Fatalf("len = %d", len(drafts))
	}
	for i, typ := range want {
		if drafts[i].Type != typ {
			t.Fatalf("item %d type = %s, want %s", i, drafts[i].Type, typ)
		}
	}
	if drafts[0].Points != 1 || !strings.Contains(string(drafts[0].AnswerKey), "נָחָשׁ") {
		t.Fatalf("response = %+v", drafts[0])
	}
	if !strings.Contains(string(drafts[1].AnswerKey), "הִפְקַדְתִּי") {
		t.Fatalf("cloze key = %s", drafts[1].AnswerKey)
	}
	if !strings.Contains(string(drafts[2].AnswerKey), "sheker") {
		t.Fatalf("true/false key = %s", drafts[2].AnswerKey)
	}
	if drafts[2].Points != 1 {
		t.Fatalf("choice without a point mark scored %v", drafts[2].Points)
	}
	if drafts[4].Points != 3 || drafts[4].MediaName != "Puppet Story 01a" {
		t.Fatalf("task = %+v", drafts[4])
	}
	if !strings.Contains(string(drafts[5].Config), `"pair_key":"01a"`) {
		t.Fatalf("duration = %s", drafts[5].Config)
	}
	if drafts[6].Points != 0 || drafts[6].Grading != GradingNone {
		t.Fatalf("instruction = %+v", drafts[6])
	}
}

func TestParseQuickEntryFoldsPaste(t *testing.T) {
	drafts, err := ParseQuickEntry("= Hello\u200e world.")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(drafts[0].Config), "\u200e") {
		t.Fatalf("direction mark kept: %s", drafts[0].Config)
	}
}

func TestWeeklyTemplateSubstitutes(t *testing.T) {
	var body string
	for _, tpl := range BuiltinTemplates() {
		if tpl.Name == "weekly-a" {
			body = tpl.Body
		}
	}
	text := Substitute(body, map[string]string{
		"story": "02a", "chapter": "08.1", "cards": "91–95", "lecture": "8.1",
	})
	if strings.Contains(text, "{story}") || !strings.Contains(text, "Puppet Story 02a") {
		t.Fatalf("template = %s", text)
	}
	drafts, err := ParseQuickEntry(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) < 4 {
		t.Fatalf("weekly-a produced %d items", len(drafts))
	}
	raw, _ := json.Marshal(drafts[0])
	if !strings.Contains(string(raw), "02a") {
		t.Fatalf("first item = %s", raw)
	}
}

package worksheets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestParseCode(t *testing.T) {
	week, part, err := ParseCode("7.1")
	if err != nil || week != 7 || part != 1 {
		t.Fatalf("7.1 = %d.%d %v", week, part, err)
	}
	if _, _, err := ParseCode("07.2"); err == nil {
		t.Fatal("padded code 07.2 was accepted")
	}
	for _, code := range []string{"+7.1", "7.01", " 7.1 ", "7.+1"} {
		if _, _, err := ParseCode(code); err == nil {
			t.Fatalf("code %q was accepted", code)
		}
	}
	if _, _, err := ParseCode("7"); err == nil {
		t.Fatal("code without a part was accepted")
	}
	if _, _, err := ParseCode("0.1"); err == nil {
		t.Fatal("week 0 was accepted")
	}
}

func TestValidateWorksheetMatchesCode(t *testing.T) {
	err := ValidateWorksheet(Worksheet{
		CourseID: 1, Code: "7.1", Week: 8, Part: 1,
		LanguageCode: LangHebrew, Status: StatusDraft, Settings: []byte(`{}`),
	})
	if err == nil {
		t.Fatal("week that disagrees with the code was accepted")
	}
	err = ValidateWorksheet(Worksheet{
		CourseID: 1, Code: "7.1", Week: 7, Part: 1,
		LanguageCode: LangHebrew, Status: StatusPublished,
		Settings: []byte(`{"feedback":"per_item","graded_marks":[],"checks_per_item":1}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = ValidateWorksheet(Worksheet{
		CourseID: 1, Code: "7.1", Week: 7, Part: 1,
		LanguageCode: LangHebrew, Status: StatusDraft,
		Settings: []byte(`{"graded_marks":["cantillation"]}`),
	})
	if err == nil {
		t.Fatal("unknown graded mark was accepted")
	}
	err = ValidateWorksheet(Worksheet{
		CourseID: 1, Code: "7.1", Week: 7, Part: 1,
		LanguageCode: LangHebrew, Status: StatusDraft,
		Settings: []byte(`{"graded_marks":["shin_sin"]}`),
	})
	if err == nil {
		t.Fatal("shin_sin was accepted")
	}
	err = ValidateWorksheet(Worksheet{
		CourseID: 1, Code: "7.1", Week: 7, Part: 1,
		LanguageCode: LangHebrew, Status: StatusDraft,
		Settings: []byte(`{"graded_marks":["shin_sin_dots"]}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = ValidateWorksheet(Worksheet{
		CourseID: 1, Code: "7.1", Week: 7, Part: 1,
		LanguageCode: LangHebrew, Status: StatusDraft,
		Settings: []byte(`{"graded_marks":["accents"]}`),
	})
	if err == nil {
		t.Fatal("Greek mark on a Hebrew sheet was accepted")
	}
	err = ValidateWorksheet(Worksheet{
		CourseID: 1, Code: "7.1", Week: 7, Part: 1,
		LanguageCode: LangHebrew, Status: StatusDraft,
		Settings: []byte(`{"nope":true}`),
	})
	if err == nil {
		t.Fatal("unknown settings key was accepted")
	}
}

func TestValidateItemUsesRegistry(t *testing.T) {
	config := []byte(`{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Note.","lang":"en"}]}]}}`)
	err := ValidateItem(Item{Type: TypeInstruction, Grading: GradingNone, Config: config, Points: 1})
	if err == nil {
		t.Fatal("instruction with points was accepted")
	}
	err = ValidateItem(Item{Type: TypeInstruction, Grading: GradingAuto, Config: config})
	if err == nil {
		t.Fatal("instruction graded auto was accepted")
	}
	if err := ValidateItem(Item{Type: TypeInstruction, Grading: GradingNone, Config: config}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateItem(Item{Type: "essay", Grading: GradingAI, Config: config}); err == nil {
		t.Fatal("unknown type was accepted")
	}
}

func TestValidateSection(t *testing.T) {
	section := []byte(`{"title":"Practice","kind":"practice"}`)
	if err := ValidateItem(Item{Type: TypeSection, Grading: GradingNone, Config: section}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateItem(Item{Type: TypeSection, Grading: GradingNone, Config: section, Points: 1}); err == nil {
		t.Fatal("section with points was accepted")
	}
	parent := 1
	if err := ValidateItem(Item{Type: TypeSection, Grading: GradingNone, Config: section, ParentID: &parent}); err == nil {
		t.Fatal("nested section was accepted")
	}
	for _, config := range []string{`{}`, `{"title":""}`, `{"title":"X","kind":"lecture"}`} {
		if err := ValidateItem(Item{Type: TypeSection, Grading: GradingNone, Config: []byte(config)}); err == nil {
			t.Fatalf("section config %s was accepted", config)
		}
	}
}

func TestCrossChecks(t *testing.T) {
	parent := 1
	group := []byte(`{"scoring":"sum"}`)
	if err := ValidateItem(Item{Type: TypeGroup, Grading: GradingNone, Config: group, ParentID: &parent}); err == nil {
		t.Fatal("nested group was accepted")
	}
	best := []byte(`{"scoring":"best_k","best_k":2}`)
	if err := ValidateItem(Item{Type: TypeGroup, Grading: GradingNone, Config: best}); err == nil {
		t.Fatal("best_k with no points was accepted")
	}
	if err := ValidateItem(Item{Type: TypeGroup, Grading: GradingNone, Config: best, Points: 1}); err != nil {
		t.Fatal(err)
	}
	label := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Watch","lang":"en"}]}]}`
	task := []byte(`{"boxes":1,"checks":[{"id":"a","label":` + label + `},{"id":"b","label":` + label + `}]}`)
	if err := ValidateItem(Item{Type: TypeTask, Grading: GradingCompletion, Config: task, Points: 1}); err == nil {
		t.Fatal("boxes that disagree with checks were accepted")
	}
	prompt := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Write it.","lang":"en"}]}]}`
	setCfg := []byte(`{"prompt":` + prompt + `,"language":"en","size":"word","answer_shape":"set","slots":2}`)
	if err := ValidateItem(Item{Type: TypeResponse, Grading: GradingAuto, Config: setCfg, Points: 1, AnswerKey: []byte(`{"accepted":["a"]}`)}); err == nil {
		t.Fatal("set answer keyed with accepted was accepted")
	}
	oneCfg := []byte(`{"prompt":` + prompt + `,"language":"en","size":"word"}`)
	if err := ValidateItem(Item{Type: TypeResponse, Grading: GradingAuto, Config: oneCfg, Points: 1, AnswerKey: []byte(`{"targets":[["a"]]}`)}); err == nil {
		t.Fatal("single answer keyed with targets was accepted")
	}
	numCfg := []byte(`{"prompt":` + prompt + `,"language":"en","size":"word"}`)
	if err := ValidateItem(Item{Type: TypeResponse, Grading: GradingAuto, Config: numCfg, Points: 1, AnswerKey: []byte(`{"range":{"min":5,"max":3}}`)}); err == nil {
		t.Fatal("range with min above max was accepted")
	}
}

func TestFixturesCrossCheck(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "schemas", "worksheets", "fixtures")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() == "richtext.json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var fx struct {
			Type      string          `json:"type"`
			Grading   string          `json:"grading"`
			Points    float64         `json:"points"`
			Config    json.RawMessage `json:"config"`
			AnswerKey json.RawMessage `json:"answer_key"`
		}
		if err := json.Unmarshal(raw, &fx); err != nil {
			t.Fatal(err)
		}
		if err := ValidateItem(Item{
			Type: fx.Type, Grading: fx.Grading, Points: fx.Points,
			Config: fx.Config, AnswerKey: fx.AnswerKey,
		}); err != nil {
			t.Errorf("%s: %v", entry.Name(), err)
		}
	}
}

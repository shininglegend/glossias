package worksheets

import "testing"

func TestParseCode(t *testing.T) {
	week, part, err := ParseCode("7.1")
	if err != nil || week != 7 || part != 1 {
		t.Fatalf("7.1 = %d.%d %v", week, part, err)
	}
	week, part, err = ParseCode("07.2")
	if err != nil || week != 7 || part != 2 {
		t.Fatalf("07.2 = %d.%d %v", week, part, err)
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

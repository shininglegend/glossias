package worksheets

import (
	"encoding/json"
	"testing"
	"time"
)

func TestChecklistBlocksMissingKeyAndEmptyGroup(t *testing.T) {
	expected := 9.0
	sheet := Worksheet{ExpectedPoints: &expected}
	items := []Item{
		{ID: 1, Type: TypeResponse, Grading: GradingAuto, Points: 1, Config: json.RawMessage(`{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Q","lang":"en"}]}]},"language":"en","size":"word"}`)},
		{ID: 2, Type: TypeGroup, Grading: GradingNone, Config: json.RawMessage(`{"scoring":"sum"}`)},
		{ID: 3, Type: TypeGrid, Grading: GradingAuto, Points: 1, Config: json.RawMessage(`{"chart_ref":{"chart_key":"07-paal-qatal","rows":["r1"]}}`)},
	}
	list := ChecklistFor(sheet, items, nil, nil, nil)
	codes := map[string]int{}
	for _, issue := range list.Errors {
		codes[issue.Code]++
	}
	if len(list.Errors) != 2 || codes[IssueMissingKey] != 1 || codes[IssueEmptyGroup] != 1 {
		t.Fatalf("errors = %+v", list.Errors)
	}
	// A chart not built yet is a reminder, not a blocker.
	warned := map[string]int{}
	for _, issue := range list.Warnings {
		warned[issue.Code]++
	}
	if len(list.Warnings) != 2 || warned[IssueMissingChart] != 1 || warned[IssuePoints] != 1 {
		t.Fatalf("warnings = %+v", list.Warnings)
	}
}

func TestChecklistMediaAndMixedScript(t *testing.T) {
	item := Item{
		ID: 4, Type: TypeTask, Grading: GradingCompletion, Points: 1,
		Config: json.RawMessage(`{"boxes":1,"checks":[{"id":"v","label":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"שלוםhello","lang":"en"}]}]}}],"image_media_id":9}`),
	}
	missing := ChecklistFor(Worksheet{}, []Item{item}, nil, nil, nil)
	if len(missing.Errors) != 1 || missing.Errors[0].Code != IssueMissingMedia {
		t.Fatalf("missing = %+v", missing.Errors)
	}
	if len(missing.Warnings) != 1 || missing.Warnings[0].Code != IssueMixedScript {
		t.Fatalf("warnings = %+v", missing.Warnings)
	}
	present := ChecklistFor(Worksheet{}, []Item{item}, []Media{{ID: 9, URL: "https://video.example/v"}}, nil, nil)
	if len(present.Errors) != 0 {
		t.Fatalf("present media still blocked: %+v", present.Errors)
	}
}

func TestRevisionDueEveryFiveMinutes(t *testing.T) {
	now := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)
	latest := Revision{Reason: "autosave", SavedBy: "prof", SavedAt: now.Add(-4 * time.Minute)}
	if revisionDue(latest, "prof", now) {
		t.Fatal("autosave inside five minutes opened another revision")
	}
	if !revisionDue(latest, "other", now) {
		t.Fatal("a second editor should snapshot")
	}
	latest.SavedAt = now.Add(-5 * time.Minute)
	if !revisionDue(latest, "prof", now) {
		t.Fatal("five minutes should open a revision")
	}
	latest.Reason = "publish"
	if !revisionDue(latest, "prof", now) {
		t.Fatal("a publish should not suppress the next autosave")
	}
}

func TestDefaultItemsValidate(t *testing.T) {
	for _, itemType := range []string{
		TypeInstruction, TypeTask, TypeDuration, TypeResponse, TypeCloze,
		TypeChoice, TypeMatch, TypeGrid, TypeSelect, TypePrint, TypeGroup, TypeSection,
	} {
		item, err := DefaultItem(itemType)
		if err != nil {
			t.Fatal(itemType, err)
		}
		if err := ValidateItem(item); err != nil {
			t.Fatalf("%s: %v", itemType, err)
		}
	}
	if _, err := DefaultItem("essay"); err == nil {
		t.Fatal("unknown type was accepted")
	}
}

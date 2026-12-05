package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"glossias/src/pkg/testutil"
	"strings"
	"testing"

	"glossias/src/pkg/database"
)

func TestImportRejectsGreek(t *testing.T) {
	mock := database.NewMockDBTX()
	SetDB(mock)
	t.Cleanup(func() { SetDB(struct{}{}) })
	_, err := ImportDraft(context.Background(), ImportRequest{
		CourseID: 1,
		Worksheet: &ImportWorksheet{
			Code: "7.1", LanguageCode: LangGreek,
			Settings: json.RawMessage(`{}`),
		},
		Items: []ImportItem{instructionItem()},
	})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
}

func TestImportWeeksOneToSixDropKeys(t *testing.T) {
	mock := database.NewMockDBTX()
	mock.StubQuery("name: CreateWorksheet :one", [][]any{testutil.WorksheetRow{ID: 9, CourseID: 1, Code: "1.1", Week: 1, Part: 1}.Row()}, nil)
	mock.StubQuery("name: CreateImportedWorksheetItems :many", [][]any{{int32(3), "i1"}}, nil)
	mock.StubQuery("name: CreateWorksheetRevision :one", [][]any{testutil.RevisionRow(9, `{}`, "import")}, nil)
	SetDB(mock)
	t.Cleanup(func() { SetDB(struct{}{}) })

	_, err := ImportDraft(context.Background(), ImportRequest{
		CourseID:  1,
		SavedBy:   "admin-1",
		Worksheet: &ImportWorksheet{Code: "1.1", LanguageCode: LangHebrew},
		Items: []ImportItem{{
			ClientID:  "i1",
			Type:      TypeResponse,
			Grading:   GradingAuto,
			Points:    1,
			Config:    json.RawMessage(`{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"sound","lang":"en"}]}]},"language":"translit","size":"word"}`),
			AnswerKey: json.RawMessage(`{"accepted":["bah"]}`),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls("name: CreateImportedWorksheetItems")
	if len(calls) != 1 {
		t.Fatalf("item inserts = %d", len(calls))
	}
	keys, _ := calls[0].Args[7].([]string)
	flags, _ := calls[0].Args[10].([]string)
	if len(keys) != 1 || keys[0] != "" {
		t.Fatalf("stored key = %#v", keys)
	}
	if len(flags) != 1 || flags[0] != "needs_key" {
		t.Fatalf("stored flags = %#v", flags)
	}
	// Regression: the import revision held {code, sourceRef, items: <count>},
	// which Restore cannot read.
	revs := mock.Calls("name: CreateWorksheetRevision")
	if len(revs) != 1 {
		t.Fatalf("revisions = %d", len(revs))
	}
	var snap struct {
		Worksheet Worksheet `json:"worksheet"`
		Items     []Item    `json:"items"`
	}
	var raw string
	for _, arg := range revs[0].Args {
		if text := fmt.Sprint(arg); strings.HasPrefix(text, "{") {
			raw = text
		}
	}
	if err := json.Unmarshal([]byte(raw), &snap); err != nil || snap.Worksheet.Code != "1.1" || len(snap.Items) != 1 || snap.Items[0].ID != 3 {
		t.Fatalf("import snapshot = %s (%v)", raw, err)
	}
}

func TestImportRefusesPublished(t *testing.T) {
	mock := database.NewMockDBTX()
	mock.StubQuery("name: GetWorksheetByCode :one", [][]any{testutil.WorksheetRow{ID: 4, CourseID: 1, Status: "published"}.Row()}, nil)
	SetDB(mock)
	t.Cleanup(func() { SetDB(struct{}{}) })
	_, err := ImportDraft(context.Background(), ImportRequest{
		CourseID:  1,
		Worksheet: &ImportWorksheet{Code: "7.1", LanguageCode: LangHebrew},
		Items:     []ImportItem{instructionItem()},
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v", err)
	}
}

// Regression: re-running the importer deleted a draft the professor had
// already edited, and its history with it.
func TestImportRefusesEditedDraftUnlessReplace(t *testing.T) {
	edited := testutil.WorksheetRow{ID: 4, CourseID: 1, Version: 3}.Row()
	mock := database.NewMockDBTX()
	mock.StubQuery("name: GetWorksheetByCode :one", [][]any{edited}, nil)
	SetDB(mock)
	t.Cleanup(func() { SetDB(struct{}{}) })
	_, err := ImportDraft(context.Background(), ImportRequest{
		CourseID:  1,
		Worksheet: &ImportWorksheet{Code: "7.1", LanguageCode: LangHebrew},
		Items:     []ImportItem{instructionItem()},
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v", err)
	}
	if n := len(mock.Calls("DELETE FROM worksheets")); n != 0 {
		t.Fatalf("deletes = %d, want none", n)
	}
}

// Regression: imported charts were stored without the chart schema check.
func TestImportRejectsInvalidChart(t *testing.T) {
	_, err := prepareImport(ImportRequest{
		CourseID: 1,
		Charts: []ImportChart{{
			Key:        "07-paal-qatal",
			Definition: json.RawMessage(`{"shape":"qatal","binyan":"paal","columns":["אתה"],"rows":["מָצָא"]}`),
			AnswerKey:  json.RawMessage(`{"cells":{"מָצָא/אתה":{"accepted":["מָצָאתָ"]}}}`),
		}},
	})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
}

func instructionItem() ImportItem {
	return ImportItem{
		ClientID: "i1",
		Type:     TypeInstruction,
		Grading:  GradingNone,
		Config:   json.RawMessage(`{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Directions.","lang":"en"}]}]}}`),
	}
}

// Regression: picture crops were stored as bucket "worksheets" plus the
// importer's local path, an object never uploaded, so the library and the
// publish checklist treated the picture as present.
func TestImportNeverStoresMediaFile(t *testing.T) {
	mock := database.NewMockDBTX()
	mock.StubQuery("name: UpsertImportedWorksheetMedia :many", [][]any{{int32(5), "7.1 picture 1"}}, nil)
	mock.StubQuery("name: CreateWorksheet :one", [][]any{testutil.WorksheetRow{ID: 9, CourseID: 1}.Row()}, nil)
	mock.StubQuery("name: CreateImportedWorksheetItems :many", [][]any{{int32(3), "i1"}}, nil)
	mock.StubQuery("name: CreateWorksheetRevision :one", [][]any{testutil.RevisionRow(9, `{}`, "import")}, nil)
	SetDB(mock)
	t.Cleanup(func() { SetDB(struct{}{}) })
	if _, err := ImportDraft(context.Background(), ImportRequest{
		CourseID:  1,
		Worksheet: &ImportWorksheet{Code: "7.1", LanguageCode: LangHebrew},
		Items:     []ImportItem{instructionItem()},
		Media:     []ImportMedia{{Name: "7.1 picture 1", Kind: "image", FilePath: "worksheets/7.1/picture-1.png"}},
	}); err != nil {
		t.Fatal(err)
	}
	calls := mock.Calls("name: UpsertImportedWorksheetMedia")
	if len(calls) != 1 {
		t.Fatalf("media upserts = %d", len(calls))
	}
	for _, arg := range calls[0].Args {
		if strings.Contains(fmt.Sprint(arg), "picture-1.png") || strings.Contains(fmt.Sprint(arg), "[worksheets]") {
			t.Fatalf("stored a file reference: %#v", calls[0].Args)
		}
	}
}

package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"glossias/src/pkg/database"

	"github.com/jackc/pgx/v5/pgtype"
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
	mock.StubQuery("name: CreateWorksheet :one", [][]any{worksheetRow(9, 1, "1.1", 1, 1, "draft")}, nil)
	mock.StubQuery("name: CreateImportedWorksheetItems :many", [][]any{{int32(3), "i1"}}, nil)
	mock.StubQuery("name: CreateWorksheetRevision :one", [][]any{revisionRow(9)}, nil)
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
	keys, _ := calls[0].Args[6].([]string)
	flags, _ := calls[0].Args[9].([]string)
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
	mock.StubQuery("name: GetWorksheetByCode :one", [][]any{worksheetRow(4, 1, "7.1", 7, 1, "published")}, nil)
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
	edited := worksheetRow(4, 1, "7.1", 7, 1, "draft")
	edited[13] = int32(3)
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

func worksheetRow(id, course int32, code string, week, part int32, status string) []any {
	return []any{
		id, course, code, week, part,
		pgtype.Text{String: "title", Valid: true},
		"he",
		pgtype.Int4{},
		pgtype.Numeric{},
		status,
		pgtype.Timestamptz{},
		pgtype.Timestamptz{},
		[]byte(`{"feedback":"per_item","graded_marks":[]}`),
		int32(1),
		pgtype.Text{},
		pgtype.Timestamptz{},
		pgtype.Timestamptz{},
	}
}

func revisionRow(worksheetID int32) []any {
	return []any{
		int64(1), worksheetID, []byte(`{}`), "import",
		pgtype.Text{String: "admin-1", Valid: true},
		pgtype.Timestamptz{},
	}
}

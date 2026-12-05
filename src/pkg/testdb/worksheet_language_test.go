//go:build integration

package testdb

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"glossias/src/pkg/worksheets"
)

func emptyCourse(t *testing.T, f *Fixture, number string) int {
	t.Helper()
	var id int
	if err := f.Pool.QueryRow(context.Background(),
		`INSERT INTO courses (course_number, name) VALUES ($1, $1) RETURNING course_id`, number,
	).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Regression: the first worksheet made from a template in an empty Greek
// course was created as Hebrew.
func TestTemplateLanguage(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	vars := worksheets.TemplateVars{Story: "01a", Chapter: "1", Cards: "1-10", Lecture: "1"}

	greek := emptyCourse(t, f, "GRC-101")
	doc, err := worksheets.ApplyWorksheetTemplate(ctx, greek, "weekly-a", "3.1", "", worksheets.LangGreek, vars)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Worksheet.LanguageCode != worksheets.LangGreek {
		t.Fatalf("explicit language = %q, want grc", doc.Worksheet.LanguageCode)
	}
	// Without a language the course's existing worksheets decide.
	doc, err = worksheets.ApplyWorksheetTemplate(ctx, greek, "weekly-b", "3.2", "", "", vars)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Worksheet.LanguageCode != worksheets.LangGreek {
		t.Fatalf("inferred language = %q, want grc", doc.Worksheet.LanguageCode)
	}
	// An empty course with no language falls back to Hebrew.
	empty := emptyCourse(t, f, "HEB-EMPTY")
	doc, err = worksheets.ApplyWorksheetTemplate(ctx, empty, "weekly-a", "3.1", "", "", vars)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Worksheet.LanguageCode != worksheets.LangHebrew {
		t.Fatalf("fallback language = %q, want he", doc.Worksheet.LanguageCode)
	}

	if _, err := worksheets.ApplyWorksheetTemplate(ctx, greek, "weekly-a", "4.1", "", "la", vars); !errors.Is(err, worksheets.ErrInvalid) {
		t.Fatalf("unknown language err = %v, want invalid", err)
	}
	sheets, err := worksheets.ListWorksheets(ctx, greek)
	if err != nil {
		t.Fatal(err)
	}
	if len(sheets) != 2 {
		t.Fatalf("worksheets = %d, want 2 (the refused one left nothing)", len(sheets))
	}
}

// The language of a worksheet students have answered cannot change: graded
// marks and answer normalization depend on it. Saves and restores alike.
func TestLanguageLockedOnceAnswered(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)

	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	before := sheet.LanguageCode
	changed := sheet
	changed.LanguageCode = worksheets.LangGreek
	changed.Settings = json.RawMessage(`{"feedback":"per_item","graded_marks":[]}`)
	if _, err := worksheets.UpdateWorksheet(ctx, changed); !errors.Is(err, worksheets.ErrLanguageLocked) {
		t.Fatalf("answered language change err = %v, want locked", err)
	}
	// A stale version is still an edit conflict, not a lock.
	stale := changed
	stale.Version--
	if _, err := worksheets.UpdateWorksheet(ctx, stale); !errors.Is(err, worksheets.ErrConflict) {
		t.Fatalf("stale save err = %v, want conflict", err)
	}
	after, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.LanguageCode != before || after.Version != sheet.Version {
		t.Fatalf("after refusal: language %q version %d", after.LanguageCode, after.Version)
	}
	// Other fields still save.
	sheet.Title = "Retitled"
	if sheet, err = worksheets.UpdateWorksheet(ctx, sheet); err != nil {
		t.Fatal(err)
	}

	// Restoring a revision in another language is refused too.
	raw, err := json.Marshal(struct {
		Worksheet worksheets.Worksheet `json:"worksheet"`
		Items     []worksheets.Item    `json:"items"`
	}{changed, nil})
	if err != nil {
		t.Fatal(err)
	}
	rev, err := worksheets.CreateRevision(ctx, worksheets.Revision{
		WorksheetID: s.ref.ID, Snapshot: raw, Reason: "autosave", SavedBy: f.Data.SuperAdmin,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := worksheets.Restore(ctx, s.ref.ID, rev.ID, sheet.Version, f.Data.SuperAdmin, false); !errors.Is(err, worksheets.ErrLanguageLocked) {
		t.Fatalf("restore err = %v, want locked", err)
	}

	// A worksheet nobody has answered can still change language.
	draft, err := worksheets.GetWorksheet(ctx, s.draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	draft.LanguageCode = worksheets.LangGreek
	draft.Settings = json.RawMessage(`{"feedback":"per_item","graded_marks":[]}`)
	if draft, err = worksheets.UpdateWorksheet(ctx, draft); err != nil {
		t.Fatal(err)
	}
	if draft.LanguageCode != worksheets.LangGreek {
		t.Fatalf("draft language = %q", draft.LanguageCode)
	}
}

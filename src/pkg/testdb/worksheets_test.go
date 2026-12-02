//go:build integration

package testdb

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"glossias/src/pkg/testdb/seed"
	"glossias/src/pkg/worksheets"
)

func TestWorksheetModelRoundTrip(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	var published seed.WorksheetRef
	for _, ref := range f.Data.Worksheets {
		if ref.CourseID == f.Data.PaidCourses[0] && ref.Status == "published" {
			published = ref
			break
		}
	}
	if published.ID == 0 {
		t.Fatal("no published worksheet in the seed")
	}
	user := f.Data.Students[seed.KindPaid][0]

	view, err := worksheets.LoadForStudent(ctx, published.ID, user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Worksheet.Code != "7.1" || len(view.Items) < 5 {
		t.Fatalf("loaded %s with %d items", view.Worksheet.Code, len(view.Items))
	}
	if len(view.Responses) != 1 || view.Responses[0].ItemID != published.ResponseItemID {
		t.Fatalf("responses = %+v", view.Responses)
	}
	var sawChild bool
	for _, item := range view.Items {
		if item.ParentID != nil {
			sawChild = true
		}
	}
	if !sawChild {
		t.Fatal("published sheet has no grouped child")
	}

	sheet, err := worksheets.GetWorksheet(ctx, published.ID)
	if err != nil {
		t.Fatal(err)
	}
	sheet.Title = "Story 01a revised"
	saved, err := worksheets.UpdateWorksheet(ctx, sheet)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Version != sheet.Version+1 {
		t.Fatalf("version = %d, want %d", saved.Version, sheet.Version+1)
	}
	if _, err := worksheets.UpdateWorksheet(ctx, sheet); !errors.Is(err, worksheets.ErrConflict) {
		t.Fatalf("stale save err = %v, want conflict", err)
	}

	created, err := worksheets.CreateItem(ctx, worksheets.Item{
		WorksheetID: published.ID,
		Type:        worksheets.TypeInstruction,
		Grading:     worksheets.GradingNone,
		Config:      json.RawMessage(`{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Added in the test.","lang":"en"}]}]}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Position < 2 || created.SchemaVersion != 1 {
		t.Fatalf("created item %+v", created)
	}
	if _, err := worksheets.CreateItem(ctx, worksheets.Item{
		WorksheetID: published.ID,
		Type:        worksheets.TypeResponse,
		Grading:     worksheets.GradingNone,
		Config:      created.Config,
	}); err == nil {
		t.Fatal("response config was accepted as an instruction")
	}

	due := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	dates, err := worksheets.UpsertSectionDates(ctx, worksheets.SectionDates{
		SectionCourseID: f.Data.PaidCourses[0],
		WorksheetID:     published.ID,
		DueAt:           &due,
	})
	if err != nil {
		t.Fatal(err)
	}
	if dates.DueAt == nil || !dates.DueAt.Equal(due) {
		t.Fatalf("section due = %v", dates.DueAt)
	}
}

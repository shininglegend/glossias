//go:build integration

package testdb

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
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
	body, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if json.Valid(body) && containsKey(body, "answerKey", "reviewFlags") {
		t.Fatalf("student view leaked a key or a review flag: %s", body)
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
		WorksheetID:      published.ID,
		WorksheetVersion: saved.Version,
		Type:             worksheets.TypeInstruction,
		Grading:          worksheets.GradingNone,
		Config:           json.RawMessage(`{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Added in the test.","lang":"en"}]}]}}`),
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
	if _, err := worksheets.UpsertSectionDates(ctx, worksheets.SectionDates{
		SectionCourseID: published.CourseID,
		WorksheetID:     published.ID,
		DueAt:           &due,
	}); err == nil {
		t.Fatal("the worksheet's own course was accepted as a section")
	}
	sectionID := f.Data.TrialCourses[0]
	if _, err := f.Pool.Exec(ctx, `INSERT INTO course_sections (parent_course_id, section_course_id) VALUES ($1, $2)`, published.CourseID, sectionID); err != nil {
		t.Fatal(err)
	}
	dates, err := worksheets.UpsertSectionDates(ctx, worksheets.SectionDates{
		SectionCourseID: sectionID,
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

func containsKey(body []byte, keys ...string) bool {
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return true
	}
	var walk func(any) bool
	walk = func(n any) bool {
		switch t := n.(type) {
		case map[string]any:
			for _, key := range keys {
				if _, ok := t[key]; ok {
					return true
				}
			}
			for _, child := range t {
				if walk(child) {
					return true
				}
			}
		case []any:
			for _, child := range t {
				if walk(child) {
					return true
				}
			}
		}
		return false
	}
	return walk(decoded)
}

func TestWorksheetGuards(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	var published, draft seed.WorksheetRef
	for _, ref := range f.Data.Worksheets {
		if ref.CourseID != f.Data.PaidCourses[0] {
			continue
		}
		switch ref.Status {
		case "published":
			published = ref
		case "draft":
			draft = ref
		}
	}
	user := f.Data.Students[seed.KindPaid][0]
	if _, err := worksheets.LoadForStudent(ctx, draft.ID, user); !errors.Is(err, worksheets.ErrNotFound) {
		t.Fatalf("draft load err = %v", err)
	}
	if err := worksheets.DeleteWorksheet(ctx, published.ID); !errors.Is(err, worksheets.ErrWorksheetHasAnswers) {
		t.Fatalf("delete sheet err = %v", err)
	}
	if err := worksheets.DeleteChart(ctx, published.CourseID); !errors.Is(err, worksheets.ErrChartHasCells) {
		t.Fatalf("delete chart err = %v", err)
	}

	sheet, err := worksheets.GetWorksheet(ctx, published.ID)
	if err != nil {
		t.Fatal(err)
	}
	items, err := worksheets.ListItems(ctx, published.ID)
	if err != nil {
		t.Fatal(err)
	}
	var groupID int
	for _, item := range items {
		if item.Type == worksheets.TypeGroup {
			groupID = item.ID
		}
	}
	if groupID == 0 {
		t.Fatal("no group")
	}
	if err := worksheets.SoftDeleteItem(ctx, published.ID, groupID, sheet.Version); err != nil {
		t.Fatal(err)
	}
	left, err := worksheets.ListItems(ctx, published.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range left {
		if item.ID == groupID || (item.ParentID != nil && *item.ParentID == groupID) {
			t.Fatalf("deleted group still listed: %+v", item)
		}
	}

	saved, err := worksheets.SaveResponse(ctx, worksheets.Response{
		UserID: user, ItemID: published.ResponseItemID, WorksheetID: published.ID,
		Value: json.RawMessage(`{"text":"bah"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.ChecksUsed != 0 || saved.State != "saved" {
		t.Fatalf("autosave = %+v", saved)
	}
	checked, err := worksheets.CheckResponse(ctx, worksheets.Response{
		UserID: user, ItemID: published.ResponseItemID, WorksheetID: published.ID,
		State: "correct", PointsAwarded: floatPtr(1),
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if checked.ChecksUsed != 1 {
		t.Fatalf("checks_used = %d", checked.ChecksUsed)
	}
	if _, err := worksheets.SaveResponse(ctx, worksheets.Response{
		UserID: user, ItemID: published.ResponseItemID, WorksheetID: published.ID,
		Value: json.RawMessage(`{"text":"nope"}`),
	}); !errors.Is(err, worksheets.ErrLocked) {
		t.Fatalf("autosave after check err = %v", err)
	}
	again, err := worksheets.GetResponse(ctx, user, published.ResponseItemID, "")
	if err != nil {
		t.Fatal(err)
	}
	if again.ChecksUsed != 1 || strings.Contains(string(again.Value), "nope") {
		t.Fatalf("checked answer was overwritten: %+v", again)
	}
}

func floatPtr(v float64) *float64 { return &v }

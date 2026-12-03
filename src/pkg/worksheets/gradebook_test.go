package worksheets

import (
	"strings"
	"testing"
	"time"
)

func TestAssembleGradebookTotals(t *testing.T) {
	expected := 20.0
	sheets := []GradebookWorksheet{
		{ID: 1, Code: "7.1", ExpectedPoints: &expected},
		{ID: 2, Code: "7.2"},
	}
	people := []GradebookStudent{
		{UserID: "a", Email: "a@school.edu", Name: "Ada"},
		{UserID: "b", Email: "b@school.edu", Name: "Ben"},
	}
	when := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	scores := []Score{
		{UserID: "a", WorksheetID: 1, Status: ScoreGraded, Points: 15, MaxPoints: 20, SubmittedAt: &when},
		{UserID: "a", WorksheetID: 2, Status: ScoreInProgress, Points: 4, MaxPoints: 10},
		{UserID: "b", WorksheetID: 1, Status: ScoreSubmitted, Points: 10, MaxPoints: 20, PendingCount: 1},
		{UserID: "c", WorksheetID: 1, Status: ScoreGraded, Points: 20, MaxPoints: 20},
		{UserID: "a", WorksheetID: 9, Status: ScoreGraded, Points: 100, MaxPoints: 100},
	}
	book := assembleGradebook(3, "", people, sheets, scores)
	if book.Section != "all" {
		t.Fatalf("section = %q", book.Section)
	}
	if len(book.Students) != 2 || len(book.Students[0].Cells) != 2 {
		t.Fatalf("shape = %d students", len(book.Students))
	}
	ada := book.Students[0]
	if ada.Cells[0].Points == nil || *ada.Cells[0].Points != 15 || ada.Cells[0].Status != ScoreGraded {
		t.Fatalf("ada 7.1 = %+v", ada.Cells[0])
	}
	if ada.Cells[1].Status != ScoreInProgress || ada.TotalPoints != 19 || ada.TotalMax != 30 {
		t.Fatalf("ada totals = %+v", ada)
	}
	if book.Students[1].Cells[1].Points != nil {
		t.Fatal("ben has no 7.2 score")
	}
	if book.Students[1].TotalMax != 30 || book.Students[1].TotalPoints != 10 {
		t.Fatalf("ben totals = %+v", book.Students[1])
	}
	if book.Worksheets[1].TotalMax != 20 || book.TotalPoints != 29 || book.TotalMax != 60 {
		t.Fatalf("column totals = %+v book %v/%v", book.Worksheets[1], book.TotalPoints, book.TotalMax)
	}
}

func TestPopuliCSV(t *testing.T) {
	book := assembleGradebook(3, "all", []GradebookStudent{
		{UserID: "a", Email: "ada,lovelace@school.edu", Name: "Ada"},
		{UserID: "b", Name: "No Email"},
	}, []GradebookWorksheet{
		{ID: 1, Code: "7.1", ExpectedPoints: float64Ptr(20)},
		{ID: 2, Code: "7.2"},
	}, []Score{
		{UserID: "a", WorksheetID: 1, Status: ScoreGraded, Points: 15, MaxPoints: 20},
		{UserID: "a", WorksheetID: 2, Status: ScoreInProgress, Points: 4, MaxPoints: 10},
		{UserID: "b", WorksheetID: 1, Status: ScoreSubmitted, Points: 10.5, MaxPoints: 20},
	})
	body, err := PopuliCSV(book)
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	want := "Student ID,7.1,7.2\n\"ada,lovelace@school.edu\",15,\nb,10.5,\n"
	if got != want {
		t.Fatalf("csv =\n%s\nwant\n%s", got, want)
	}
	if strings.Contains(got, "4") {
		t.Fatal("in-progress points were exported")
	}
}

func TestPlainTextAndDuration(t *testing.T) {
	raw := []byte(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Speed-read Story 01a","lang":"en"}]}]}`)
	if got := gradebookPlain(raw); got != "Speed-read Story 01a" {
		t.Fatalf("plain = %q", got)
	}
	minutes, seconds, total := durationOf([]byte(`{"minutes":1,"seconds":5}`))
	if minutes != 1 || seconds != 5 || total != 65 {
		t.Fatalf("duration = %d %d %d", minutes, seconds, total)
	}
	label, pair := durationMeta([]byte(`{"prompt":{"type":"doc","content":[{"type":"text","text":"Speed-read"}]},"pair_key":"01a"}`))
	if label != "Speed-read" || pair != "01a" {
		t.Fatalf("meta = %q %q", label, pair)
	}
}

func float64Ptr(v float64) *float64 { return &v }

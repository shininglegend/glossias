package testutil

import "github.com/jackc/pgx/v5/pgtype"

// WorksheetRow describes a worksheets row for mock-DB stubs. Zero fields take
// the defaults noted on each.
type WorksheetRow struct {
	ID, CourseID int32
	Code         string // "7.1"
	Week, Part   int32  // 7, 1
	Title        string // "title"
	Status       string // "draft"
	Points       pgtype.Numeric
	Settings     string // per-item feedback, no graded marks
	Version      int32  // 1
	SourceRef    string
}

// Row is the row in the column order of the generated db.Worksheet scan, so
// a migration that adds a worksheets column changes one builder.
func (w WorksheetRow) Row() []any {
	if w.Code == "" {
		w.Code = "7.1"
	}
	if w.Week == 0 {
		w.Week = 7
	}
	if w.Part == 0 {
		w.Part = 1
	}
	if w.Title == "" {
		w.Title = "title"
	}
	if w.Status == "" {
		w.Status = "draft"
	}
	if w.Settings == "" {
		w.Settings = `{"feedback":"per_item","graded_marks":[]}`
	}
	if w.Version == 0 {
		w.Version = 1
	}
	return []any{
		w.ID, w.CourseID, w.Code, w.Week, w.Part,
		pgtype.Text{String: w.Title, Valid: true},
		"he",
		pgtype.Int4{},
		w.Points,
		w.Status,
		pgtype.Timestamptz{},
		pgtype.Timestamptz{},
		[]byte(w.Settings),
		w.Version,
		pgtype.Text{String: w.SourceRef, Valid: w.SourceRef != ""},
		pgtype.Timestamptz{},
		pgtype.Timestamptz{},
	}
}

// RevisionRow is a worksheet_revisions row saved by admin-1 for mock-DB stubs.
func RevisionRow(worksheetID int32, snapshot, reason string) []any {
	return []any{
		int64(1), worksheetID, []byte(snapshot), reason,
		pgtype.Text{String: "admin-1", Valid: true},
		pgtype.Timestamptz{},
	}
}

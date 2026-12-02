package worksheets

import (
	"context"
	"errors"

	"glossias/src/pkg/generated/db"
)

// CreateWorksheet inserts a worksheet at version 1.
func CreateWorksheet(ctx context.Context, in Worksheet) (Worksheet, error) {
	if err := ready(); err != nil {
		return Worksheet{}, err
	}
	settings, err := normalizeSettings(in.Settings)
	if err != nil {
		return Worksheet{}, err
	}
	in.Settings = settings
	if in.Status == "" {
		in.Status = StatusDraft
	}
	if err := ValidateWorksheet(in); err != nil {
		return Worksheet{}, err
	}
	points, err := numericPtr(in.ExpectedPoints)
	if err != nil {
		return Worksheet{}, err
	}
	row, err := queries.CreateWorksheet(ctx, db.CreateWorksheetParams{
		CourseID:       int32(in.CourseID),
		Code:           in.Code,
		Week:           int32(in.Week),
		Part:           int32(in.Part),
		Title:          textOrNull(in.Title),
		LanguageCode:   in.LanguageCode,
		StoryID:        pgInt(in.StoryID),
		ExpectedPoints: points,
		Status:         in.Status,
		AvailableFrom:  pgTime(in.AvailableFrom),
		DueAt:          pgTime(in.DueAt),
		SourceRef:      textOrNull(in.SourceRef),
		Settings:       string(in.Settings),
	})
	if err != nil {
		return Worksheet{}, err
	}
	return toWorksheet(row)
}

// GetWorksheet returns one worksheet, draft or published.
func GetWorksheet(ctx context.Context, id int) (Worksheet, error) {
	if err := ready(); err != nil {
		return Worksheet{}, err
	}
	row, err := queries.GetWorksheet(ctx, int32(id))
	if err != nil {
		return Worksheet{}, dbErr(err)
	}
	return toWorksheet(row)
}

// GetWorksheetByCode returns the worksheet with this code in the course.
func GetWorksheetByCode(ctx context.Context, courseID int, code string) (Worksheet, error) {
	if err := ready(); err != nil {
		return Worksheet{}, err
	}
	row, err := queries.GetWorksheetByCode(ctx, db.GetWorksheetByCodeParams{
		CourseID: int32(courseID),
		Code:     code,
	})
	if err != nil {
		return Worksheet{}, dbErr(err)
	}
	return toWorksheet(row)
}

// ListWorksheets returns every worksheet in a course, in week then part order.
func ListWorksheets(ctx context.Context, courseID int) ([]Worksheet, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetsByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	return worksheetsOf(rows)
}

// ListPublishedWorksheets returns the worksheets students are allowed to see.
func ListPublishedWorksheets(ctx context.Context, courseID int) ([]Worksheet, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListPublishedWorksheetsByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	return worksheetsOf(rows)
}

// UpdateWorksheet saves a worksheet and bumps its version. The caller's
// Version must be the version they read; otherwise ErrConflict is returned.
func UpdateWorksheet(ctx context.Context, in Worksheet) (Worksheet, error) {
	if err := ready(); err != nil {
		return Worksheet{}, err
	}
	settings, err := normalizeSettings(in.Settings)
	if err != nil {
		return Worksheet{}, err
	}
	in.Settings = settings
	if err := ValidateWorksheet(in); err != nil {
		return Worksheet{}, err
	}
	points, err := numericPtr(in.ExpectedPoints)
	if err != nil {
		return Worksheet{}, err
	}
	row, err := queries.UpdateWorksheet(ctx, db.UpdateWorksheetParams{
		WorksheetID:    int32(in.ID),
		Version:        int32(in.Version),
		Code:           in.Code,
		Week:           int32(in.Week),
		Part:           int32(in.Part),
		Title:          textOrNull(in.Title),
		LanguageCode:   in.LanguageCode,
		StoryID:        pgInt(in.StoryID),
		ExpectedPoints: points,
		Status:         in.Status,
		AvailableFrom:  pgTime(in.AvailableFrom),
		DueAt:          pgTime(in.DueAt),
		SourceRef:      textOrNull(in.SourceRef),
		Settings:       string(in.Settings),
	})
	if err != nil {
		if !errors.Is(dbErr(err), ErrNotFound) {
			return Worksheet{}, err
		}
		if _, getErr := queries.GetWorksheet(ctx, int32(in.ID)); getErr != nil {
			return Worksheet{}, dbErr(getErr)
		}
		return Worksheet{}, ErrConflict
	}
	return toWorksheet(row)
}

// DeleteWorksheet removes a worksheet and the rows that cascade from it.
func DeleteWorksheet(ctx context.Context, id int) error {
	if err := ready(); err != nil {
		return err
	}
	return queries.DeleteWorksheet(ctx, int32(id))
}

// UpsertSectionDates sets a section's open and due override for a worksheet.
func UpsertSectionDates(ctx context.Context, in SectionDates) (SectionDates, error) {
	if err := ready(); err != nil {
		return SectionDates{}, err
	}
	row, err := queries.UpsertWorksheetSectionDates(ctx, db.UpsertWorksheetSectionDatesParams{
		SectionCourseID: int32(in.SectionCourseID),
		WorksheetID:     int32(in.WorksheetID),
		AvailableFrom:   pgTime(in.AvailableFrom),
		DueAt:           pgTime(in.DueAt),
	})
	if err != nil {
		return SectionDates{}, err
	}
	return SectionDates{
		SectionCourseID: int(row.SectionCourseID),
		WorksheetID:     int(row.WorksheetID),
		AvailableFrom:   timePtr(row.AvailableFrom),
		DueAt:           timePtr(row.DueAt),
	}, nil
}

// ListSectionDates returns every section override for a worksheet.
func ListSectionDates(ctx context.Context, worksheetID int) ([]SectionDates, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetSectionDates(ctx, int32(worksheetID))
	if err != nil {
		return nil, err
	}
	out := make([]SectionDates, len(rows))
	for i, row := range rows {
		out[i] = SectionDates{
			SectionCourseID: int(row.SectionCourseID),
			WorksheetID:     int(row.WorksheetID),
			AvailableFrom:   timePtr(row.AvailableFrom),
			DueAt:           timePtr(row.DueAt),
		}
	}
	return out, nil
}

// DeleteSectionDates removes one section override.
func DeleteSectionDates(ctx context.Context, sectionCourseID, worksheetID int) error {
	if err := ready(); err != nil {
		return err
	}
	return queries.DeleteWorksheetSectionDates(ctx, db.DeleteWorksheetSectionDatesParams{
		SectionCourseID: int32(sectionCourseID),
		WorksheetID:     int32(worksheetID),
	})
}

func worksheetsOf(rows []db.Worksheet) ([]Worksheet, error) {
	out := make([]Worksheet, len(rows))
	for i, row := range rows {
		sheet, err := toWorksheet(row)
		if err != nil {
			return nil, err
		}
		out[i] = sheet
	}
	return out, nil
}

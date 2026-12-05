package worksheets

import (
	"context"
	"fmt"

	"glossias/src/pkg/generated/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// CreateMedia inserts a course media library entry.
func CreateMedia(ctx context.Context, in Media) (Media, error) {
	if err := ready(); err != nil {
		return Media{}, err
	}
	if in.CourseID < 1 || in.Name == "" {
		return Media{}, fmt.Errorf("%w: media name and course are required", ErrInvalid)
	}
	if err := oneOf(mediaKinds, in.Kind, "media kind"); err != nil {
		return Media{}, err
	}
	row, err := queries.CreateWorksheetMedia(ctx, db.CreateWorksheetMediaParams{
		CourseID: int32(in.CourseID),
		Name:     in.Name,
		Kind:     in.Kind,
		Url:      textOrNull(in.URL),
		Bucket:   textOrNull(in.Bucket),
		FilePath: textOrNull(in.FilePath),
		StoryID:  pgInt(in.StoryID),
	})
	if err != nil {
		return Media{}, writeErr(err)
	}
	return toMedia(row), nil
}

// GetMedia returns one media entry.
func GetMedia(ctx context.Context, id int) (Media, error) {
	if err := ready(); err != nil {
		return Media{}, err
	}
	row, err := queries.GetWorksheetMedia(ctx, int32(id))
	if err != nil {
		return Media{}, dbErr(err)
	}
	return toMedia(row), nil
}

// ListMedia returns a course's media library, ordered by name.
func ListMedia(ctx context.Context, courseID int) ([]Media, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetMediaByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	out := make([]Media, len(rows))
	for i, row := range rows {
		out[i] = toMedia(row)
	}
	return out, nil
}

// UpdateMedia replaces the editable fields of a media entry.
func UpdateMedia(ctx context.Context, in Media) (Media, error) {
	if err := ready(); err != nil {
		return Media{}, err
	}
	if in.ID < 1 || in.Name == "" {
		return Media{}, fmt.Errorf("%w: media id and name are required", ErrInvalid)
	}
	if err := oneOf(mediaKinds, in.Kind, "media kind"); err != nil {
		return Media{}, err
	}
	row, err := queries.UpdateWorksheetMedia(ctx, db.UpdateWorksheetMediaParams{
		MediaID:  int32(in.ID),
		Name:     in.Name,
		Kind:     in.Kind,
		Url:      textOrNull(in.URL),
		Bucket:   textOrNull(in.Bucket),
		FilePath: textOrNull(in.FilePath),
		StoryID:  pgInt(in.StoryID),
	})
	if err != nil {
		return Media{}, writeErr(dbErr(err))
	}
	return toMedia(row), nil
}

// MediaObjectShared reports whether a library row other than mediaID, in any
// course, points at this storage object.
func MediaObjectShared(ctx context.Context, mediaID int, bucket, filePath string) (bool, error) {
	if err := ready(); err != nil {
		return false, err
	}
	return queries.WorksheetMediaObjectShared(ctx, db.WorksheetMediaObjectSharedParams{
		Bucket:   pgtype.Text{String: bucket, Valid: true},
		FilePath: pgtype.Text{String: filePath, Valid: true},
		MediaID:  int32(mediaID),
	})
}

// DeleteMedia removes a media entry.
func DeleteMedia(ctx context.Context, id int) error {
	if err := ready(); err != nil {
		return err
	}
	return queries.DeleteWorksheetMedia(ctx, int32(id))
}

// CreatePassage inserts a passage.
func CreatePassage(ctx context.Context, in Passage) (Passage, error) {
	if err := ready(); err != nil {
		return Passage{}, err
	}
	if err := validatePassage(in); err != nil {
		return Passage{}, err
	}
	if in.Numbering == "" {
		in.Numbering = NumberingDigit
	}
	row, err := queries.CreateWorksheetPassage(ctx, db.CreateWorksheetPassageParams{
		CourseID:         int32(in.CourseID),
		Name:             in.Name,
		StoryID:          pgInt(in.StoryID),
		LanguageCode:     in.LanguageCode,
		Numbering:        in.Numbering,
		ShowVowels:       in.ShowVowels,
		ShowCantillation: in.ShowCantillation,
		Lines:            jsonOrNull(in.Lines),
	})
	if err != nil {
		return Passage{}, writeErr(err)
	}
	return toPassage(row), nil
}

// GetPassage returns one passage.
func GetPassage(ctx context.Context, id int) (Passage, error) {
	if err := ready(); err != nil {
		return Passage{}, err
	}
	row, err := queries.GetWorksheetPassage(ctx, int32(id))
	if err != nil {
		return Passage{}, dbErr(err)
	}
	return toPassage(row), nil
}

// ListPassages returns a course's passages, ordered by name.
func ListPassages(ctx context.Context, courseID int) ([]Passage, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetPassagesByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	return passagesOf(rows), nil
}

// ListPassagesForWorksheet returns the passages referenced by a worksheet's live items.
func ListPassagesForWorksheet(ctx context.Context, worksheetID int) ([]Passage, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetPassagesForWorksheet(ctx, int32(worksheetID))
	if err != nil {
		return nil, err
	}
	return passagesOf(rows), nil
}

// UpdatePassage replaces the editable fields of a passage.
func UpdatePassage(ctx context.Context, in Passage) (Passage, error) {
	if err := ready(); err != nil {
		return Passage{}, err
	}
	if in.ID < 1 {
		return Passage{}, fmt.Errorf("%w: passage id is required", ErrInvalid)
	}
	if err := validatePassage(in); err != nil {
		return Passage{}, err
	}
	if in.Numbering == "" {
		in.Numbering = NumberingDigit
	}
	row, err := queries.UpdateWorksheetPassage(ctx, db.UpdateWorksheetPassageParams{
		PassageID:        int32(in.ID),
		Name:             in.Name,
		StoryID:          pgInt(in.StoryID),
		LanguageCode:     in.LanguageCode,
		Numbering:        in.Numbering,
		ShowVowels:       in.ShowVowels,
		ShowCantillation: in.ShowCantillation,
		Lines:            jsonOrNull(in.Lines),
	})
	if err != nil {
		return Passage{}, writeErr(dbErr(err))
	}
	return toPassage(row), nil
}

// DeletePassage removes a passage. Items that referenced it keep a null passage.
func DeletePassage(ctx context.Context, id int) error {
	if err := ready(); err != nil {
		return err
	}
	return queries.DeleteWorksheetPassage(ctx, int32(id))
}

func validatePassage(in Passage) error {
	if in.CourseID < 1 || in.Name == "" {
		return fmt.Errorf("%w: passage name and course are required", ErrInvalid)
	}
	if _, ok := languages[in.LanguageCode]; !ok {
		return fmt.Errorf("%w: language %q", ErrInvalid, in.LanguageCode)
	}
	if in.Numbering == "" {
		in.Numbering = NumberingDigit
	}
	if err := oneOf(numberingKinds, in.Numbering, "numbering"); err != nil {
		return err
	}
	return allowJSON(in.Lines, "passage lines")
}

func passagesOf(rows []db.WorksheetPassage) []Passage {
	out := make([]Passage, len(rows))
	for i, row := range rows {
		out[i] = toPassage(row)
	}
	return out
}

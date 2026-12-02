package worksheets

import (
	"context"
	"fmt"

	"glossias/src/pkg/generated/db"

	"glossias/schemas/worksheets"
)

// CreateItem appends an item, or inserts it at Position when that is set.
// Position 0 means "after the last sibling". A child must sit under a
// top-level group on the same worksheet.
func CreateItem(ctx context.Context, in Item) (Item, error) {
	if err := ready(); err != nil {
		return Item{}, err
	}
	if err := ValidateItem(in); err != nil {
		return Item{}, err
	}
	if err := checkParent(ctx, in.WorksheetID, 0, in.ParentID); err != nil {
		return Item{}, err
	}
	if in.Position == 0 {
		next, err := nextPosition(ctx, in.WorksheetID, in.ParentID)
		if err != nil {
			return Item{}, err
		}
		in.Position = next
	}
	if in.SchemaVersion == 0 {
		in.SchemaVersion, _ = registry.SchemaVersion(in.Type)
	}
	points, err := numeric(in.Points)
	if err != nil {
		return Item{}, err
	}
	row, err := queries.CreateWorksheetItem(ctx, db.CreateWorksheetItemParams{
		WorksheetID:   int32(in.WorksheetID),
		ParentID:      pgInt(in.ParentID),
		Position:      int32(in.Position),
		Type:          in.Type,
		SchemaVersion: int32(in.SchemaVersion),
		Points:        points,
		Grading:       in.Grading,
		PassageID:     pgInt(in.PassageID),
		Config:        string(in.Config),
		AnswerKey:     jsonOrNull(in.AnswerKey),
		GradedMarks:   copyStrings(in.GradedMarks),
		ReviewFlags:   nonNilStrings(in.ReviewFlags),
	})
	if err != nil {
		return Item{}, err
	}
	return toItem(row)
}

// GetItem returns an item, including one that has been soft-deleted.
func GetItem(ctx context.Context, id int) (Item, error) {
	if err := ready(); err != nil {
		return Item{}, err
	}
	row, err := queries.GetWorksheetItem(ctx, int32(id))
	if err != nil {
		return Item{}, dbErr(err)
	}
	return toItem(row)
}

// ListItems returns a worksheet's live items, parents before their children.
func ListItems(ctx context.Context, worksheetID int) ([]Item, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetItems(ctx, int32(worksheetID))
	if err != nil {
		return nil, err
	}
	out := make([]Item, len(rows))
	for i, row := range rows {
		item, err := toItem(row)
		if err != nil {
			return nil, err
		}
		out[i] = item
	}
	return out, nil
}

// UpdateItem saves an item in place. Its id and worksheet stay put, so answers
// already attached to it remain attached.
func UpdateItem(ctx context.Context, in Item) (Item, error) {
	if err := ready(); err != nil {
		return Item{}, err
	}
	existing, err := GetItem(ctx, in.ID)
	if err != nil {
		return Item{}, err
	}
	if existing.DeletedAt != nil {
		return Item{}, ErrNotFound
	}
	if in.WorksheetID != 0 && in.WorksheetID != existing.WorksheetID {
		return Item{}, fmt.Errorf("%w: an item cannot move worksheets", ErrInvalid)
	}
	in.WorksheetID = existing.WorksheetID
	if err := ValidateItem(in); err != nil {
		return Item{}, err
	}
	if err := checkParent(ctx, in.WorksheetID, in.ID, in.ParentID); err != nil {
		return Item{}, err
	}
	if existing.Type == TypeGroup && in.Type != TypeGroup {
		items, err := ListItems(ctx, existing.WorksheetID)
		if err != nil {
			return Item{}, err
		}
		for _, item := range items {
			if item.ParentID != nil && *item.ParentID == existing.ID {
				return Item{}, fmt.Errorf("%w: a group with children stays a group", ErrInvalid)
			}
		}
	}
	if in.SchemaVersion == 0 {
		in.SchemaVersion, _ = registry.SchemaVersion(in.Type)
	}
	points, err := numeric(in.Points)
	if err != nil {
		return Item{}, err
	}
	row, err := queries.UpdateWorksheetItem(ctx, db.UpdateWorksheetItemParams{
		ItemID:        int32(in.ID),
		ParentID:      pgInt(in.ParentID),
		Position:      int32(in.Position),
		Type:          in.Type,
		SchemaVersion: int32(in.SchemaVersion),
		Points:        points,
		Grading:       in.Grading,
		PassageID:     pgInt(in.PassageID),
		Config:        string(in.Config),
		AnswerKey:     jsonOrNull(in.AnswerKey),
		GradedMarks:   copyStrings(in.GradedMarks),
		ReviewFlags:   nonNilStrings(in.ReviewFlags),
	})
	if err != nil {
		return Item{}, dbErr(err)
	}
	return toItem(row)
}

// SoftDeleteItem hides an item without detaching the answers students already wrote.
func SoftDeleteItem(ctx context.Context, id int) error {
	if err := ready(); err != nil {
		return err
	}
	n, err := queries.SoftDeleteWorksheetItem(ctx, int32(id))
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func checkParent(ctx context.Context, worksheetID, itemID int, parentID *int) error {
	if parentID == nil {
		return nil
	}
	if itemID != 0 && *parentID == itemID {
		return fmt.Errorf("%w: an item cannot contain itself", ErrInvalid)
	}
	parent, err := GetItem(ctx, *parentID)
	if err != nil {
		return err
	}
	if parent.DeletedAt != nil || parent.WorksheetID != worksheetID || parent.Type != TypeGroup || parent.ParentID != nil {
		return fmt.Errorf("%w: parent must be a top-level group on this worksheet", ErrInvalid)
	}
	return nil
}

func nextPosition(ctx context.Context, worksheetID int, parentID *int) (int, error) {
	n, err := queries.MaxWorksheetItemPosition(ctx, db.MaxWorksheetItemPositionParams{
		WorksheetID: int32(worksheetID),
		ParentID:    pgInt(parentID),
	})
	if err != nil {
		return 0, err
	}
	return int(n) + 1, nil
}

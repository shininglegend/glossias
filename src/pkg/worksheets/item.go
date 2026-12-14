package worksheets

import (
	"context"
	"fmt"
	"slices"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"

	"glossias/schemas/worksheets"

	"github.com/jackc/pgx/v5/pgtype"
)

// CreateItem appends an item, or inserts it at Position when that is positive.
// Position 0 means "after the last sibling". Siblings are not shifted; a
// position that is already taken fails the unique index. Reordering is left
// to the editor. WorksheetVersion must be the version the caller read.
func CreateItem(ctx context.Context, in Item) (Item, error) {
	if err := ready(); err != nil {
		return Item{}, err
	}
	if err := ValidateItem(in); err != nil {
		return Item{}, err
	}
	if in.SchemaVersion == 0 {
		in.SchemaVersion, _ = registry.SchemaVersion(in.Type)
	}
	var created Item
	err := models.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := bumpVersion(txCtx, in.WorksheetID, in.WorksheetVersion); err != nil {
			return err
		}
		sheet, err := GetWorksheet(txCtx, in.WorksheetID)
		if err != nil {
			return err
		}
		if err := marksForLanguage(sheet.LanguageCode, in.GradedMarks); err != nil {
			return err
		}
		if err := checkPassage(txCtx, sheet.CourseID, in.PassageID); err != nil {
			return err
		}
		if err := checkNesting(txCtx, in.WorksheetID, 0, in.Type, in.ParentID); err != nil {
			return err
		}
		if in.Position == 0 {
			next, err := nextPosition(txCtx, in.WorksheetID, in.ParentID)
			if err != nil {
				return err
			}
			in.Position = next
		}
		points, err := numeric(in.Points)
		if err != nil {
			return err
		}
		row, err := queries.CreateWorksheetItem(txCtx, db.CreateWorksheetItemParams{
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
			GradedMarks:   slices.Clone(in.GradedMarks),
			ReviewFlags:   nonNilStrings(in.ReviewFlags),
		})
		if err != nil {
			return err
		}
		created, err = toItem(row)
		return err
	})
	if err != nil {
		return Item{}, err
	}
	return created, nil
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
// already attached to it remain attached. Position 0 keeps the current
// position. The item's type cannot change once it has answers, and a changed
// answer key drops cached AI verdicts for the item.
func UpdateItem(ctx context.Context, in Item) (Item, error) {
	if err := ready(); err != nil {
		return Item{}, err
	}
	if err := ValidateItem(in); err != nil {
		return Item{}, err
	}
	if in.SchemaVersion == 0 {
		in.SchemaVersion, _ = registry.SchemaVersion(in.Type)
	}
	var saved Item
	var jobs []aiJob
	err := models.WithTransaction(ctx, func(txCtx context.Context) error {
		existing, err := GetItem(txCtx, in.ID)
		if err != nil {
			return err
		}
		if existing.DeletedAt != nil {
			return ErrNotFound
		}
		if in.WorksheetID != 0 && in.WorksheetID != existing.WorksheetID {
			return fmt.Errorf("%w: an item cannot move worksheets", ErrInvalid)
		}
		in.WorksheetID = existing.WorksheetID
		if err := bumpVersion(txCtx, existing.WorksheetID, in.WorksheetVersion); err != nil {
			return err
		}
		sheet, err := GetWorksheet(txCtx, existing.WorksheetID)
		if err != nil {
			return err
		}
		if err := marksForLanguage(sheet.LanguageCode, in.GradedMarks); err != nil {
			return err
		}
		if err := checkPassage(txCtx, sheet.CourseID, in.PassageID); err != nil {
			return err
		}
		if existing.Type != in.Type {
			has, err := queries.ItemHasResponses(txCtx, int32(in.ID))
			if err != nil {
				return err
			}
			if has {
				return ErrItemHasAnswers
			}
		}
		if existing.Type == TypeGroup && in.Type != TypeGroup {
			n, err := queries.CountLiveChildren(txCtx, pgtype.Int4{Int32: int32(existing.ID), Valid: true})
			if err != nil {
				return err
			}
			if n > 0 {
				return fmt.Errorf("%w: a group with children stays a group", ErrInvalid)
			}
		}
		if err := checkNesting(txCtx, in.WorksheetID, in.ID, in.Type, in.ParentID); err != nil {
			return err
		}
		if in.Position == 0 {
			in.Position = existing.Position
		}
		if !sameJSON(existing.AnswerKey, in.AnswerKey) {
			if err := queries.DeleteWorksheetAIVerdictsByItem(txCtx, int32(in.ID)); err != nil {
				return err
			}
		}
		points, err := numeric(in.Points)
		if err != nil {
			return err
		}
		row, err := queries.UpdateWorksheetItem(txCtx, db.UpdateWorksheetItemParams{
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
			GradedMarks:   slices.Clone(in.GradedMarks),
			ReviewFlags:   nonNilStrings(in.ReviewFlags),
		})
		if err != nil {
			return dbErr(err)
		}
		saved, err = toItem(row)
		if err != nil {
			return err
		}
		if gradingChanged(existing, saved) {
			// The new key and settings are already stored in this
			// transaction. A refusal rolls the save back, so points and the
			// item stay in step.
			_, jobs, err = regradeItem(txCtx, saved, sheet, in.ConfirmPointLoss, nil, "", true)
			if err != nil {
				return err
			}
		}
		if roundCents(existing.Points) != roundCents(saved.Points) {
			// The worksheet total moved for everyone, not only for the
			// students whose answer was re-graded.
			return refreshWorksheetScores(txCtx, saved.WorksheetID)
		}
		return err
	})
	if err != nil {
		return Item{}, err
	}
	if svc := currentAIGrading(); svc != nil && len(jobs) > 0 {
		svc.Enqueue(jobs)
	}
	return saved, nil
}

// SoftDeleteItem hides an item on worksheetID and, when it is a group, its
// children, without detaching the answers students already wrote. An item on
// another worksheet is ErrNotFound. Every gradebook row on the worksheet is
// recomputed, since the item no longer counts toward the total.
func SoftDeleteItem(ctx context.Context, worksheetID, id, version int) error {
	if err := ready(); err != nil {
		return err
	}
	return models.WithTransaction(ctx, func(txCtx context.Context) error {
		item, err := GetItem(txCtx, id)
		if err != nil {
			return err
		}
		if item.DeletedAt != nil || item.WorksheetID != worksheetID {
			return ErrNotFound
		}
		if err := bumpVersion(txCtx, worksheetID, version); err != nil {
			return err
		}
		n, err := queries.SoftDeleteWorksheetItem(txCtx, db.SoftDeleteWorksheetItemParams{
			ItemID: int32(id), WorksheetID: int32(worksheetID),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return refreshWorksheetScores(txCtx, worksheetID)
	})
}

// refreshWorksheetScores recomputes every gradebook row on a worksheet.
func refreshWorksheetScores(ctx context.Context, worksheetID int) error {
	users, err := queries.ListWorksheetScoreUsers(ctx, int32(worksheetID))
	if err != nil || len(users) == 0 {
		return err
	}
	return refreshScores(ctx, worksheetID, users)
}

// gradingChanged reports whether a saved item grades differently: anything
// grading.Grade reads, or the points it awards.
func gradingChanged(before, after Item) bool {
	return before.Type != after.Type ||
		before.Grading != after.Grading ||
		roundCents(before.Points) != roundCents(after.Points) ||
		!slices.Equal(before.GradedMarks, after.GradedMarks) ||
		!sameJSON(before.AnswerKey, after.AnswerKey) ||
		!sameJSON(before.Config, after.Config)
}

func bumpVersion(ctx context.Context, worksheetID, version int) error {
	if version < 1 {
		return fmt.Errorf("%w: worksheet version is required", ErrInvalid)
	}
	n, err := queries.BumpWorksheetVersion(ctx, db.BumpWorksheetVersionParams{
		WorksheetID: int32(worksheetID),
		Version:     int32(version),
	})
	if err != nil {
		return err
	}
	if n == 0 {
		if _, getErr := queries.GetWorksheet(ctx, int32(worksheetID)); getErr != nil {
			return dbErr(getErr)
		}
		return ErrConflict
	}
	return nil
}

func checkPassage(ctx context.Context, courseID int, passageID *int) error {
	if passageID == nil {
		return nil
	}
	passage, err := GetPassage(ctx, *passageID)
	if err != nil {
		return err
	}
	if passage.CourseID != courseID {
		return fmt.Errorf("%w: passage is from another course", ErrInvalid)
	}
	return nil
}

func checkNesting(ctx context.Context, worksheetID, itemID int, itemType string, parentID *int) error {
	if (itemType == TypeGroup || itemType == TypeSection) && parentID != nil {
		return fmt.Errorf("%w: a %s cannot be nested", ErrInvalid, itemType)
	}
	if itemID != 0 && parentID != nil {
		n, err := queries.CountLiveChildren(ctx, pgtype.Int4{Int32: int32(itemID), Valid: true})
		if err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: an item with children cannot be nested", ErrInvalid)
		}
	}
	return checkParent(ctx, worksheetID, itemID, parentID)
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

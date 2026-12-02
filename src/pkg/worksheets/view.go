package worksheets

import (
	"context"
	"errors"

	"glossias/src/pkg/generated/db"
)

// LoadForStudent reads a published worksheet, its live items, the passages
// those items use, and one student's answers. Drafts are ErrNotFound. Answer
// keys are attached only for items this student has checked, or for every
// item once the worksheet score is submitted or graded. It does not apply
// the paywall or the open/due window.
func LoadForStudent(ctx context.Context, worksheetID int, userID string) (SheetView, error) {
	sheet, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return SheetView{}, err
	}
	if sheet.Status != StatusPublished {
		return SheetView{}, ErrNotFound
	}
	rows, err := queries.ListWorksheetItemsForStudent(ctx, int32(worksheetID))
	if err != nil {
		return SheetView{}, err
	}
	items := make([]StudentItem, len(rows))
	for i, row := range rows {
		item, err := toStudentItem(row)
		if err != nil {
			return SheetView{}, err
		}
		items[i] = item
	}
	passages, err := ListPassagesForWorksheet(ctx, worksheetID)
	if err != nil {
		return SheetView{}, err
	}
	responses, err := ListResponses(ctx, worksheetID, userID)
	if err != nil {
		return SheetView{}, err
	}
	if err := attachReleasedKeys(ctx, worksheetID, userID, items, responses); err != nil {
		return SheetView{}, err
	}
	return SheetView{
		Worksheet: sheet,
		Items:     items,
		Passages:  passages,
		Responses: responses,
	}, nil
}

func attachReleasedKeys(ctx context.Context, worksheetID int, userID string, items []StudentItem, responses []Response) error {
	released := map[int]struct{}{}
	score, err := GetScore(ctx, userID, worksheetID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if err == nil && (score.Status == "submitted" || score.Status == "graded") {
		for _, item := range items {
			released[item.ID] = struct{}{}
		}
	}
	for _, response := range responses {
		if response.State != "saved" {
			released[response.ItemID] = struct{}{}
		}
	}
	if len(released) == 0 {
		return nil
	}
	ids := make([]int32, 0, len(released))
	for id := range released {
		ids = append(ids, int32(id))
	}
	keys, err := queries.ListWorksheetItemAnswerKeys(ctx, db.ListWorksheetItemAnswerKeysParams{
		WorksheetID: int32(worksheetID),
		ItemIds:     ids,
	})
	if err != nil {
		return err
	}
	byID := map[int][]byte{}
	for _, key := range keys {
		byID[int(key.ItemID)] = key.AnswerKey
	}
	for i := range items {
		if _, ok := released[items[i].ID]; !ok {
			continue
		}
		items[i].AnswerKey = rawMessage(byID[items[i].ID])
	}
	return nil
}

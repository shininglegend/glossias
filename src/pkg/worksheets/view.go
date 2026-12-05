package worksheets

import (
	"context"
	"errors"

	"glossias/src/pkg/generated/db"
)

// LoadForStudent reads a published worksheet, its live items, the passages
// those items use, and one student's answers. Drafts are ErrNotFound. Answer
// keys are attached only where releasedKey allows: items this student has
// finished checking, or every item once the worksheet is submitted. It does
// not apply course access, the paywall or the open/due window; the student
// API (OpenForStudent) does.
func LoadForStudent(ctx context.Context, worksheetID int, userID string) (SheetView, error) {
	sheet, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return SheetView{}, err
	}
	view, _, err := loadSheetView(ctx, sheet, userID)
	return view, err
}

// loadSheetView is LoadForStudent for a worksheet row already in hand. It
// also returns the student's score row, nil when they have not started.
func loadSheetView(ctx context.Context, sheet Worksheet, userID string) (SheetView, *Score, error) {
	if sheet.Status != StatusPublished {
		return SheetView{}, nil, ErrNotFound
	}
	rows, err := queries.ListWorksheetItemsForStudent(ctx, int32(sheet.ID))
	if err != nil {
		return SheetView{}, nil, err
	}
	items := make([]StudentItem, len(rows))
	for i, row := range rows {
		item, err := toStudentItem(row)
		if err != nil {
			return SheetView{}, nil, err
		}
		items[i] = item
	}
	passages, err := ListPassagesForWorksheet(ctx, sheet.ID)
	if err != nil {
		return SheetView{}, nil, err
	}
	responses, err := ListResponses(ctx, sheet.ID, userID)
	if err != nil {
		return SheetView{}, nil, err
	}
	var score *Score
	got, err := GetScore(ctx, userID, sheet.ID)
	switch {
	case err == nil:
		score = &got
	case !errors.Is(err, ErrNotFound):
		return SheetView{}, nil, err
	}
	settings := ParseSettings(sheet.Settings)
	if err := attachReleasedKeys(ctx, sheet.ID, items, responses, score, settings.ChecksPerItem); err != nil {
		return SheetView{}, nil, err
	}
	charts, err := studentCharts(ctx, sheet.CourseID, userID, items, responses, score, settings.ChecksPerItem)
	if err != nil {
		return SheetView{}, nil, err
	}
	return SheetView{
		Worksheet: sheet,
		Items:     items,
		Passages:  passages,
		Responses: responses,
		Charts:    charts,
	}, score, nil
}

// submitted reports whether a score row marks the worksheet as handed in.
func submitted(score *Score) bool {
	return score != nil && (score.Status == ScoreSubmitted || score.Status == ScoreGraded)
}

// releasedKey reports whether a student may see an item's key: after the
// worksheet is submitted, once the answer is correct, or once its checks are
// used up. A wrong, partly right, or still-pending answer with checks left
// keeps its key hidden: a pending answer can still come back incorrect from
// the AI or the teacher and reopen, and the student must not have read the
// key before retrying.
func releasedKey(r Response, maxChecks int) bool {
	switch r.State {
	case StateCorrect:
		return true
	case StateIncorrect, StatePartial, StatePendingAI, StatePendingTeacher:
		return r.ChecksUsed >= maxChecks
	default:
		return false
	}
}

func attachReleasedKeys(ctx context.Context, worksheetID int, items []StudentItem, responses []Response, score *Score, maxChecks int) error {
	released := map[int]struct{}{}
	if submitted(score) {
		for _, item := range items {
			released[item.ID] = struct{}{}
		}
	}
	for _, response := range responses {
		if releasedKey(response, maxChecks) {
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

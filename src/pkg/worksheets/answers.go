package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

// SaveResponse autosaves one student's answer. It writes the value only, and
// only while the row is still in the saved state. A checked answer returns
// ErrLocked so a save cannot reset checks_used or the verdict.
func SaveResponse(ctx context.Context, in Response) (Response, error) {
	if err := ready(); err != nil {
		return Response{}, err
	}
	if in.State != "" && in.State != "saved" {
		return Response{}, fmt.Errorf("%w: autosave cannot set state %q", ErrInvalid, in.State)
	}
	if err := requireJSON(in.Value, "response value"); err != nil {
		return Response{}, err
	}
	if err := livePublishedItem(ctx, in.WorksheetID, in.ItemID, in.UserID); err != nil {
		return Response{}, err
	}
	row, err := queries.UpsertWorksheetResponse(ctx, db.UpsertWorksheetResponseParams{
		UserID:      in.UserID,
		ItemID:      int32(in.ItemID),
		PartKey:     in.PartKey,
		WorksheetID: int32(in.WorksheetID),
		Value:       string(in.Value),
	})
	if err != nil {
		if errors.Is(dbErr(err), ErrNotFound) {
			return Response{}, ErrLocked
		}
		return Response{}, err
	}
	return toResponse(row)
}

// ResponseSave is one part of an autosave batch.
type ResponseSave struct {
	ItemID  int
	PartKey string
	Value   json.RawMessage
}

// SaveResponses autosaves many parts in one statement. ErrLocked means at
// least one part was checked, deleted, or not on this worksheet; the parts
// that were still saved are already written.
func SaveResponses(ctx context.Context, userID string, worksheetID int, parts []ResponseSave) ([]Response, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	if len(parts) == 0 {
		return nil, nil
	}
	if err := publishedSheet(ctx, worksheetID); err != nil {
		return nil, err
	}
	itemIDs := make([]int32, len(parts))
	partKeys := make([]string, len(parts))
	values := make([]string, len(parts))
	for i, part := range parts {
		if part.ItemID < 1 || userID == "" {
			return nil, fmt.Errorf("%w: response user and item are required", ErrInvalid)
		}
		if err := requireJSON(part.Value, "response value"); err != nil {
			return nil, err
		}
		itemIDs[i] = int32(part.ItemID)
		partKeys[i] = part.PartKey
		values[i] = string(part.Value)
	}
	rows, err := queries.UpsertWorksheetResponses(ctx, db.UpsertWorksheetResponsesParams{
		UserID:      userID,
		WorksheetID: int32(worksheetID),
		ItemIds:     itemIDs,
		PartKeys:    partKeys,
		Values:      values,
	})
	if err != nil {
		return nil, err
	}
	out, err := responsesOf(rows)
	if err != nil {
		return nil, err
	}
	if len(out) != len(parts) {
		return out, ErrLocked
	}
	return out, nil
}

// CheckResponse records one check. checks_used increases by one when it is
// still below maxChecks. ErrLocked means the answer was never saved or the
// check budget is spent.
func CheckResponse(ctx context.Context, in Response, maxChecks int) (Response, error) {
	if err := ready(); err != nil {
		return Response{}, err
	}
	if err := oneOf(responseStates, in.State, "response state"); err != nil {
		return Response{}, err
	}
	if in.State == "saved" {
		return Response{}, fmt.Errorf("%w: a check cannot leave the answer saved", ErrInvalid)
	}
	if in.VerdictSource != "" {
		if err := oneOf(verdictSources, in.VerdictSource, "verdict source"); err != nil {
			return Response{}, err
		}
	}
	if maxChecks < 1 {
		return Response{}, fmt.Errorf("%w: checks", ErrInvalid)
	}
	if err := livePublishedItem(ctx, in.WorksheetID, in.ItemID, in.UserID); err != nil {
		return Response{}, err
	}
	points, err := numericPtr(in.PointsAwarded)
	if err != nil {
		return Response{}, err
	}
	row, err := queries.CheckWorksheetResponse(ctx, db.CheckWorksheetResponseParams{
		State:         in.State,
		VerdictSource: textOrNull(in.VerdictSource),
		AiConfidence:  pgFloat4(in.AIConfidence),
		Feedback:      textOrNull(in.Feedback),
		PointsAwarded: points,
		GradedAt:      pgTime(in.GradedAt),
		UserID:        in.UserID,
		ItemID:        int32(in.ItemID),
		PartKey:       in.PartKey,
		MaxChecks:     int32(maxChecks),
	})
	if err != nil {
		if !errors.Is(dbErr(err), ErrNotFound) {
			return Response{}, err
		}
		if _, getErr := queries.GetWorksheetResponse(ctx, db.GetWorksheetResponseParams{
			UserID:  in.UserID,
			ItemID:  int32(in.ItemID),
			PartKey: in.PartKey,
		}); getErr != nil {
			return Response{}, dbErr(getErr)
		}
		return Response{}, ErrLocked
	}
	return toResponse(row)
}

// ResponseCheck is one part of a check batch. Every part shares maxChecks.
type ResponseCheck struct {
	ItemID        int
	PartKey       string
	State         string
	VerdictSource string
	AIConfidence  *float64
	Feedback      string
	PointsAwarded *float64
}

// CheckResponses grades many parts in one statement, incrementing checks_used
// where it is still under maxChecks. ErrLocked means at least one part was
// skipped; the parts that were checked are already written.
func CheckResponses(ctx context.Context, userID string, worksheetID, maxChecks int, parts []ResponseCheck) ([]Response, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	if len(parts) == 0 {
		return nil, nil
	}
	if maxChecks < 1 {
		return nil, fmt.Errorf("%w: checks", ErrInvalid)
	}
	if err := publishedSheet(ctx, worksheetID); err != nil {
		return nil, err
	}
	return checkResponses(ctx, userID, worksheetID, maxChecks, parts)
}

// checkResponses is CheckResponses for callers that already know the
// worksheet is published, such as the student session, saving a query.
func checkResponses(ctx context.Context, userID string, worksheetID, maxChecks int, parts []ResponseCheck) ([]Response, error) {
	n := len(parts)
	itemIDs := make([]int32, n)
	partKeys := make([]string, n)
	states := make([]string, n)
	sources := make([]string, n)
	confidences := make([]string, n)
	feedbacks := make([]string, n)
	points := make([]string, n)
	for i, part := range parts {
		if err := oneOf(responseStates, part.State, "response state"); err != nil {
			return nil, err
		}
		if part.State == "saved" {
			return nil, fmt.Errorf("%w: a check cannot leave the answer saved", ErrInvalid)
		}
		if part.VerdictSource != "" {
			if err := oneOf(verdictSources, part.VerdictSource, "verdict source"); err != nil {
				return nil, err
			}
		}
		itemIDs[i] = int32(part.ItemID)
		partKeys[i] = part.PartKey
		states[i] = part.State
		sources[i] = part.VerdictSource
		feedbacks[i] = part.Feedback
		if part.AIConfidence != nil {
			confidences[i] = strconv.FormatFloat(*part.AIConfidence, 'f', -1, 64)
		}
		if part.PointsAwarded != nil {
			points[i] = strconv.FormatFloat(*part.PointsAwarded, 'f', -1, 64)
		}
	}
	rows, err := queries.CheckWorksheetResponses(ctx, db.CheckWorksheetResponsesParams{
		UserID:         userID,
		WorksheetID:    int32(worksheetID),
		MaxChecks:      int32(maxChecks),
		ItemIds:        itemIDs,
		PartKeys:       partKeys,
		States:         states,
		VerdictSources: sources,
		AiConfidences:  confidences,
		Feedbacks:      feedbacks,
		Points:         points,
	})
	if err != nil {
		return nil, err
	}
	out, err := responsesOf(rows)
	if err != nil {
		return nil, err
	}
	if len(out) != len(parts) {
		return out, ErrLocked
	}
	return out, nil
}

func livePublishedItem(ctx context.Context, worksheetID, itemID int, userID string) error {
	if userID == "" || itemID < 1 || worksheetID < 1 {
		return fmt.Errorf("%w: response user, item, and worksheet are required", ErrInvalid)
	}
	item, err := GetItem(ctx, itemID)
	if err != nil {
		return err
	}
	if item.DeletedAt != nil {
		return ErrNotFound
	}
	if item.WorksheetID != worksheetID {
		return fmt.Errorf("%w: item is on another worksheet", ErrInvalid)
	}
	return publishedSheet(ctx, worksheetID)
}

func publishedSheet(ctx context.Context, worksheetID int) error {
	sheet, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return err
	}
	if sheet.Status != StatusPublished {
		return ErrNotFound
	}
	return nil
}

// GetResponse returns one answer part.
func GetResponse(ctx context.Context, userID string, itemID int, partKey string) (Response, error) {
	if err := ready(); err != nil {
		return Response{}, err
	}
	row, err := queries.GetWorksheetResponse(ctx, db.GetWorksheetResponseParams{
		UserID:  userID,
		ItemID:  int32(itemID),
		PartKey: partKey,
	})
	if err != nil {
		return Response{}, dbErr(err)
	}
	return toResponse(row)
}

// ListResponses returns one student's answers on a worksheet.
func ListResponses(ctx context.Context, worksheetID int, userID string) ([]Response, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetResponsesForUser(ctx, db.ListWorksheetResponsesForUserParams{
		WorksheetID: int32(worksheetID),
		UserID:      userID,
	})
	if err != nil {
		return nil, err
	}
	return responsesOf(rows)
}

// ListPendingReviewByItem returns answers waiting on the teacher for one item.
func ListPendingReviewByItem(ctx context.Context, itemID int) ([]Response, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListPendingTeacherResponsesByItem(ctx, int32(itemID))
	if err != nil {
		return nil, err
	}
	return responsesOf(rows)
}

// ListPendingReviewByWorksheet returns answers waiting on the teacher for one worksheet.
func ListPendingReviewByWorksheet(ctx context.Context, worksheetID int) ([]Response, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListPendingTeacherResponsesByWorksheet(ctx, int32(worksheetID))
	if err != nil {
		return nil, err
	}
	return responsesOf(rows)
}

func responsesOf(rows []db.WorksheetResponse) ([]Response, error) {
	out := make([]Response, len(rows))
	for i, row := range rows {
		response, err := toResponse(row)
		if err != nil {
			return nil, err
		}
		out[i] = response
	}
	return out, nil
}

// SaveChartCell upserts one paradigm cell for a student.
func SaveChartCell(ctx context.Context, in ChartCell) (ChartCell, error) {
	if err := ready(); err != nil {
		return ChartCell{}, err
	}
	if in.UserID == "" || in.ChartID < 1 || in.RowKey == "" || in.ColKey == "" {
		return ChartCell{}, fmt.Errorf("%w: chart cell is missing a key", ErrInvalid)
	}
	row, err := queries.UpsertWorksheetChartCell(ctx, db.UpsertWorksheetChartCellParams{
		UserID:  in.UserID,
		ChartID: int32(in.ChartID),
		RowKey:  in.RowKey,
		ColKey:  in.ColKey,
		Value:   in.Value,
		Correct: pgBool(in.Correct),
	})
	if err != nil {
		return ChartCell{}, err
	}
	return toChartCell(row), nil
}

// ChartCellSave is one cell in a batch upsert.
type ChartCellSave struct {
	RowKey  string
	ColKey  string
	Value   string
	Correct *bool
}

// SaveChartCells upserts many cells of one chart in one statement.
func SaveChartCells(ctx context.Context, userID string, chartID int, cells []ChartCellSave) ([]ChartCell, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	if len(cells) == 0 {
		return nil, nil
	}
	if userID == "" || chartID < 1 {
		return nil, fmt.Errorf("%w: chart cell is missing a key", ErrInvalid)
	}
	rowKeys := make([]string, len(cells))
	colKeys := make([]string, len(cells))
	values := make([]string, len(cells))
	corrects := make([]string, len(cells))
	for i, cell := range cells {
		if cell.RowKey == "" || cell.ColKey == "" {
			return nil, fmt.Errorf("%w: chart cell is missing a key", ErrInvalid)
		}
		rowKeys[i] = cell.RowKey
		colKeys[i] = cell.ColKey
		values[i] = cell.Value
		switch {
		case cell.Correct == nil:
		case *cell.Correct:
			corrects[i] = "true"
		default:
			corrects[i] = "false"
		}
	}
	rows, err := queries.UpsertWorksheetChartCells(ctx, db.UpsertWorksheetChartCellsParams{
		UserID:   userID,
		ChartID:  int32(chartID),
		RowKeys:  rowKeys,
		ColKeys:  colKeys,
		Values:   values,
		Corrects: corrects,
	})
	if err != nil {
		return nil, err
	}
	out := make([]ChartCell, len(rows))
	for i, row := range rows {
		out[i] = toChartCell(row)
	}
	return out, nil
}

// ListChartCells returns a student's cells for one chart.
func ListChartCells(ctx context.Context, userID string, chartID int) ([]ChartCell, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetChartCells(ctx, db.ListWorksheetChartCellsParams{
		UserID:  userID,
		ChartID: int32(chartID),
	})
	if err != nil {
		return nil, err
	}
	out := make([]ChartCell, len(rows))
	for i, row := range rows {
		out[i] = toChartCell(row)
	}
	return out, nil
}

// RecordEvent appends an audit row.
func RecordEvent(ctx context.Context, in Event) (Event, error) {
	if err := ready(); err != nil {
		return Event{}, err
	}
	if in.UserID == "" || in.WorksheetID < 1 {
		return Event{}, fmt.Errorf("%w: event user and worksheet are required", ErrInvalid)
	}
	if err := oneOf(eventNames, in.Name, "event"); err != nil {
		return Event{}, err
	}
	if err := allowJSON(in.Value, "event value"); err != nil {
		return Event{}, err
	}
	row, err := queries.CreateWorksheetEvent(ctx, db.CreateWorksheetEventParams{
		UserID:      in.UserID,
		WorksheetID: int32(in.WorksheetID),
		ItemID:      pgInt(in.ItemID),
		PartKey:     textOrNull(in.PartKey),
		Event:       in.Name,
		ActorID:     textOrNull(in.ActorID),
		Value:       jsonOrNull(in.Value),
	})
	if err != nil {
		return Event{}, err
	}
	return toEvent(row), nil
}

// ListEvents returns audit rows for a worksheet, newest first. n <= 0 means 100.
func ListEvents(ctx context.Context, worksheetID, n int) ([]Event, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetEvents(ctx, db.ListWorksheetEventsParams{
		WorksheetID: int32(worksheetID),
		Limit:       listLimit(n),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Event, len(rows))
	for i, row := range rows {
		out[i] = toEvent(row)
	}
	return out, nil
}

// SaveScore replaces the gradebook row. It locks the row first, but it writes
// the totals it was given, so a caller that adds up answers must do that
// inside UpdateScore, after the lock, or a concurrent grade can be lost.
func SaveScore(ctx context.Context, in Score) (Score, error) {
	return UpdateScore(ctx, in.UserID, in.WorksheetID, func(Score) (Score, error) {
		return in, nil
	})
}

// UpdateScore locks the gradebook row, then stores whatever fn returns.
// Check, submit, and grade compute their new totals inside fn so two of them
// cannot each write a sum that missed the other's update.
func UpdateScore(ctx context.Context, userID string, worksheetID int, fn func(Score) (Score, error)) (Score, error) {
	return UpdateScoreTx(ctx, userID, worksheetID, func(_ context.Context, current Score) (Score, error) {
		return fn(current)
	})
}

// UpdateScoreTx is UpdateScore for callers that read inside the lock: fn
// receives the transaction's context and must use it for every query, or
// the read runs outside the transaction (AGENTS.md, withTransaction).
func UpdateScoreTx(ctx context.Context, userID string, worksheetID int, fn func(txCtx context.Context, current Score) (Score, error)) (Score, error) {
	if err := ready(); err != nil {
		return Score{}, err
	}
	if userID == "" || worksheetID < 1 {
		return Score{}, fmt.Errorf("%w: score user and worksheet are required", ErrInvalid)
	}
	var saved Score
	err := models.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := queries.EnsureWorksheetScore(txCtx, db.EnsureWorksheetScoreParams{
			UserID:      userID,
			WorksheetID: int32(worksheetID),
		}); err != nil {
			return err
		}
		row, err := queries.GetWorksheetScoreForUpdate(txCtx, db.GetWorksheetScoreForUpdateParams{
			UserID:      userID,
			WorksheetID: int32(worksheetID),
		})
		if err != nil {
			return err
		}
		current, err := toScore(row)
		if err != nil {
			return err
		}
		next, err := fn(txCtx, current)
		if err != nil {
			return err
		}
		next.UserID = userID
		next.WorksheetID = worksheetID
		saved, err = writeScore(txCtx, next)
		return err
	})
	if err != nil {
		return Score{}, err
	}
	return saved, nil
}

func writeScore(ctx context.Context, in Score) (Score, error) {
	if err := oneOf(scoreStatuses, in.Status, "score status"); err != nil {
		return Score{}, err
	}
	if in.Points < 0 || in.MaxPoints < 0 || in.PendingCount < 0 || in.Points > in.MaxPoints {
		return Score{}, fmt.Errorf("%w: score totals", ErrInvalid)
	}
	points, err := numeric(in.Points)
	if err != nil {
		return Score{}, err
	}
	maxPoints, err := numeric(in.MaxPoints)
	if err != nil {
		return Score{}, err
	}
	row, err := queries.UpsertWorksheetScore(ctx, db.UpsertWorksheetScoreParams{
		UserID:       in.UserID,
		WorksheetID:  int32(in.WorksheetID),
		Status:       in.Status,
		Points:       points,
		MaxPoints:    maxPoints,
		PendingCount: int32(in.PendingCount),
		SubmittedAt:  pgTime(in.SubmittedAt),
	})
	if err != nil {
		return Score{}, err
	}
	return toScore(row)
}

// GetScore returns one gradebook cell.
func GetScore(ctx context.Context, userID string, worksheetID int) (Score, error) {
	if err := ready(); err != nil {
		return Score{}, err
	}
	row, err := queries.GetWorksheetScore(ctx, db.GetWorksheetScoreParams{
		UserID:      userID,
		WorksheetID: int32(worksheetID),
	})
	if err != nil {
		return Score{}, dbErr(err)
	}
	return toScore(row)
}

// ListScoresByWorksheet returns every student's score for one worksheet.
func ListScoresByWorksheet(ctx context.Context, worksheetID int) ([]Score, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetScoresByWorksheet(ctx, int32(worksheetID))
	if err != nil {
		return nil, err
	}
	out := make([]Score, len(rows))
	for i, row := range rows {
		score, err := toScore(row)
		if err != nil {
			return nil, err
		}
		out[i] = score
	}
	return out, nil
}

// ListScoresByCourse returns the gradebook for a course, ordered by worksheet then student.
func ListScoresByCourse(ctx context.Context, courseID int) ([]Score, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetScoresByCourse(ctx, int32(courseID))
	if err != nil {
		return nil, err
	}
	out := make([]Score, len(rows))
	for i, row := range rows {
		score, err := toCourseScore(row)
		if err != nil {
			return nil, err
		}
		out[i] = score
	}
	return out, nil
}

// GetAIVerdict returns a cached verdict for a normalized answer.
func GetAIVerdict(ctx context.Context, itemID int, partKey, normalized string) (AIVerdict, error) {
	if err := ready(); err != nil {
		return AIVerdict{}, err
	}
	row, err := queries.GetWorksheetAIVerdict(ctx, db.GetWorksheetAIVerdictParams{
		ItemID:           int32(itemID),
		PartKey:          partKey,
		NormalizedAnswer: normalized,
	})
	if err != nil {
		return AIVerdict{}, dbErr(err)
	}
	return toVerdict(row), nil
}

// SaveAIVerdict stores a cached verdict, replacing one for the same answer.
func SaveAIVerdict(ctx context.Context, in AIVerdict) (AIVerdict, error) {
	if err := ready(); err != nil {
		return AIVerdict{}, err
	}
	if in.ItemID < 1 || in.NormalizedAnswer == "" {
		return AIVerdict{}, fmt.Errorf("%w: verdict item and answer are required", ErrInvalid)
	}
	if err := oneOf(aiVerdicts, in.Verdict, "verdict"); err != nil {
		return AIVerdict{}, err
	}
	row, err := queries.UpsertWorksheetAIVerdict(ctx, db.UpsertWorksheetAIVerdictParams{
		ItemID:           int32(in.ItemID),
		PartKey:          in.PartKey,
		NormalizedAnswer: in.NormalizedAnswer,
		Verdict:          in.Verdict,
		Confidence:       pgFloat4(in.Confidence),
		Feedback:         textOrNull(in.Feedback),
		PromptVersion:    pgInt(in.PromptVersion),
	})
	if err != nil {
		return AIVerdict{}, err
	}
	return toVerdict(row), nil
}

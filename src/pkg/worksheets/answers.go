package worksheets

import (
	"context"
	"fmt"

	"glossias/src/pkg/generated/db"
)

// SaveResponse upserts one student's answer to one part of an item.
func SaveResponse(ctx context.Context, in Response) (Response, error) {
	if err := ready(); err != nil {
		return Response{}, err
	}
	if in.UserID == "" || in.ItemID < 1 || in.WorksheetID < 1 {
		return Response{}, fmt.Errorf("%w: response user, item, and worksheet are required", ErrInvalid)
	}
	if in.State == "" {
		in.State = "saved"
	}
	if err := oneOf(responseStates, in.State, "response state"); err != nil {
		return Response{}, err
	}
	if in.VerdictSource != "" {
		if err := oneOf(verdictSources, in.VerdictSource, "verdict source"); err != nil {
			return Response{}, err
		}
	}
	if err := requireJSON(in.Value, "response value"); err != nil {
		return Response{}, err
	}
	points, err := numericPtr(in.PointsAwarded)
	if err != nil {
		return Response{}, err
	}
	row, err := queries.UpsertWorksheetResponse(ctx, db.UpsertWorksheetResponseParams{
		UserID:        in.UserID,
		ItemID:        int32(in.ItemID),
		PartKey:       in.PartKey,
		WorksheetID:   int32(in.WorksheetID),
		State:         in.State,
		VerdictSource: textOrNull(in.VerdictSource),
		AiConfidence:  pgFloat4(in.AIConfidence),
		Feedback:      textOrNull(in.Feedback),
		PointsAwarded: points,
		ChecksUsed:    int32(in.ChecksUsed),
		GradedAt:      pgTime(in.GradedAt),
		Value:         string(in.Value),
	})
	if err != nil {
		return Response{}, err
	}
	return toResponse(row)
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

// ListEvents returns audit rows for a worksheet, oldest first. n <= 0 means 100.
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

// SaveScore upserts the gradebook row for one student and one worksheet.
func SaveScore(ctx context.Context, in Score) (Score, error) {
	if err := ready(); err != nil {
		return Score{}, err
	}
	if in.UserID == "" || in.WorksheetID < 1 {
		return Score{}, fmt.Errorf("%w: score user and worksheet are required", ErrInvalid)
	}
	if err := oneOf(scoreStatuses, in.Status, "score status"); err != nil {
		return Score{}, err
	}
	if in.Points < 0 || in.MaxPoints < 0 || in.PendingCount < 0 {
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

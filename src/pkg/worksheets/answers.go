package worksheets

import (
	"context"
	"fmt"
	"strconv"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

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

// checkResponses grades many parts in one statement, incrementing
// checks_used where it is still under maxChecks. ErrLocked means at least one
// part was skipped; the parts that were checked are already written. Callers
// (the student session) have already checked the worksheet is published.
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

package worksheets

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
)

// EnsureGradingPrompt seeds the built-in default as the first, active
// version when the table is empty. Grading still runs without it, using
// the same text as a fallback.
func EnsureGradingPrompt(ctx context.Context) error {
	if err := ready(); err != nil {
		return err
	}
	n, err := queries.CountWorksheetGradingPrompts(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err = SaveGradingPrompt(ctx, models.DefaultWorksheetGradingSystemPrompt, "Built-in default", "")
	return err
}

// GetActiveGradingPrompt returns the prompt version currently marked active.
func GetActiveGradingPrompt(ctx context.Context) (GradingPrompt, error) {
	if err := ready(); err != nil {
		return GradingPrompt{}, err
	}
	row, err := queries.GetActiveWorksheetGradingPrompt(ctx)
	if err != nil {
		return GradingPrompt{}, dbErr(err)
	}
	return toPrompt(row), nil
}

// ListGradingPrompts returns every version, newest first.
func ListGradingPrompts(ctx context.Context) ([]GradingPrompt, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetGradingPrompts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]GradingPrompt, len(rows))
	for i, row := range rows {
		out[i] = toPrompt(row)
	}
	return out, nil
}

// GetGradingPrompt returns one version.
func GetGradingPrompt(ctx context.Context, id int) (GradingPrompt, error) {
	if err := ready(); err != nil {
		return GradingPrompt{}, err
	}
	row, err := queries.GetWorksheetGradingPrompt(ctx, int32(id))
	if err != nil {
		return GradingPrompt{}, dbErr(err)
	}
	return toPrompt(row), nil
}

// SaveGradingPrompt makes text the active prompt. An earlier version with the
// same text is reactivated instead of being copied.
func SaveGradingPrompt(ctx context.Context, text, note, userID string) (GradingPrompt, error) {
	if err := ready(); err != nil {
		return GradingPrompt{}, err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return GradingPrompt{}, fmt.Errorf("%w: prompt text is empty", ErrInvalid)
	}
	existing, err := queries.GetWorksheetGradingPromptByText(ctx, text)
	if err == nil {
		return ActivateGradingPrompt(ctx, int(existing.ID), userID)
	}
	if !errors.Is(dbErr(err), ErrNotFound) {
		return GradingPrompt{}, err
	}
	row, err := queries.InsertWorksheetGradingPrompt(ctx, db.InsertWorksheetGradingPromptParams{
		PromptText: text,
		Note:       textOrNull(strings.TrimSpace(note)),
		CreatedBy:  textOrNull(userID),
	})
	if err != nil {
		return GradingPrompt{}, err
	}
	return ActivateGradingPrompt(ctx, int(row.ID), userID)
}

// ActivateGradingPrompt points the active marker at an existing version.
func ActivateGradingPrompt(ctx context.Context, id int, userID string) (GradingPrompt, error) {
	prompt, err := GetGradingPrompt(ctx, id)
	if err != nil {
		return GradingPrompt{}, err
	}
	if err := queries.SetActiveWorksheetGradingPrompt(ctx, db.SetActiveWorksheetGradingPromptParams{
		PromptID:    int32(id),
		ActivatedBy: textOrNull(userID),
	}); err != nil {
		return GradingPrompt{}, err
	}
	return prompt, nil
}

// RecordGrading appends one grader run to the log.
func RecordGrading(ctx context.Context, in GradingLog) (GradingLog, error) {
	if err := ready(); err != nil {
		return GradingLog{}, err
	}
	if in.UserID == "" || in.WorksheetID < 1 || in.ItemID < 1 {
		return GradingLog{}, fmt.Errorf("%w: grading log user, worksheet, and item are required", ErrInvalid)
	}
	row, err := queries.InsertWorksheetGradingLog(ctx, db.InsertWorksheetGradingLogParams{
		UserID:               in.UserID,
		WorksheetID:          int32(in.WorksheetID),
		ItemID:               int32(in.ItemID),
		PartKey:              in.PartKey,
		StudentAnswer:        in.StudentAnswer,
		ReferenceAnswer:      in.ReferenceAnswer,
		Model:                textOrNull(in.Model),
		UserPrompt:           textOrNull(in.UserPrompt),
		RawResponse:          textOrNull(in.RawResponse),
		StopReason:           textOrNull(in.StopReason),
		InputTokens:          pgInt(in.InputTokens),
		OutputTokens:         pgInt(in.OutputTokens),
		CacheReadInputTokens: pgInt(in.CacheReadInputTokens),
		LatencyMs:            pgInt(in.LatencyMs),
		Verdict:              textOrNull(in.Verdict),
		Confidence:           pgFloat4(in.Confidence),
		Feedback:             textOrNull(in.Feedback),
		Error:                textOrNull(in.Error),
		PromptID:             pgInt(in.PromptID),
	})
	if err != nil {
		return GradingLog{}, err
	}
	return toGradingLog(row), nil
}

// ListGradingLog returns the newest grader runs for an item. n <= 0 means 100.
func ListGradingLog(ctx context.Context, itemID, n int) ([]GradingLog, error) {
	if err := ready(); err != nil {
		return nil, err
	}
	rows, err := queries.ListWorksheetGradingLogByItem(ctx, db.ListWorksheetGradingLogByItemParams{
		ItemID: int32(itemID),
		Limit:  listLimit(n),
	})
	if err != nil {
		return nil, err
	}
	out := make([]GradingLog, len(rows))
	for i, row := range rows {
		out[i] = toGradingLog(row)
	}
	return out, nil
}

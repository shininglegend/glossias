package worksheets

import (
	"slices"

	"glossias/src/pkg/generated/db"
)

func toMedia(row db.WorksheetMedium) Media {
	m := Media{
		ID:       int(row.MediaID),
		CourseID: int(row.CourseID),
		Name:     row.Name,
		Kind:     row.Kind,
		URL:      textOf(row.Url),
		Bucket:   textOf(row.Bucket),
		FilePath: textOf(row.FilePath),
		StoryID:  intPtr(row.StoryID),
	}
	m.Missing = mediaMissing(m)
	return m
}

func mediaMissing(m Media) bool {
	if m.URL != "" || m.StoryID != nil {
		return false
	}
	return m.Bucket == "" || m.FilePath == ""
}

func toPassage(row db.WorksheetPassage) Passage {
	return Passage{
		ID:               int(row.PassageID),
		CourseID:         int(row.CourseID),
		Name:             row.Name,
		StoryID:          intPtr(row.StoryID),
		Lines:            rawMessage(row.Lines),
		LanguageCode:     row.LanguageCode,
		Numbering:        row.Numbering,
		ShowVowels:       row.ShowVowels,
		ShowCantillation: row.ShowCantillation,
	}
}

func toWorksheet(row db.Worksheet) (Worksheet, error) {
	points, err := floatPtr(row.ExpectedPoints)
	if err != nil {
		return Worksheet{}, err
	}
	return Worksheet{
		ID:             int(row.WorksheetID),
		CourseID:       int(row.CourseID),
		Code:           row.Code,
		Week:           int(row.Week),
		Part:           int(row.Part),
		Title:          textOf(row.Title),
		LanguageCode:   row.LanguageCode,
		StoryID:        intPtr(row.StoryID),
		ExpectedPoints: points,
		Status:         row.Status,
		AvailableFrom:  timePtr(row.AvailableFrom),
		DueAt:          timePtr(row.DueAt),
		Settings:       rawMessage(row.Settings),
		Version:        int(row.Version),
		SourceRef:      textOf(row.SourceRef),
		CreatedAt:      timeOf(row.CreatedAt),
		UpdatedAt:      timeOf(row.UpdatedAt),
	}, nil
}

func toItem(row db.WorksheetItem) (Item, error) {
	points, err := floatOf(row.Points)
	if err != nil {
		return Item{}, err
	}
	return Item{
		ID:            int(row.ItemID),
		WorksheetID:   int(row.WorksheetID),
		ParentID:      intPtr(row.ParentID),
		Position:      int(row.Position),
		Type:          row.Type,
		SchemaVersion: int(row.SchemaVersion),
		Config:        rawMessage(row.Config),
		AnswerKey:     rawMessage(row.AnswerKey),
		Points:        points,
		Grading:       row.Grading,
		GradedMarks:   slices.Clone(row.GradedMarks),
		PassageID:     intPtr(row.PassageID),
		ReviewFlags:   nonNilStrings(slices.Clone(row.ReviewFlags)),
		DeletedAt:     timePtr(row.DeletedAt),
	}, nil
}

func toStudentItem(row db.ListWorksheetItemsForStudentRow) (StudentItem, error) {
	points, err := floatOf(row.Points)
	if err != nil {
		return StudentItem{}, err
	}
	return StudentItem{
		ID:            int(row.ItemID),
		WorksheetID:   int(row.WorksheetID),
		ParentID:      intPtr(row.ParentID),
		Position:      int(row.Position),
		Type:          row.Type,
		SchemaVersion: int(row.SchemaVersion),
		Config:        rawMessage(row.Config),
		Points:        points,
		Grading:       row.Grading,
		GradedMarks:   slices.Clone(row.GradedMarks),
		PassageID:     intPtr(row.PassageID),
	}, nil
}

func toTemplate(row db.WorksheetTemplate) Template {
	return Template{
		ID:       int(row.TemplateID),
		CourseID: int(row.CourseID),
		Kind:     row.Kind,
		Name:     row.Name,
		Body:     rawMessage(row.Body),
	}
}

func toRevision(row db.WorksheetRevision) Revision {
	return Revision{
		ID:          int(row.RevisionID),
		WorksheetID: int(row.WorksheetID),
		Snapshot:    rawMessage(row.Snapshot),
		Reason:      row.Reason,
		SavedBy:     textOf(row.SavedBy),
		SavedAt:     timeOf(row.SavedAt),
	}
}

func toChart(row db.WorksheetChart) Chart {
	return Chart{
		ID:         int(row.ChartID),
		CourseID:   int(row.CourseID),
		Key:        row.ChartKey,
		Definition: rawMessage(row.Definition),
		AnswerKey:  rawMessage(row.AnswerKey),
	}
}

func toResponse(row db.WorksheetResponse) (Response, error) {
	points, err := floatPtr(row.PointsAwarded)
	if err != nil {
		return Response{}, err
	}
	return Response{
		UserID:        row.UserID,
		ItemID:        int(row.ItemID),
		PartKey:       row.PartKey,
		WorksheetID:   int(row.WorksheetID),
		Value:         rawMessage(row.Value),
		State:         row.State,
		VerdictSource: textOf(row.VerdictSource),
		AIConfidence:  float4Ptr(row.AiConfidence),
		Feedback:      textOf(row.Feedback),
		PointsAwarded: points,
		ChecksUsed:    int(row.ChecksUsed),
		UpdatedAt:     timeOf(row.UpdatedAt),
		GradedAt:      timePtr(row.GradedAt),
	}, nil
}

func toChartCell(row db.WorksheetChartCell) ChartCell {
	return ChartCell{
		UserID:    row.UserID,
		ChartID:   int(row.ChartID),
		RowKey:    row.RowKey,
		ColKey:    row.ColKey,
		Value:     row.Value,
		Correct:   boolPtr(row.Correct),
		UpdatedAt: timeOf(row.UpdatedAt),
	}
}

func toEvent(row db.WorksheetEvent) Event {
	return Event{
		ID:          int(row.ID),
		UserID:      row.UserID,
		WorksheetID: int(row.WorksheetID),
		ItemID:      intPtr(row.ItemID),
		PartKey:     textOf(row.PartKey),
		Name:        row.Event,
		Value:       rawMessage(row.Value),
		ActorID:     textOf(row.ActorID),
		CreatedAt:   timeOf(row.CreatedAt),
	}
}

func toScore(row db.WorksheetScore) (Score, error) {
	points, err := floatOf(row.Points)
	if err != nil {
		return Score{}, err
	}
	maxPoints, err := floatOf(row.MaxPoints)
	if err != nil {
		return Score{}, err
	}
	return Score{
		UserID:       row.UserID,
		WorksheetID:  int(row.WorksheetID),
		Status:       row.Status,
		Points:       points,
		MaxPoints:    maxPoints,
		PendingCount: int(row.PendingCount),
		SubmittedAt:  timePtr(row.SubmittedAt),
		UpdatedAt:    timeOf(row.UpdatedAt),
	}, nil
}

func toCourseScore(row db.ListWorksheetScoresByCourseRow) (Score, error) {
	score, err := toScore(db.WorksheetScore{
		UserID:       row.UserID,
		WorksheetID:  row.WorksheetID,
		Status:       row.Status,
		Points:       row.Points,
		MaxPoints:    row.MaxPoints,
		PendingCount: row.PendingCount,
		SubmittedAt:  row.SubmittedAt,
		UpdatedAt:    row.UpdatedAt,
	})
	if err != nil {
		return Score{}, err
	}
	score.Code = row.Code
	score.Week = int(row.Week)
	score.Part = int(row.Part)
	score.Title = textOf(row.Title)
	return score, nil
}

func toVerdict(row db.WorksheetAiVerdict) AIVerdict {
	return AIVerdict{
		ItemID:           int(row.ItemID),
		PartKey:          row.PartKey,
		NormalizedAnswer: row.NormalizedAnswer,
		Verdict:          row.Verdict,
		Confidence:       float4Ptr(row.Confidence),
		Feedback:         textOf(row.Feedback),
		PromptVersion:    intPtr(row.PromptVersion),
	}
}

func toPrompt(row db.WorksheetGradingPrompt) GradingPrompt {
	return GradingPrompt{
		ID:        int(row.ID),
		Text:      row.PromptText,
		Note:      textOf(row.Note),
		CreatedBy: textOf(row.CreatedBy),
		CreatedAt: timeOf(row.CreatedAt),
	}
}

func toGradingLog(row db.WorksheetGradingLog) GradingLog {
	return GradingLog{
		ID:                   int(row.ID),
		UserID:               row.UserID,
		WorksheetID:          int(row.WorksheetID),
		ItemID:               int(row.ItemID),
		PartKey:              row.PartKey,
		StudentAnswer:        row.StudentAnswer,
		ReferenceAnswer:      row.ReferenceAnswer,
		Model:                textOf(row.Model),
		UserPrompt:           textOf(row.UserPrompt),
		RawResponse:          textOf(row.RawResponse),
		StopReason:           textOf(row.StopReason),
		InputTokens:          intPtr(row.InputTokens),
		OutputTokens:         intPtr(row.OutputTokens),
		CacheReadInputTokens: intPtr(row.CacheReadInputTokens),
		LatencyMs:            intPtr(row.LatencyMs),
		Verdict:              textOf(row.Verdict),
		Confidence:           float4Ptr(row.Confidence),
		Feedback:             textOf(row.Feedback),
		Error:                textOf(row.Error),
		PromptID:             intPtr(row.PromptID),
		CreatedAt:            timeOf(row.CreatedAt),
	}
}

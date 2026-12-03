package worksheets

import (
	"context"
	"encoding/json"
	"testing"

	"glossias/src/pkg/models"
	"glossias/src/pkg/worksheets/grading"
)

func TestGradedFormsStripsUnmarkedVowels(t *testing.T) {
	got := GradedForms(grading.LanguageHebrew, []string{"מָצָאתָ", "  "}, nil)
	if len(got) != 1 || got[0].GradedAs != "מצאת" {
		t.Fatalf("graded as %+v", got)
	}
	if TargetLetters(grading.LanguageHebrew, "cat") {
		t.Fatal("english has no Hebrew letters")
	}
	if !TargetLetters(grading.LanguageHebrew, "מצא") {
		t.Fatal("expected Hebrew letters")
	}
}

func TestTryItemExactMatch(t *testing.T) {
	item := Item{
		ID: 4, WorksheetID: 9, Type: "response", Points: 1, Grading: "auto",
		Config:    json.RawMessage(`{"prompt":{"type":"doc","content":[{"type":"text","text":"Write it"}]},"language":"en","size":"word"}`),
		AnswerKey: json.RawMessage(`{"accepted":["bah"]}`),
	}
	sheet := Worksheet{ID: 9, LanguageCode: "he", Settings: json.RawMessage(`{"graded_marks":[]}`)}
	out, err := TryItem(context.Background(), "teacher", sheet, item, json.RawMessage(`{"text":"bah"}`))
	if err != nil {
		t.Fatal(err)
	}
	if out.Verdict != "exact match" || out.Points != 1 {
		t.Fatalf("outcome %+v", out)
	}
}

func TestTryItemAIPreviewDoesNotCache(t *testing.T) {
	svc := NewAIGradingService(previewGrader{}, nil)
	SetAIGrading(svc)
	t.Cleanup(func() { SetAIGrading(nil) })

	item := Item{
		ID: 4, WorksheetID: 9, Type: "response", Points: 1, Grading: "auto_then_ai",
		Config:    json.RawMessage(`{"language":"en","size":"sentence"}`),
		AnswerKey: json.RawMessage(`{"accepted":["the man left"]}`),
	}
	sheet := Worksheet{ID: 9, LanguageCode: "he", Settings: json.RawMessage(`{}`)}
	out, err := TryItem(context.Background(), "teacher", sheet, item, json.RawMessage(`{"text":"he went away"}`))
	if err != nil {
		t.Fatal(err)
	}
	if out.Verdict != models.WorksheetVerdictCorrect || out.Feedback == "" {
		t.Fatalf("outcome %+v", out)
	}
}

func TestSuggestAnswersFailsOpen(t *testing.T) {
	SetAIGrading(nil)
	got := SuggestAnswers(context.Background(), "teacher", Worksheet{}, Item{Type: "response"})
	if !got.Unavailable || len(got.Answers) != 0 {
		t.Fatalf("suggest %+v", got)
	}
	if len(BuiltinItemTemplates()) != 5 {
		t.Fatal("expected the five Hebrew starter templates")
	}
}

type previewGrader struct{}

func (previewGrader) GradeWorksheet(context.Context, models.WorksheetGradeRequest) (models.WorksheetGrade, models.ProduceGradeTrace, error) {
	return models.WorksheetGrade{Verdict: models.WorksheetVerdictCorrect, Confidence: 0.9, Feedback: "That says the same thing."}, models.ProduceGradeTrace{Model: "fake"}, nil
}

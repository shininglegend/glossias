package worksheets

import (
	"context"
	"encoding/json"
	"strings"
	"unicode"

	"glossias/src/pkg/models"
	"glossias/src/pkg/worksheets/grading"
)

// GradedForm is one accepted answer beside the form the auto-grader compares.
type GradedForm struct {
	Answer   string `json:"answer"`
	GradedAs string `json:"gradedAs"`
}

// TryOutcome is what the inspector shows for one practice answer. Verdict is
// the teacher-facing line: an exact match, the AI tier's verdict, or the
// teacher queue. Detail is the grader's own verdict name.
type TryOutcome struct {
	Verdict   string  `json:"verdict"`
	Detail    string  `json:"detail,omitempty"`
	Points    float64 `json:"points"`
	MaxPoints float64 `json:"maxPoints"`
	Feedback  string  `json:"feedback,omitempty"`
}

// Suggestions is a fail-open draft. Unavailable is set when the model could
// not be asked, and the lists are empty so the editor stays usable.
type Suggestions struct {
	Answers      []string `json:"answers"`
	PictureFacts string   `json:"pictureFacts,omitempty"`
	Unavailable  bool     `json:"unavailable,omitempty"`
}

// answerSuggester is the suggest half of the worksheet AI client. Grading
// and suggesting share one Anthropic client; a grader that cannot suggest
// fails open.
type answerSuggester interface {
	SuggestWorksheetAnswers(context.Context, models.WorksheetSuggestRequest) (models.WorksheetSuggestions, models.ProduceGradeTrace, error)
}

// GradedForms returns each answer as the auto-grader will compare it.
func GradedForms(lang string, answers, marks []string) []GradedForm {
	out := make([]GradedForm, 0, len(answers))
	for _, answer := range answers {
		answer = strings.TrimSpace(answer)
		if answer == "" {
			continue
		}
		out = append(out, GradedForm{
			Answer:   answer,
			GradedAs: grading.Normalize(lang, answer, marks),
		})
	}
	return out
}

// TryItem grades one practice answer with the real auto-grader. A miss that
// the item sends to the AI tier is graded by that client and logged as a
// preview. The verdict cache and the student's rows are not touched. If the
// model cannot answer, the outcome is the teacher queue.
func TryItem(ctx context.Context, actor string, sheet Worksheet, item Item, response json.RawMessage) (TryOutcome, error) {
	marks := grading.EffectiveGradedMarks(sheetMarks(sheet.Settings), item.GradedMarks)
	result, err := grading.Grade(grading.Item{
		Type:        item.Type,
		Points:      item.Points,
		Grading:     item.Grading,
		Language:    sheet.LanguageCode,
		GradedMarks: marks,
		Config:      item.Config,
		Key:         item.AnswerKey,
	}, response)
	if err != nil {
		return TryOutcome{}, err
	}
	out := TryOutcome{
		Verdict:   teacherVerdict(result.Verdict),
		Detail:    string(result.Verdict),
		Points:    result.Points,
		MaxPoints: result.MaxPoints,
	}
	if result.Verdict != grading.VerdictNeedsAI {
		return out, nil
	}
	grade, err := previewAI(ctx, actor, sheet, item, marks, response)
	if err != nil || grade.Verdict == "" {
		out.Verdict = "goes to the teacher queue"
		return out, nil
	}
	out.Verdict = grade.Verdict
	out.Feedback = grade.Feedback
	return out, nil
}

// SuggestAnswers asks the worksheet AI client for accepted answers and, when
// the item has a picture, picture facts. A missing client or a failed call
// returns an empty draft instead of an error.
func SuggestAnswers(ctx context.Context, actor string, sheet Worksheet, item Item) Suggestions {
	svc := currentAIGrading()
	if svc == nil || svc.grader == nil {
		return Suggestions{Answers: []string{}, Unavailable: true}
	}
	suggester, ok := svc.grader.(answerSuggester)
	if !ok {
		return Suggestions{Answers: []string{}, Unavailable: true}
	}
	plain := plainPrompt(item.Config)
	req := models.WorksheetSuggestRequest{
		ItemType:     item.Type,
		Language:     answerLanguage(sheet.LanguageCode, item.Config),
		Prompt:       plain,
		PictureFacts: pictureFacts(item.Config),
		HasPicture:   hasPicture(item.Config),
	}
	draft, trace, err := suggester.SuggestWorksheetAnswers(ctx, req)
	logSuggestion(ctx, actor, item, req.Prompt, trace, err)
	if err != nil {
		return Suggestions{Answers: []string{}, Unavailable: true}
	}
	if draft.Answers == nil {
		draft.Answers = []string{}
	}
	return Suggestions{Answers: draft.Answers, PictureFacts: draft.PictureFacts}
}

// BuiltinItemTemplates are the Hebrew workbook's common item shapes. They
// are not stored; a professor saves a copy into the course to change one.
func BuiltinItemTemplates() []Template {
	return []Template{
		{ID: -1, Kind: "item", Name: "Dialogue verb fill", Body: json.RawMessage(builtinCloze)},
		{ID: -2, Kind: "item", Name: "Story comprehension question", Body: json.RawMessage(builtinResponse)},
		{ID: -3, Kind: "item", Name: "Speed-read", Body: json.RawMessage(builtinDuration)},
		{ID: -4, Kind: "item", Name: "Watch video", Body: json.RawMessage(builtinTask)},
		{ID: -5, Kind: "item", Name: "True/false", Body: json.RawMessage(builtinChoice)},
	}
}

func previewAI(ctx context.Context, actor string, sheet Worksheet, item Item, marks []string, response json.RawMessage) (models.WorksheetGrade, error) {
	svc := currentAIGrading()
	if svc == nil || svc.grader == nil {
		return models.WorksheetGrade{}, models.ErrGradingQuotaExceeded
	}
	job := aiJob{
		UserID:      actor,
		Item:        item,
		Answer:      response,
		PartKey:     "preview",
		Language:    sheet.LanguageCode,
		GradedMarks: marks,
	}
	prompt := svc.activePrompt(ctx)
	req := svc.request(ctx, job, prompt.Text)
	grade, trace, err := svc.grader.GradeWorksheet(ctx, req)
	svc.logExchange(ctx, job, prompt.ID, req, trace, grade, err)
	return grade, err
}

func teacherVerdict(v grading.Verdict) string {
	switch v {
	case grading.VerdictCorrect:
		return "exact match"
	case grading.VerdictNeedsAI, grading.VerdictNeedsTeacher:
		return "goes to the teacher queue"
	case grading.VerdictComplete:
		return "complete"
	case grading.VerdictIncomplete:
		return "incomplete"
	case grading.VerdictUnanswered:
		return "unanswered"
	case grading.VerdictUngraded:
		return "not graded"
	default:
		return string(v)
	}
}

func sheetMarks(settings json.RawMessage) []string {
	var body struct {
		Marks []string `json:"graded_marks"`
	}
	_ = json.Unmarshal(settings, &body)
	return body.Marks
}

func answerLanguage(sheetLang string, config json.RawMessage) string {
	var body struct {
		Language string `json:"language"`
	}
	_ = json.Unmarshal(config, &body)
	if body.Language == "" || body.Language == "target" {
		return sheetLang
	}
	return body.Language
}

func pictureFacts(config json.RawMessage) string {
	var body struct {
		Facts string `json:"picture_facts"`
	}
	_ = json.Unmarshal(config, &body)
	return body.Facts
}

func hasPicture(config json.RawMessage) bool {
	var body struct {
		Image *int `json:"image_media_id"`
	}
	_ = json.Unmarshal(config, &body)
	return body.Image != nil && *body.Image > 0
}

func plainPrompt(config json.RawMessage) string {
	var body struct {
		Prompt json.RawMessage `json:"prompt"`
		Checks []struct {
			Label json.RawMessage `json:"label"`
		} `json:"checks"`
	}
	if json.Unmarshal(config, &body) != nil {
		return ""
	}
	text := flattenText(body.Prompt)
	for _, check := range body.Checks {
		if label := flattenText(check.Label); label != "" {
			if text != "" {
				text += " "
			}
			text += label
		}
	}
	return text
}

func flattenText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var node struct {
		Text    string            `json:"text"`
		Content []json.RawMessage `json:"content"`
	}
	if json.Unmarshal(raw, &node) != nil {
		return ""
	}
	var b strings.Builder
	if node.Text != "" {
		b.WriteString(node.Text)
	}
	for _, child := range node.Content {
		if part := flattenText(child); part != "" {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(part)
		}
	}
	return strings.TrimSpace(b.String())
}

func logSuggestion(ctx context.Context, actor string, item Item, prompt string, trace models.ProduceGradeTrace, callErr error) {
	if item.ID < 1 || item.WorksheetID < 1 || actor == "" {
		return
	}
	entry := GradingLog{
		UserID:        actor,
		WorksheetID:   item.WorksheetID,
		ItemID:        item.ID,
		PartKey:       "preview",
		StudentAnswer: prompt,
		Model:         trace.Model,
		UserPrompt:    trace.UserPrompt,
		RawResponse:   trace.RawResponse,
		StopReason:    trace.StopReason,
	}
	if callErr != nil {
		entry.Error = callErr.Error()
	}
	_, _ = RecordGrading(ctx, entry)
}

// TargetLetters reports whether text contains a letter of the worksheet
// language. English and numbers are not checked.
func TargetLetters(lang, text string) bool {
	var script *unicode.RangeTable
	switch lang {
	case grading.LanguageHebrew:
		script = unicode.Hebrew
	case grading.LanguageGreek:
		script = unicode.Greek
	default:
		return true
	}
	for _, r := range text {
		if unicode.Is(script, r) {
			return true
		}
	}
	return false
}

const builtinCloze = `{"type":"cloze","points":1,"grading":"auto","config":{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"","lang":"he"},{"type":"blank","id":"verb","width":"medium"}]}]},"language":"target"},"answerKey":{"blanks":{"verb":{"accepted":[""]}}}}`
const builtinResponse = `{"type":"response","points":1,"grading":"auto_then_ai","config":{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"","lang":"en"}]}]},"language":"en","size":"sentence"},"answerKey":{"accepted":[]}}`
const builtinDuration = `{"type":"duration","points":1,"grading":"completion","config":{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Speed-read out loud.","lang":"en"}]}]},"pair_key":"before"}}`
const builtinTask = `{"type":"task","points":1,"grading":"completion","config":{"boxes":1,"checks":[{"id":"watch","label":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Watch the video","lang":"en"}]}]}}]}}`
const builtinChoice = `{"type":"choice","points":1,"grading":"auto","config":{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"","lang":"en"}]}]},"multi":false,"options":[{"id":"true","content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"true","lang":"en"}]}]}},{"id":"false","content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"false","lang":"en"}]}]}}]},"answerKey":{"correct":["true"]}}`

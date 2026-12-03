package worksheets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"glossias/schemas/worksheets"
	"glossias/src/pkg/worksheets/grading"
)

var reviewFlags = map[string]struct{}{
	"needs_key":      {},
	"low_confidence": {},
	"crop_check":     {},
	"media_missing":  {},
	"source_typo":    {},
}

var mediaKinds = map[string]struct{}{
	"youtube": {}, "populi": {}, "video": {}, "audio": {}, "image": {},
	"flashcards": {}, "reading": {}, "link": {}, "glossias_story": {},
}

var languages = map[string]struct{}{LangHebrew: {}, LangGreek: {}}

var numberingKinds = map[string]struct{}{NumberingDigit: {}, NumberingHebrew: {}}

var legendKinds = map[string]struct{}{
	LegendCharacter: {}, LegendSymbol: {}, LegendPersonCue: {},
}

var statuses = map[string]struct{}{StatusDraft: {}, StatusPublished: {}}

var templateKinds = map[string]struct{}{"worksheet": {}, "item": {}}

var revisionReasons = map[string]struct{}{
	"autosave": {}, "publish": {}, "restore": {}, "import": {},
}

var responseStates = map[string]struct{}{
	"saved": {}, "correct": {}, "partial": {}, "incorrect": {},
	"pending_ai": {}, "pending_teacher": {},
}

var verdictSources = map[string]struct{}{
	"auto": {}, "ai": {}, "teacher": {}, "completion": {},
}

var scoreStatuses = map[string]struct{}{
	"in_progress": {}, "submitted": {}, "graded": {},
}

var eventNames = map[string]struct{}{
	"check": {}, "submit": {}, "ai_grade": {}, "teacher_grade": {},
	"regrade": {}, "dispute": {},
}

var aiVerdicts = map[string]struct{}{
	"correct": {}, "partially_correct": {}, "incorrect": {},
}

// ParseCode splits a worksheet code such as "7.1" into its week and part.
func ParseCode(code string) (int, int, error) {
	weekS, partS, ok := strings.Cut(code, ".")
	if !ok || weekS == "" || partS == "" || strings.Contains(partS, ".") {
		return 0, 0, fmt.Errorf("%w: code %q", ErrInvalid, code)
	}
	week, errW := strconv.Atoi(weekS)
	part, errP := strconv.Atoi(partS)
	if errW != nil || errP != nil || week < 1 || part < 1 || fmt.Sprintf("%d.%d", week, part) != code {
		return 0, 0, fmt.Errorf("%w: code %q", ErrInvalid, code)
	}
	return week, part, nil
}

// ValidateWorksheet checks the fields a worksheet row stores, including that
// week and part are the numbers in code.
func ValidateWorksheet(in Worksheet) error {
	week, part, err := ParseCode(in.Code)
	if err != nil {
		return err
	}
	if in.Week != week || in.Part != part {
		return fmt.Errorf("%w: code %s is week %d part %d", ErrInvalid, in.Code, week, part)
	}
	if in.CourseID < 1 {
		return fmt.Errorf("%w: course", ErrInvalid)
	}
	if _, ok := languages[in.LanguageCode]; !ok {
		return fmt.Errorf("%w: language %q", ErrInvalid, in.LanguageCode)
	}
	if _, ok := statuses[in.Status]; !ok {
		return fmt.Errorf("%w: status %q", ErrInvalid, in.Status)
	}
	if in.ExpectedPoints != nil && *in.ExpectedPoints < 0 {
		return fmt.Errorf("%w: expected points", ErrInvalid)
	}
	if in.AvailableFrom != nil && in.DueAt != nil && in.DueAt.Before(*in.AvailableFrom) {
		return fmt.Errorf("%w: due before open", ErrInvalid)
	}
	return validateSettings(in.Settings, in.LanguageCode)
}

// ValidateItem checks an item against its type's JSON Schema and grading rules.
func ValidateItem(in Item) error {
	if err := registry.LoadError(); err != nil {
		return err
	}
	if _, ok := registry.Lookup(in.Type); !ok {
		return fmt.Errorf("%w: unknown type %q", ErrInvalid, in.Type)
	}
	if err := registry.ValidateConfig(in.Type, in.Config); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := registry.ValidateAnswerKey(in.Type, in.AnswerKey); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if !registry.AllowsGrading(in.Type, in.Grading) {
		return fmt.Errorf("%w: %s does not allow grading %s", ErrInvalid, in.Type, in.Grading)
	}
	version, _ := registry.SchemaVersion(in.Type)
	if in.SchemaVersion != 0 && in.SchemaVersion != version {
		return fmt.Errorf("%w: schema version %d", ErrInvalid, in.SchemaVersion)
	}
	if in.Points < 0 {
		return fmt.Errorf("%w: points", ErrInvalid)
	}
	if in.Type == TypeInstruction && in.Points != 0 {
		return fmt.Errorf("%w: instruction points are always zero", ErrInvalid)
	}
	for _, flag := range in.ReviewFlags {
		if _, ok := reviewFlags[flag]; !ok {
			return fmt.Errorf("%w: review flag %q", ErrInvalid, flag)
		}
	}
	for _, mark := range in.GradedMarks {
		if !knownMark(mark) {
			return fmt.Errorf("%w: graded mark %q", ErrInvalid, mark)
		}
	}
	return crossCheck(in)
}

func knownMark(mark string) bool {
	for _, code := range []string{LangHebrew, LangGreek} {
		pack, ok := grading.PackFor(code)
		if ok && slices.Contains(pack.MarkCategories, mark) {
			return true
		}
	}
	return false
}

func marksForLanguage(language string, marks []string) error {
	if len(marks) == 0 {
		return nil
	}
	pack, ok := grading.PackFor(language)
	if !ok {
		return fmt.Errorf("%w: language %q", ErrInvalid, language)
	}
	for _, mark := range marks {
		if !slices.Contains(pack.MarkCategories, mark) {
			return fmt.Errorf("%w: graded mark %q", ErrInvalid, mark)
		}
	}
	return nil
}

func validateSettings(raw json.RawMessage, language string) error {
	if isNullJSON(raw) {
		raw = json.RawMessage(`{}`)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var s struct {
		Feedback      string   `json:"feedback"`
		ChecksPerItem *int     `json:"checks_per_item"`
		GradedMarks   []string `json:"graded_marks"`
		LatePolicy    string   `json:"late_policy"`
	}
	if err := dec.Decode(&s); err != nil {
		return fmt.Errorf("%w: settings: %v", ErrInvalid, err)
	}
	switch s.Feedback {
	case "", FeedbackPerItem, FeedbackOnSubmit:
	default:
		return fmt.Errorf("%w: feedback %q", ErrInvalid, s.Feedback)
	}
	if s.ChecksPerItem != nil && *s.ChecksPerItem < 0 {
		return fmt.Errorf("%w: checks_per_item", ErrInvalid)
	}
	// late_policy stays a free string: the spec names the field and not its values.
	return marksForLanguage(language, s.GradedMarks)
}

func requireJSON(raw json.RawMessage, what string) error {
	if isNullJSON(raw) || !json.Valid(raw) {
		return fmt.Errorf("%w: %s is not json", ErrInvalid, what)
	}
	return nil
}

func allowJSON(raw json.RawMessage, what string) error {
	if isNullJSON(raw) {
		return nil
	}
	if !json.Valid(raw) {
		return fmt.Errorf("%w: %s is not json", ErrInvalid, what)
	}
	return nil
}

func oneOf(set map[string]struct{}, value, what string) error {
	if _, ok := set[value]; !ok {
		return fmt.Errorf("%w: %s %q", ErrInvalid, what, value)
	}
	return nil
}

func listLimit(n int) int32 {
	if n <= 0 {
		return 100
	}
	if n > 1000 {
		return 1000
	}
	return int32(n)
}

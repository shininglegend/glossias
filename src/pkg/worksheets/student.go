package worksheets

// The student flow (WORKSHEETS.md task W4): course access with the shared
// paywall, the open and due window, autosave, per-item checks, submit, and
// the gradebook row. Grading itself is the W3 grader in ./grading; this file
// decides what to grade, stores verdicts, and keeps worksheet_scores right.
//
// Every write that changes points ends in UpdateScore, which locks the
// student's score row and recomputes the totals from the stored answers
// inside that lock. Two concurrent checks, or a check racing a later AI or
// teacher verdict, therefore cannot leave a stale total behind.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"
	"glossias/src/pkg/worksheets/grading"
)

// Response states, as stored on worksheet_responses.state.
const (
	StateSaved          = "saved"
	StateCorrect        = "correct"
	StatePartial        = "partial"
	StateIncorrect      = "incorrect"
	StatePendingAI      = "pending_ai"
	StatePendingTeacher = "pending_teacher"
)

// Score statuses, as stored on worksheet_scores.status.
const (
	ScoreInProgress = "in_progress"
	ScoreSubmitted  = "submitted" // handed in, some answers still pending
	ScoreGraded     = "graded"    // handed in, nothing pending
)

// LatePolicyClosed refuses saves, checks and submits after the due date.
// Any other late_policy (including none) accepts late work and marks it late.
const LatePolicyClosed = "closed"

// MaxAnswerBytes caps one answer's JSON, so a client cannot store megabytes
// in a response row.
const MaxAnswerBytes = 32 << 10

var (
	// ErrNotOpen is returned before a worksheet's open date.
	ErrNotOpen = errors.New("worksheet is not open yet")
	// ErrClosed is returned after the due date when late work is refused.
	ErrClosed = errors.New("worksheet is closed")
	// ErrAlreadySubmitted is returned for any change after submitting.
	ErrAlreadySubmitted = errors.New("worksheet already submitted")
	// ErrChecksOff is returned when a worksheet grades on submit only.
	ErrChecksOff = errors.New("this worksheet is graded when submitted")
)

// Settings are a worksheet's student-facing options with defaults applied.
type Settings struct {
	Feedback      string   `json:"feedback"`
	ChecksPerItem int      `json:"checksPerItem"`
	GradedMarks   []string `json:"gradedMarks"`
	LatePolicy    string   `json:"latePolicy,omitempty"`
}

// DefaultSettings is the settings document a new worksheet starts with.
func DefaultSettings() json.RawMessage {
	return json.RawMessage(`{"feedback":"per_item","checks_per_item":1,"graded_marks":[]}`)
}

// ParseSettings reads worksheets.settings, defaulting to per-item feedback
// with one check per item. Unreadable settings fall back to the defaults;
// ValidateWorksheet keeps bad settings from being saved in the first place.
func ParseSettings(raw json.RawMessage) Settings {
	var s struct {
		Feedback      string   `json:"feedback"`
		ChecksPerItem *int     `json:"checks_per_item"`
		GradedMarks   []string `json:"graded_marks"`
		LatePolicy    string   `json:"late_policy"`
	}
	_ = json.Unmarshal(raw, &s)
	out := Settings{Feedback: s.Feedback, ChecksPerItem: 1, GradedMarks: s.GradedMarks, LatePolicy: s.LatePolicy}
	if out.Feedback != FeedbackOnSubmit {
		out.Feedback = FeedbackPerItem
	}
	if s.ChecksPerItem != nil && *s.ChecksPerItem > 0 {
		out.ChecksPerItem = *s.ChecksPerItem
	}
	if out.GradedMarks == nil {
		out.GradedMarks = []string{}
	}
	return out
}

// ---- access ----

// CourseAccess is what a user may do with one course's worksheets.
type CourseAccess struct {
	CourseID int
	Admin    bool  // super admin or an admin of this course
	Trial    bool  // trial course: open to every signed-in user
	Enrolled []int // the course and/or its sections the user is enrolled in
	Sections []int // every section of the course
}

// UserSections are the sections of the course the user is enrolled in.
func (a CourseAccess) UserSections() []int {
	return slices.DeleteFunc(slices.Clone(a.Enrolled), func(id int) bool { return id == a.CourseID })
}

// GetCourseAccess reads a user's standing in a course in one query. A
// missing course is ErrNotFound.
func GetCourseAccess(ctx context.Context, userID string, courseID int) (CourseAccess, error) {
	if err := ready(); err != nil {
		return CourseAccess{}, err
	}
	row, err := queries.GetWorksheetCourseAccess(ctx, db.GetWorksheetCourseAccessParams{
		UserID:   userID,
		CourseID: int32(courseID),
	})
	if err != nil {
		return CourseAccess{}, dbErr(err)
	}
	return CourseAccess{
		CourseID: courseID,
		Admin:    row.IsAdmin,
		Trial:    row.IsTrial,
		Enrolled: ints(row.EnrolledCourseIds),
		Sections: ints(row.SectionIds),
	}, nil
}

// Check is nil when the user may open the course's worksheets. Users with no
// tie to the course get ErrNotFound, so worksheets of other courses stay
// invisible. Enrolled students then pass the same paywall rule as stories
// (*models.PaymentRequiredError is a 402). Admins skip the paywall.
func (a CourseAccess) Check(ctx context.Context, userID string) error {
	switch {
	case userID == "":
		return ErrNotFound
	case a.Admin:
		return nil
	case len(a.Enrolled) == 0 && !a.Trial:
		return ErrNotFound
	}
	return models.CheckCourseContentLock(ctx, userID, append([]int{a.CourseID}, a.Sections...))
}

// ---- open and due window ----

// Window is a worksheet's effective dates for one student.
type Window struct {
	AvailableFrom *time.Time `json:"availableFrom,omitempty"`
	DueAt         *time.Time `json:"dueAt,omitempty"`
	Open          bool       `json:"open"` // on or after the open date
	Late          bool       `json:"late"` // after the due date
	Closed        bool       `json:"closed"`
}

// EffectiveWindow applies section overrides for the student's sections to a
// worksheet's dates. A student in several sections gets the most lenient
// dates among them; a missing date never makes anything stricter.
func EffectiveWindow(sheet Worksheet, overrides []SectionDates, userSections []int, latePolicy string, now time.Time) Window {
	from, due := sheet.AvailableFrom, sheet.DueAt
	first := true
	for _, o := range overrides {
		if o.WorksheetID != sheet.ID || !slices.Contains(userSections, o.SectionCourseID) {
			continue
		}
		f, d := o.AvailableFrom, o.DueAt
		if f == nil {
			f = sheet.AvailableFrom
		}
		if d == nil {
			d = sheet.DueAt
		}
		if first {
			from, due, first = f, d, false
			continue
		}
		from = earlier(from, f)
		due = later(due, d)
	}
	w := Window{AvailableFrom: from, DueAt: due}
	w.Open = from == nil || !now.Before(*from)
	w.Late = due != nil && now.After(*due)
	w.Closed = w.Late && latePolicy == LatePolicyClosed
	return w
}

// earlier returns the earlier open date; nil (open now) is earliest.
func earlier(a, b *time.Time) *time.Time {
	if a == nil || b == nil {
		return nil
	}
	if b.Before(*a) {
		return b
	}
	return a
}

// later returns the later due date; nil (never due) is latest.
func later(a, b *time.Time) *time.Time {
	if a == nil || b == nil {
		return nil
	}
	if b.After(*a) {
		return b
	}
	return a
}

// ---- list ----

// SheetSummary is one row of a student's worksheet list.
type SheetSummary struct {
	ID           int     `json:"id"`
	Code         string  `json:"code"`
	Week         int     `json:"week"`
	Part         int     `json:"part"`
	Title        string  `json:"title,omitempty"`
	LanguageCode string  `json:"languageCode"`
	Window       Window  `json:"window"`
	Status       string  `json:"status"` // not_started, in_progress, submitted, graded
	Points       float64 `json:"points"`
	MaxPoints    float64 `json:"maxPoints"`
	PendingCount int     `json:"pendingCount"`
}

// ListForStudent lists a course's published worksheets with the student's
// status and score, in week then part order. Worksheets not open yet are
// listed with Window.Open false so students can see what is coming.
func ListForStudent(ctx context.Context, userID string, courseID int, now time.Time) ([]SheetSummary, error) {
	access, err := GetCourseAccess(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}
	if err := access.Check(ctx, userID); err != nil {
		return nil, err
	}
	sheets, err := ListPublishedWorksheets(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if len(sheets) == 0 {
		return []SheetSummary{}, nil
	}
	var overrides []SectionDates
	if sections := access.UserSections(); len(sections) > 0 {
		rows, err := queries.ListWorksheetSectionDatesForSections(ctx, db.ListWorksheetSectionDatesForSectionsParams{
			CourseID:   int32(courseID),
			SectionIds: int32s(sections),
		})
		if err != nil {
			return nil, err
		}
		overrides = sectionDatesOf(rows)
	}
	scoreRows, err := queries.ListWorksheetScoresForUserInCourse(ctx, db.ListWorksheetScoresForUserInCourseParams{
		CourseID: int32(courseID),
		UserID:   userID,
	})
	if err != nil {
		return nil, err
	}
	scores := map[int]Score{}
	for _, row := range scoreRows {
		s, err := toScore(row)
		if err != nil {
			return nil, err
		}
		scores[s.WorksheetID] = s
	}
	out := make([]SheetSummary, len(sheets))
	for i, sheet := range sheets {
		settings := ParseSettings(sheet.Settings)
		sum := SheetSummary{
			ID: sheet.ID, Code: sheet.Code, Week: sheet.Week, Part: sheet.Part,
			Title: sheet.Title, LanguageCode: sheet.LanguageCode,
			Window: EffectiveWindow(sheet, overrides, access.UserSections(), settings.LatePolicy, now),
			Status: "not_started",
		}
		if s, ok := scores[sheet.ID]; ok {
			sum.Status, sum.Points, sum.MaxPoints, sum.PendingCount = s.Status, s.Points, s.MaxPoints, s.PendingCount
		}
		out[i] = sum
	}
	return out, nil
}

// ---- open one worksheet ----

// StudentSheet is what a student sees when opening a worksheet.
type StudentSheet struct {
	SheetView
	Settings Settings `json:"settings"`
	Window   Window   `json:"window"`
	Score    *Score   `json:"score,omitempty"`
}

// session is a worksheet a student is allowed to work on right now.
type session struct {
	sheet    Worksheet
	access   CourseAccess
	settings Settings
	window   Window
}

// openSession loads a published worksheet and applies access, the paywall
// and the open window. Admins may open a worksheet before its open date.
func openSession(ctx context.Context, userID string, worksheetID int, now time.Time) (session, error) {
	sheet, err := GetWorksheet(ctx, worksheetID)
	if err != nil {
		return session{}, err
	}
	if sheet.Status != StatusPublished {
		return session{}, ErrNotFound
	}
	access, err := GetCourseAccess(ctx, userID, sheet.CourseID)
	if err != nil {
		return session{}, err
	}
	if err := access.Check(ctx, userID); err != nil {
		return session{}, err
	}
	var overrides []SectionDates
	if sections := access.UserSections(); len(sections) > 0 {
		overrides, err = ListSectionDates(ctx, sheet.ID)
		if err != nil {
			return session{}, err
		}
	}
	settings := ParseSettings(sheet.Settings)
	window := EffectiveWindow(sheet, overrides, access.UserSections(), settings.LatePolicy, now)
	if !window.Open && !access.Admin {
		return session{}, ErrNotOpen
	}
	return session{sheet: sheet, access: access, settings: settings, window: window}, nil
}

// writable is nil when the student may still change answers.
func (s session) writable(score *Score) error {
	if submitted(score) {
		return ErrAlreadySubmitted
	}
	if s.window.Closed {
		return ErrClosed
	}
	return nil
}

// OpenForStudent loads a worksheet for a student: items without answer keys
// (except keys already released), their answers, settings, dates and score.
func OpenForStudent(ctx context.Context, userID string, worksheetID int, now time.Time) (StudentSheet, error) {
	s, err := openSession(ctx, userID, worksheetID, now)
	if err != nil {
		return StudentSheet{}, err
	}
	view, score, err := loadSheetView(ctx, s.sheet, userID)
	if err != nil {
		return StudentSheet{}, err
	}
	return StudentSheet{SheetView: view, Settings: s.settings, Window: s.window, Score: score}, nil
}

// ---- autosave ----

// Answer is one item's answer as the student UI sends it. Value is the
// item type's response shape from the grader contract, such as
// {"text": "…"} or {"blanks": {"b1": "…"}}.
type Answer struct {
	ItemID int             `json:"itemId"`
	Value  json.RawMessage `json:"value"`
}

// SaveResult reports an autosave. Locked lists items whose answers could not
// change: already checked with no checks left, or no longer on the sheet.
type SaveResult struct {
	Saved  []Response `json:"saved"`
	Locked []int      `json:"locked"`
}

// AutosaveForStudent stores answers while they are open. An answer that was
// checked wrong or partly right reopens if the worksheet allows another
// check; its verdict is cleared until the student checks again.
func AutosaveForStudent(ctx context.Context, userID string, worksheetID int, answers []Answer, now time.Time) (SaveResult, error) {
	s, err := openSession(ctx, userID, worksheetID, now)
	if err != nil {
		return SaveResult{}, err
	}
	score, err := scoreOrNil(ctx, userID, worksheetID)
	if err != nil {
		return SaveResult{}, err
	}
	if err := s.writable(score); err != nil {
		return SaveResult{}, err
	}
	return autosave(ctx, userID, s, answers)
}

func autosave(ctx context.Context, userID string, s session, answers []Answer) (SaveResult, error) {
	answers, err := cleanAnswers(answers)
	if err != nil {
		return SaveResult{}, err
	}
	res := SaveResult{Saved: []Response{}, Locked: []int{}}
	if len(answers) == 0 {
		return res, nil
	}
	ids := make([]int32, len(answers))
	keys := make([]string, len(answers))
	values := make([]string, len(answers))
	for i, a := range answers {
		ids[i], values[i] = int32(a.ItemID), string(a.Value)
	}
	rows, err := queries.AutosaveWorksheetResponses(ctx, db.AutosaveWorksheetResponsesParams{
		UserID:      userID,
		WorksheetID: int32(s.sheet.ID),
		ItemIds:     ids,
		PartKeys:    keys,
		Values:      values,
		MaxChecks:   int32(s.settings.ChecksPerItem),
	})
	if err != nil {
		return SaveResult{}, err
	}
	saved, err := responsesOf(rows)
	if err != nil {
		return SaveResult{}, err
	}
	res.Saved = saved
	written := map[int]bool{}
	for _, r := range saved {
		written[r.ItemID] = true
	}
	for _, a := range answers {
		if !written[a.ItemID] {
			res.Locked = append(res.Locked, a.ItemID)
		}
	}
	return res, nil
}

// cleanAnswers validates answers and keeps the last answer per item.
func cleanAnswers(answers []Answer) ([]Answer, error) {
	last := map[int]int{}
	for i, a := range answers {
		if a.ItemID < 1 {
			return nil, fmt.Errorf("%w: itemId is required", ErrInvalid)
		}
		if len(a.Value) > MaxAnswerBytes {
			return nil, fmt.Errorf("%w: answer for item %d is too large", ErrInvalid, a.ItemID)
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(a.Value, &obj); err != nil || obj == nil {
			return nil, fmt.Errorf("%w: answer for item %d must be a JSON object", ErrInvalid, a.ItemID)
		}
		last[a.ItemID] = i
	}
	out := make([]Answer, 0, len(last))
	for i, a := range answers {
		if last[a.ItemID] == i {
			out = append(out, a)
		}
	}
	return out, nil
}

// ---- check and submit ----

// ItemOutcome is one graded item, as returned to the student.
type ItemOutcome struct {
	ItemID    int                  `json:"itemId"`
	State     string               `json:"state"`
	Points    *float64             `json:"points,omitempty"`
	MaxPoints float64              `json:"maxPoints"`
	Parts     []grading.PartResult `json:"parts"`
	Reason    string               `json:"reason,omitempty"`
	// ChecksLeft is how many more checks this answer may use.
	ChecksLeft int `json:"checksLeft"`
	// AnswerKey is set once the key is released (see releasedKey).
	AnswerKey json.RawMessage `json:"answerKey,omitempty"`
}

// Skipped explains an item a check or submit did not grade.
type Skipped struct {
	ItemID int    `json:"itemId"`
	Reason string `json:"reason"` // unknown_item, not_checkable, unanswered, locked
}

// GradeOutcome is the result of a check or a submit.
type GradeOutcome struct {
	Items   []ItemOutcome `json:"items"`
	Skipped []Skipped     `json:"skipped"`
	Score   Score         `json:"score"`
	Saved   *SaveResult   `json:"saved,omitempty"`
}

// checkable reports items a student can check one at a time. Completion
// items (task, duration, print) are scored when the worksheet is submitted,
// so ticking a box never locks it.
func checkable(item Item) bool {
	switch item.Type {
	case TypeInstruction, TypeSection, TypeGroup, TypeTask, TypeDuration, TypePrint:
		return false
	}
	return item.Grading != grading.ModeNone
}

// gradable reports items submit grades: everything with a grade.
func gradable(item Item) bool {
	switch item.Type {
	case TypeInstruction, TypeSection, TypeGroup:
		return false
	}
	return item.Grading != grading.ModeNone
}

// CheckForStudent grades the given items' saved answers, when the worksheet
// gives per-item feedback. answers, when present, are autosaved first in the
// same request. An item whose answer is already settled, or was never
// answered, is reported in Skipped rather than failing the whole check.
func CheckForStudent(ctx context.Context, userID string, worksheetID int, itemIDs []int, answers []Answer, now time.Time) (GradeOutcome, error) {
	s, err := openSession(ctx, userID, worksheetID, now)
	if err != nil {
		return GradeOutcome{}, err
	}
	if s.settings.Feedback != FeedbackPerItem {
		return GradeOutcome{}, ErrChecksOff
	}
	score, err := scoreOrNil(ctx, userID, worksheetID)
	if err != nil {
		return GradeOutcome{}, err
	}
	if err := s.writable(score); err != nil {
		return GradeOutcome{}, err
	}
	var saved *SaveResult
	if len(answers) > 0 {
		res, err := autosave(ctx, userID, s, answers)
		if err != nil {
			return GradeOutcome{}, err
		}
		saved = &res
	}
	out, err := gradeAndStore(ctx, userID, s, score, dedupeInts(itemIDs), false, now)
	if err != nil {
		return GradeOutcome{}, err
	}
	out.Saved = saved
	return out, nil
}

// SubmitForStudent grades every answer still open, scores completion items,
// and hands the worksheet in. It returns ErrAlreadySubmitted the second time.
func SubmitForStudent(ctx context.Context, userID string, worksheetID int, now time.Time) (GradeOutcome, error) {
	s, err := openSession(ctx, userID, worksheetID, now)
	if err != nil {
		return GradeOutcome{}, err
	}
	score, err := scoreOrNil(ctx, userID, worksheetID)
	if err != nil {
		return GradeOutcome{}, err
	}
	if err := s.writable(score); err != nil {
		return GradeOutcome{}, err
	}
	return gradeAndStore(ctx, userID, s, score, nil, true, now)
}

// submitChecks is the check budget submit passes to the check query: submit
// grades every open answer regardless of how many checks it used.
const submitChecks = math.MaxInt32

// gradeAndStore grades answers, writes the verdicts in one statement, records
// events, and recomputes the score under its lock. With submit set it grades
// every gradable item with an open answer and marks the worksheet handed in;
// otherwise it grades exactly itemIDs.
func gradeAndStore(ctx context.Context, userID string, s session, current *Score, itemIDs []int, submit bool, now time.Time) (GradeOutcome, error) {
	items, err := ListItems(ctx, s.sheet.ID)
	if err != nil {
		return GradeOutcome{}, err
	}
	responses, err := ListResponses(ctx, s.sheet.ID, userID)
	if err != nil {
		return GradeOutcome{}, err
	}
	byItem := map[int]Item{}
	for _, it := range items {
		byItem[it.ID] = it
	}
	answerOf := map[int]Response{}
	for _, r := range responses {
		if r.PartKey == "" {
			answerOf[r.ItemID] = r
		}
	}
	if submit {
		itemIDs = itemIDs[:0]
		for _, it := range items {
			if gradable(it) {
				if r, ok := answerOf[it.ID]; ok && r.State == StateSaved {
					itemIDs = append(itemIDs, it.ID)
				}
			}
		}
	}

	charts, err := gradingCharts(ctx, s.sheet.CourseID, byItem, itemIDs)
	if err != nil {
		return GradeOutcome{}, err
	}

	out := GradeOutcome{Items: []ItemOutcome{}, Skipped: []Skipped{}}
	var checks []ResponseCheck
	var pending []ItemOutcome
	var pendingCells []cellPending
	for _, id := range itemIDs {
		item, ok := byItem[id]
		switch {
		case !ok:
			out.Skipped = append(out.Skipped, Skipped{ItemID: id, Reason: "unknown_item"})
			continue
		case !submit && !checkable(item):
			out.Skipped = append(out.Skipped, Skipped{ItemID: id, Reason: "not_checkable"})
			continue
		}
		answer, ok := answerOf[id]
		if !ok {
			out.Skipped = append(out.Skipped, Skipped{ItemID: id, Reason: "unanswered"})
			continue
		}
		if answer.State != StateSaved {
			out.Skipped = append(out.Skipped, Skipped{ItemID: id, Reason: "locked"})
			continue
		}
		// Chart-backed grids grade the chart's cells, not an item-level key.
		// Non-chart items pass through unchanged.
		gradeItem, graded, err := charts.apply(item)
		if err != nil {
			return GradeOutcome{}, err
		}
		result, err := grading.Grade(graderItem(gradeItem, s), answer.Value)
		if err != nil {
			return GradeOutcome{}, fmt.Errorf("grade item %d: %w", id, err)
		}
		if graded != nil {
			pendingCells = append(pendingCells, cellPending{
				ItemID: item.ID, ChartID: graded.ChartID, Blanks: graded.Blanks,
				Value: answer.Value, Parts: result.Parts,
			})
		}
		if result.Verdict == grading.VerdictUnanswered && !submit {
			out.Skipped = append(out.Skipped, Skipped{ItemID: id, Reason: "unanswered"})
			continue
		}
		check, outcome := storedVerdict(item, result)
		checks = append(checks, check)
		pending = append(pending, outcome)
	}

	if len(checks) > 0 {
		maxChecks := s.settings.ChecksPerItem
		if submit {
			maxChecks = submitChecks
		}
		rows, err := checkResponses(ctx, userID, s.sheet.ID, maxChecks, checks)
		if err != nil && !errors.Is(err, ErrLocked) {
			return GradeOutcome{}, err
		}
		written := map[int]Response{}
		for _, r := range rows {
			written[r.ItemID] = r
		}
		var released []int32
		for _, o := range pending {
			r, ok := written[o.ItemID]
			if !ok {
				// A concurrent check got there first.
				out.Skipped = append(out.Skipped, Skipped{ItemID: o.ItemID, Reason: "locked"})
				continue
			}
			o.ChecksLeft = max(0, s.settings.ChecksPerItem-r.ChecksUsed)
			if submit {
				o.ChecksLeft = 0
			}
			if submit || releasedKey(r, s.settings.ChecksPerItem) {
				released = append(released, int32(o.ItemID))
			}
			out.Items = append(out.Items, o)
		}
		// The rows are stored. Grading runs after this returns, and takes
		// its own score lock, so a later failure here cannot leave the
		// answer pending with nobody to grade it.
		enqueueAI(userID, s, byItem, answerOf, out.Items)
		if err := attachKeys(ctx, s.sheet.ID, released, out.Items); err != nil {
			return GradeOutcome{}, err
		}
		writtenIDs := map[int]struct{}{}
		for id := range written {
			writtenIDs[id] = struct{}{}
		}
		if err := persistGradedCells(ctx, userID, pendingCells, writtenIDs); err != nil {
			return GradeOutcome{}, err
		}
	}

	if !submit && len(checks) == 0 {
		// Nothing was graded, so the totals cannot have changed.
		if current != nil {
			out.Score = *current
		} else {
			out.Score = Score{UserID: userID, WorksheetID: s.sheet.ID, Status: ScoreInProgress}
		}
		return out, nil
	}
	score, err := UpdateScoreTx(ctx, userID, s.sheet.ID, func(txCtx context.Context, current Score) (Score, error) {
		rows, err := queries.ListWorksheetResponsesForScore(txCtx, db.ListWorksheetResponsesForScoreParams{
			WorksheetID: int32(s.sheet.ID),
			UserID:      userID,
		})
		if err != nil {
			return Score{}, err
		}
		fresh, err := responsesOf(rows)
		if err != nil {
			return Score{}, err
		}
		next := current
		next.Points, next.MaxPoints, next.PendingCount = Tally(items, fresh)
		switch {
		case submit && next.PendingCount > 0:
			next.Status, next.SubmittedAt = ScoreSubmitted, &now
		case submit:
			next.Status, next.SubmittedAt = ScoreGraded, &now
		case !submitted(&current):
			next.Status = ScoreInProgress
		}
		return next, nil
	})
	if err != nil {
		return GradeOutcome{}, err
	}
	out.Score = score
	if err := recordEvents(ctx, userID, s.sheet.ID, out, submit); err != nil {
		return GradeOutcome{}, err
	}
	return out, nil
}

// graderItem builds the grader's view of an item: the worksheet's language
// and the item's graded marks, falling back to the worksheet's.
func graderItem(item Item, s session) grading.Item {
	return grading.Item{
		Type:        item.Type,
		Points:      item.Points,
		Grading:     item.Grading,
		Language:    s.sheet.LanguageCode,
		GradedMarks: grading.EffectiveGradedMarks(s.settings.GradedMarks, item.GradedMarks),
		Config:      item.Config,
		Key:         item.AnswerKey,
	}
}

// storedVerdict turns a grader result into the row to store and the outcome
// to return. Pending verdicts store no points until the AI tier or the
// teacher settles them.
func storedVerdict(item Item, r grading.Result) (ResponseCheck, ItemOutcome) {
	state, source := StateIncorrect, "auto"
	switch r.Verdict {
	case grading.VerdictCorrect:
		state = StateCorrect
	case grading.VerdictPartial:
		state = StatePartial
	case grading.VerdictNeedsAI:
		state, source = StatePendingAI, ""
	case grading.VerdictNeedsTeacher:
		state, source = StatePendingTeacher, ""
	case grading.VerdictComplete:
		state, source = StateCorrect, "completion"
	case grading.VerdictIncomplete:
		source = "completion"
	}
	check := ResponseCheck{ItemID: item.ID, State: state, VerdictSource: source}
	outcome := ItemOutcome{ItemID: item.ID, State: state, MaxPoints: item.Points, Parts: r.Parts, Reason: r.Reason}
	if !r.Verdict.Pending() {
		points := r.Points
		check.PointsAwarded = &points
		outcome.Points = &points
	}
	return check, outcome
}

func attachKeys(ctx context.Context, worksheetID int, ids []int32, outcomes []ItemOutcome) error {
	if len(ids) == 0 {
		return nil
	}
	keys, err := queries.ListWorksheetItemAnswerKeys(ctx, db.ListWorksheetItemAnswerKeysParams{
		WorksheetID: int32(worksheetID),
		ItemIds:     ids,
	})
	if err != nil {
		return err
	}
	byID := map[int][]byte{}
	for _, k := range keys {
		byID[int(k.ItemID)] = k.AnswerKey
	}
	for i := range outcomes {
		if key, ok := byID[outcomes[i].ItemID]; ok {
			outcomes[i].AnswerKey = rawMessage(key)
		}
	}
	return nil
}

// recordEvents writes one event per graded item, plus one for a submit, in a
// single statement.
func recordEvents(ctx context.Context, userID string, worksheetID int, out GradeOutcome, submit bool) error {
	var ids []int32
	var keys, names, values []string
	name := "check"
	if submit {
		name = "submit"
	}
	for _, o := range out.Items {
		v, err := json.Marshal(map[string]any{"state": o.State, "points": o.Points})
		if err != nil {
			return err
		}
		ids, keys, names, values = append(ids, int32(o.ItemID)), append(keys, ""), append(names, name), append(values, string(v))
	}
	if submit {
		v, err := json.Marshal(map[string]any{
			"points": out.Score.Points, "maxPoints": out.Score.MaxPoints, "pending": out.Score.PendingCount,
		})
		if err != nil {
			return err
		}
		ids, keys, names, values = append(ids, 0), append(keys, ""), append(names, name), append(values, string(v))
	}
	if len(ids) == 0 {
		return nil
	}
	return queries.InsertWorksheetEvents(ctx, db.InsertWorksheetEventsParams{
		UserID:      userID,
		WorksheetID: int32(worksheetID),
		ItemIds:     ids,
		PartKeys:    keys,
		Events:      names,
		Values:      values,
	})
}

// ---- totals ----

// Tally recomputes a student's points, maximum and pending count from the
// stored answers. Top-level items count their own points; a group counts
// what GradeGroup gives its children, so a child is never counted twice.
// Answers not graded yet earn nothing; pending answers earn nothing until
// settled but are counted in pending.
func Tally(items []Item, responses []Response) (points, maxPoints float64, pending int) {
	answers := map[int]Response{}
	for _, r := range responses {
		if r.PartKey == "" {
			answers[r.ItemID] = r
		}
		if r.State == StatePendingAI || r.State == StatePendingTeacher {
			pending++
		}
	}
	children := map[int][]Item{}
	for _, it := range items {
		if it.ParentID != nil {
			children[*it.ParentID] = append(children[*it.ParentID], it)
		}
	}
	for _, it := range items {
		if it.ParentID != nil {
			continue
		}
		if it.Type == TypeGroup {
			var cfg struct {
				Scoring string `json:"scoring"`
				BestK   int    `json:"best_k"`
			}
			_ = json.Unmarshal(it.Config, &cfg)
			results := make([]grading.Result, 0, len(children[it.ID]))
			for _, child := range children[it.ID] {
				results = append(results, storedResult(child, answers))
			}
			scoring := cfg.Scoring
			if scoring == "" {
				scoring = grading.GroupSum
			}
			g := grading.GradeGroup(scoring, cfg.BestK, it.Points, results)
			maxPoints += g.MaxPoints
			if !g.Verdict.Pending() {
				points += g.Points
			}
			continue
		}
		r := storedResult(it, answers)
		maxPoints += r.MaxPoints
		points += r.Points
	}
	points, maxPoints = roundCents(points), roundCents(maxPoints)
	return min(points, maxPoints), maxPoints, pending
}

// storedResult reads an item's stored verdict back into a grader result.
func storedResult(item Item, answers map[int]Response) grading.Result {
	if !gradable(item) {
		return grading.Result{Verdict: grading.VerdictUngraded}
	}
	res := grading.Result{MaxPoints: item.Points, Verdict: grading.VerdictUnanswered}
	r, ok := answers[item.ID]
	if !ok {
		return res
	}
	switch r.State {
	case StateCorrect:
		res.Verdict = grading.VerdictCorrect
	case StatePartial:
		res.Verdict = grading.VerdictPartial
	case StateIncorrect:
		res.Verdict = grading.VerdictIncorrect
	case StatePendingAI:
		res.Verdict = grading.VerdictNeedsAI
	case StatePendingTeacher:
		res.Verdict = grading.VerdictNeedsTeacher
	}
	if r.PointsAwarded != nil && !res.Verdict.Pending() {
		res.Points = min(*r.PointsAwarded, item.Points)
	}
	return res
}

func roundCents(v float64) float64 { return math.Round(v*100) / 100 }

// ---- helpers ----

func scoreOrNil(ctx context.Context, userID string, worksheetID int) (*Score, error) {
	s, err := GetScore(ctx, userID, worksheetID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func sectionDatesOf(rows []db.WorksheetSectionDate) []SectionDates {
	out := make([]SectionDates, len(rows))
	for i, row := range rows {
		out[i] = SectionDates{
			SectionCourseID: int(row.SectionCourseID),
			WorksheetID:     int(row.WorksheetID),
			AvailableFrom:   timePtr(row.AvailableFrom),
			DueAt:           timePtr(row.DueAt),
		}
	}
	return out
}

func ints(xs []int32) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[i] = int(x)
	}
	return out
}

func int32s(xs []int) []int32 {
	out := make([]int32, len(xs))
	for i, x := range xs {
		out[i] = int32(x)
	}
	return out
}

func dedupeInts(xs []int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

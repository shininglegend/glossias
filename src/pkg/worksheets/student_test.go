package worksheets

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"glossias/src/pkg/worksheets/grading"
)

func TestParseSettingsDefaults(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want Settings
	}{
		{`{}`, Settings{Feedback: FeedbackPerItem, ChecksPerItem: 1, GradedMarks: []string{}}},
		{`null`, Settings{Feedback: FeedbackPerItem, ChecksPerItem: 1, GradedMarks: []string{}}},
		{`{"feedback":"on_submit","checks_per_item":3,"graded_marks":["accents"],"late_policy":"closed"}`,
			Settings{Feedback: FeedbackOnSubmit, ChecksPerItem: 3, GradedMarks: []string{"accents"}, LatePolicy: "closed"}},
		{`{"checks_per_item":0}`, Settings{Feedback: FeedbackPerItem, ChecksPerItem: 1, GradedMarks: []string{}}},
	} {
		got := ParseSettings(json.RawMessage(tc.raw))
		if got.Feedback != tc.want.Feedback || got.ChecksPerItem != tc.want.ChecksPerItem ||
			got.LatePolicy != tc.want.LatePolicy || len(got.GradedMarks) != len(tc.want.GradedMarks) {
			t.Errorf("ParseSettings(%s) = %+v, want %+v", tc.raw, got, tc.want)
		}
	}
}

func at(day int) *time.Time {
	t := time.Date(2027, 1, day, 12, 0, 0, 0, time.UTC)
	return &t
}

func TestEffectiveWindow(t *testing.T) {
	sheet := Worksheet{ID: 1, AvailableFrom: at(10), DueAt: at(20)}
	now := *at(15)

	w := EffectiveWindow(sheet, nil, nil, "", now)
	if !w.Open || w.Late || w.Closed {
		t.Errorf("mid-window: %+v", w)
	}
	if w := EffectiveWindow(sheet, nil, nil, "", *at(5)); w.Open {
		t.Errorf("before open: %+v", w)
	}
	if w := EffectiveWindow(sheet, nil, nil, "", *at(25)); !w.Late || w.Closed {
		t.Errorf("late, policy allows: %+v", w)
	}
	if w := EffectiveWindow(sheet, nil, nil, LatePolicyClosed, *at(25)); !w.Closed {
		t.Errorf("late, policy closed: %+v", w)
	}

	overrides := []SectionDates{
		{SectionCourseID: 7, WorksheetID: 1, DueAt: at(22)},                        // later due
		{SectionCourseID: 8, WorksheetID: 1, AvailableFrom: at(12), DueAt: at(18)}, // stricter
		{SectionCourseID: 9, WorksheetID: 2, DueAt: at(30)},                        // another sheet
	}
	if w := EffectiveWindow(sheet, overrides, []int{8}, "", now); *w.AvailableFrom != *at(12) || *w.DueAt != *at(18) {
		t.Errorf("one section: %+v", w)
	}
	if w := EffectiveWindow(sheet, overrides, []int{7, 8}, "", now); *w.AvailableFrom != *at(10) || *w.DueAt != *at(22) {
		t.Errorf("two sections should get the most lenient dates: from %v due %v", w.AvailableFrom, w.DueAt)
	}
	if w := EffectiveWindow(sheet, overrides, []int{9}, "", now); *w.DueAt != *at(20) {
		t.Errorf("override for another sheet must not apply: %+v", w)
	}
	open := Worksheet{ID: 1}
	if w := EffectiveWindow(open, nil, nil, "", now); !w.Open || w.Late {
		t.Errorf("no dates: %+v", w)
	}
}

func TestReleasedKey(t *testing.T) {
	for _, tc := range []struct {
		state string
		used  int
		want  bool
	}{
		{StateSaved, 0, false},
		{StateCorrect, 1, true},
		// A pending answer can come back incorrect and reopen while checks
		// are left, so its key stays hidden until the checks are used up.
		{StatePendingAI, 1, false},
		{StatePendingTeacher, 1, false},
		{StatePendingAI, 2, true},
		{StatePendingTeacher, 2, true},
		{StateIncorrect, 1, false}, // one more check allowed
		{StateIncorrect, 2, true},
		{StatePartial, 2, true},
	} {
		if got := releasedKey(Response{State: tc.state, ChecksUsed: tc.used}, 2); got != tc.want {
			t.Errorf("releasedKey(%s, used %d) = %v", tc.state, tc.used, got)
		}
	}
}

func TestStoredVerdict(t *testing.T) {
	item := Item{ID: 4, Points: 2}
	for _, tc := range []struct {
		verdict grading.Verdict
		points  float64
		state   string
		source  string
		stored  bool
	}{
		{grading.VerdictCorrect, 2, StateCorrect, "auto", true},
		{grading.VerdictPartial, 1, StatePartial, "auto", true},
		{grading.VerdictIncorrect, 0, StateIncorrect, "auto", true},
		{grading.VerdictNeedsAI, 0, StatePendingAI, "", false},
		{grading.VerdictNeedsTeacher, 0, StatePendingTeacher, "", false},
		{grading.VerdictComplete, 2, StateCorrect, "completion", true},
		{grading.VerdictIncomplete, 0, StateIncorrect, "completion", true},
		{grading.VerdictUnanswered, 0, StateIncorrect, "auto", true},
	} {
		check, out := storedVerdict(item, grading.Result{Verdict: tc.verdict, Points: tc.points, MaxPoints: 2})
		if check.State != tc.state || check.VerdictSource != tc.source || (check.PointsAwarded != nil) != tc.stored {
			t.Errorf("%s: stored %+v", tc.verdict, check)
		}
		if tc.stored && (*check.PointsAwarded != tc.points || *out.Points != tc.points) {
			t.Errorf("%s: points %v", tc.verdict, *check.PointsAwarded)
		}
	}
}

func TestCleanAnswers(t *testing.T) {
	got, err := cleanAnswers([]Answer{
		{ItemID: 1, Value: json.RawMessage(`{"text":"a"}`)},
		{ItemID: 2, Value: json.RawMessage(`{"text":"b"}`)},
		{ItemID: 1, Value: json.RawMessage(`{"text":"c"}`)},
	})
	if err != nil || len(got) != 2 || string(got[1].Value) != `{"text":"c"}` {
		t.Fatalf("last answer per item should win: %+v %v", got, err)
	}
	for _, bad := range []Answer{
		{ItemID: 0, Value: json.RawMessage(`{}`)},
		{ItemID: 1, Value: json.RawMessage(`"text"`)},
		{ItemID: 1, Value: json.RawMessage(`null`)},
		{ItemID: 1, Value: json.RawMessage(`{"text":"` + string(make([]byte, MaxAnswerBytes)) + `"}`)},
	} {
		if _, err := cleanAnswers([]Answer{bad}); !errors.Is(err, ErrInvalid) {
			t.Errorf("cleanAnswers(%.40s) = %v, want ErrInvalid", bad.Value, err)
		}
	}
}

func TestCheckableAndGradable(t *testing.T) {
	for _, tc := range []struct {
		item                Item
		checkable, gradable bool
	}{
		{Item{Type: TypeResponse, Grading: grading.ModeAuto}, true, true},
		{Item{Type: TypeTask, Grading: grading.ModeCompletion}, false, true},
		{Item{Type: TypeInstruction, Grading: grading.ModeNone}, false, false},
		{Item{Type: TypeGroup, Grading: grading.ModeNone}, false, false},
		{Item{Type: TypeSection, Grading: grading.ModeNone}, false, false},
		{Item{Type: TypeChoice, Grading: grading.ModeNone}, false, false},
	} {
		if checkable(tc.item) != tc.checkable || gradable(tc.item) != tc.gradable {
			t.Errorf("%s/%s: checkable %v gradable %v", tc.item.Type, tc.item.Grading, checkable(tc.item), gradable(tc.item))
		}
	}
}

func ptr[T any](v T) *T { return &v }

func TestTally(t *testing.T) {
	group := 5
	items := []Item{
		{ID: 1, Type: TypeInstruction, Grading: grading.ModeNone},
		{ID: 2, Type: TypeResponse, Grading: grading.ModeAuto, Points: 1},
		{ID: 3, Type: TypeTask, Grading: grading.ModeCompletion, Points: 3},
		{ID: 4, Type: TypeCloze, Grading: grading.ModeAuto, Points: 2},
		{ID: group, Type: TypeGroup, Grading: grading.ModeNone, Points: 6,
			Config: json.RawMessage(`{"scoring":"best_k","best_k":2}`)},
		{ID: 6, ParentID: &group, Type: TypeResponse, Grading: grading.ModeAuto, Points: 1},
		{ID: 7, ParentID: &group, Type: TypeResponse, Grading: grading.ModeAuto, Points: 1},
		{ID: 8, ParentID: &group, Type: TypeResponse, Grading: grading.ModeAuto, Points: 1},
	}
	responses := []Response{
		{ItemID: 2, State: StateCorrect, PointsAwarded: ptr(1.0)},
		{ItemID: 4, State: StatePartial, PointsAwarded: ptr(1.0)},
		{ItemID: 6, State: StateCorrect, PointsAwarded: ptr(1.0)},
		{ItemID: 7, State: StateIncorrect, PointsAwarded: ptr(0.0)},
		{ItemID: 8, State: StateSaved}, // not graded yet
	}
	// 1 + 0 (task unanswered) + 1 + group best_k: 1 of 2 needed → 6 × ½ = 3.
	points, maxPoints, pending := Tally(items, responses)
	if points != 5 || maxPoints != 12 || pending != 0 {
		t.Fatalf("Tally = %v / %v pending %d, want 5 / 12 pending 0", points, maxPoints, pending)
	}

	// A pending child holds the whole group at 0 and counts as pending.
	responses[4] = Response{ItemID: 8, State: StatePendingAI}
	points, maxPoints, pending = Tally(items, responses)
	if points != 2 || maxPoints != 12 || pending != 1 {
		t.Fatalf("Tally with pending child = %v / %v pending %d, want 2 / 12 pending 1", points, maxPoints, pending)
	}

	// Stored points above the item's value are capped.
	capped, _, _ := Tally([]Item{{ID: 1, Type: TypeResponse, Grading: grading.ModeAuto, Points: 1}},
		[]Response{{ItemID: 1, State: StateCorrect, PointsAwarded: ptr(5.0)}})
	if capped != 1 {
		t.Errorf("points must be capped at the item's value, got %v", capped)
	}
}

func TestUserSections(t *testing.T) {
	a := CourseAccess{CourseID: 3, Enrolled: []int{3, 9, 11}}
	if got := a.UserSections(); len(got) != 2 || got[0] != 9 || got[1] != 11 {
		t.Errorf("UserSections = %v", got)
	}
}

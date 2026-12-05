package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"glossias/src/pkg/database"
	"glossias/src/pkg/models"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestTeacherOutcome(t *testing.T) {
	state, points, err := teacherOutcome(2, ReviewVerdict{Verdict: "accept"})
	if err != nil || state != StateCorrect || points == nil || *points != 2 {
		t.Fatalf("accept = %s %v %v", state, points, err)
	}
	state, points, err = teacherOutcome(2, ReviewVerdict{Verdict: "reject"})
	if err != nil || state != StateIncorrect || points == nil || *points != 0 {
		t.Fatalf("reject = %s %v %v", state, points, err)
	}
	half := 1.0
	state, points, err = teacherOutcome(2, ReviewVerdict{Verdict: "partial", Points: &half})
	if err != nil || state != StatePartial || points == nil || *points != 1 {
		t.Fatalf("partial = %s %v %v", state, points, err)
	}
	too := 3.0
	if _, _, err := teacherOutcome(2, ReviewVerdict{Verdict: "partial", Points: &too}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("over points = %v", err)
	}
	if _, _, err := teacherOutcome(2, ReviewVerdict{Verdict: "maybe"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad verdict = %v", err)
	}
}

func TestAppendAcceptedSkipsCoveredSpellings(t *testing.T) {
	key := json.RawMessage(`{"accepted":["beta"],"rubric":"keep me"}`)
	next, grew, err := appendAccepted("en", nil, key, []string{"Beta"})
	if err != nil || grew {
		t.Fatalf("covered spelling grew=%v err=%v key=%s", grew, err, next)
	}
	next, grew, err = appendAccepted("en", nil, key, []string{"gamma"})
	if err != nil || !grew {
		t.Fatalf("new spelling grew=%v err=%v", grew, err)
	}
	var doc struct {
		Accepted []string `json:"accepted"`
		Rubric   string   `json:"rubric"`
	}
	if err := json.Unmarshal(next, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Accepted) != 2 || doc.Accepted[1] != "gamma" || doc.Rubric != "keep me" {
		t.Fatalf("key = %+v", doc)
	}
}

func TestPlanGradesRefusesToDropPoints(t *testing.T) {
	item := Item{
		ID: 4, WorksheetID: 1, Type: TypeResponse, Points: 2, Grading: GradingAuto,
		Config:    json.RawMessage(`{"language":"en"}`),
		AnswerKey: json.RawMessage(`{"accepted":["beta"]}`),
	}
	sheet := Worksheet{ID: 1, CourseID: 1, LanguageCode: "en", Settings: json.RawMessage(`{}`)}
	two := 2.0
	zero := 0.0
	responses := []Response{
		{UserID: "up", Value: json.RawMessage(`{"text":"beta"}`), State: StateIncorrect, PointsAwarded: &zero, VerdictSource: "auto"},
		{UserID: "down", Value: json.RawMessage(`{"text":"nope"}`), State: StateCorrect, PointsAwarded: &two, VerdictSource: "auto"},
	}
	plans, losses, err := planGrades(context.Background(), item, sheet, responses, nil, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(losses) != 1 || losses[0].UserID != "down" || losses[0].Before != 2 || losses[0].After != 0 {
		t.Fatalf("losses = %+v", losses)
	}
	var upgraded gradePlan
	for _, plan := range plans {
		if plan.userID == "up" {
			upgraded = plan
		}
	}
	if upgraded.state != StateCorrect || upgraded.points == nil || *upgraded.points != 2 {
		t.Fatalf("upgrade = %+v", upgraded)
	}

	plans, losses, err = planGrades(context.Background(), item, sheet, responses, []ReviewVerdict{{
		UserID: "down", Verdict: "accept", Feedback: "I'll allow it.",
	}}, false, nil)
	if err != nil || len(losses) != 0 {
		t.Fatalf("teacher accept losses = %+v err=%v", losses, err)
	}
	for _, plan := range plans {
		if plan.userID == "down" && (plan.state != StateCorrect || plan.event != "teacher_grade" || plan.feedback != "I'll allow it.") {
			t.Fatalf("teacher plan = %+v", plan)
		}
	}
}

// A second review call must not touch students graded by an earlier one.
// Regression: every ApplyReview re-ran the auto-grader on the whole class,
// sending teacher-accepted answers back to pending_teacher (as a point loss)
// and teacher-rejected AI answers back to pending_ai (silently).
func TestPlanGradesLeavesEarlierVerdictsAlone(t *testing.T) {
	two, zero := 2.0, 0.0
	sheet := Worksheet{ID: 1, CourseID: 1, LanguageCode: "en", Settings: json.RawMessage(`{}`)}
	for _, grading := range []string{GradingTeacher, GradingAI, GradingAutoThenAI} {
		item := Item{
			ID: 4, WorksheetID: 1, Type: TypeResponse, Points: 2, Grading: grading,
			Config:    json.RawMessage(`{"language":"en"}`),
			AnswerKey: json.RawMessage(`{"accepted":["beta"]}`),
		}
		responses := []Response{
			{UserID: "a", Value: json.RawMessage(`{"text":"alpha"}`), State: StateCorrect, PointsAwarded: &two, VerdictSource: "teacher"},
			{UserID: "r", Value: json.RawMessage(`{"text":"gamma"}`), State: StateIncorrect, PointsAwarded: &zero, VerdictSource: "teacher", Feedback: "wrong tense"},
			{UserID: "ai", Value: json.RawMessage(`{"text":"delta"}`), State: StateCorrect, PointsAwarded: &two, VerdictSource: "ai"},
			{UserID: "b", Value: json.RawMessage(`{"text":"epsilon"}`), State: StatePendingTeacher},
		}
		verdict := []ReviewVerdict{{UserID: "b", Verdict: "accept"}}
		for _, class := range []bool{false, true} {
			plans, losses, err := planGrades(context.Background(), item, sheet, responses, verdict, class, nil)
			if err != nil {
				t.Fatalf("%s class=%v: %v", grading, class, err)
			}
			if len(losses) != 0 {
				t.Fatalf("%s class=%v: losses = %+v", grading, class, losses)
			}
			if len(plans) != 1 || plans[0].userID != "b" || plans[0].state != StateCorrect {
				t.Fatalf("%s class=%v: plans = %+v, want only b", grading, class, plans)
			}
		}
		users, err := regradeCandidates(responses, verdict, false)
		if err != nil || len(users) != 1 || users[0] != "b" {
			t.Fatalf("%s: candidates = %v %v", grading, users, err)
		}
	}
}

func TestPromoteRequiresAccept(t *testing.T) {
	item := Item{Type: TypeResponse, Config: json.RawMessage(`{"language":"en"}`), AnswerKey: json.RawMessage(`{"accepted":["a"]}`)}
	sheet := Worksheet{LanguageCode: "en", Settings: json.RawMessage(`{}`)}
	responses := []Response{{UserID: "s", Value: json.RawMessage(`{"text":"bee"}`)}}
	_, _, err := promoteAnswers(item, sheet, responses, []ReviewVerdict{{
		UserID: "s", Verdict: "reject", Promote: true,
	}})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("promote+reject = %v", err)
	}
	changed, key, err := promoteAnswers(item, sheet, responses, []ReviewVerdict{{
		UserID: "s", Verdict: "accept", Promote: true,
	}})
	if err != nil || !changed {
		t.Fatalf("promote = %v %s %v", changed, key, err)
	}
	var doc struct {
		Accepted []string `json:"accepted"`
	}
	if err := json.Unmarshal(key, &doc); err != nil || len(doc.Accepted) != 2 || doc.Accepted[1] != "bee" {
		t.Fatalf("key = %s", key)
	}
}

func TestApplyReviewBatchesTheClass(t *testing.T) {
	mock := database.NewMockDBTX()
	SetDB(mock)
	models.SetDB(mock)
	t.Cleanup(func() {
		SetDB(struct{}{})
		models.SetDB(struct{}{})
	})
	points, err := numeric(2)
	if err != nil {
		t.Fatal(err)
	}
	zero, err := numeric(0)
	if err != nil {
		t.Fatal(err)
	}
	now := pgtype.Timestamptz{Time: time.Unix(1_700_000_000, 0).UTC(), Valid: true}
	itemRow := []any{
		int32(9), int32(4), pgtype.Int4{}, int32(1), "response", int32(1),
		[]byte(`{"language":"en"}`), []byte(`{"accepted":["alpha"]}`), points, "auto",
		[]string{}, pgtype.Int4{}, []string{}, pgtype.Timestamptz{},
	}
	mock.StubQuery("name: GetWorksheetItem :one", [][]any{itemRow}, nil)
	mock.StubQuery("name: GetWorksheet :one", [][]any{{
		int32(4), int32(3), "7.1", int32(7), int32(1), pgtype.Text{}, "en", pgtype.Int4{},
		pgtype.Numeric{}, "published", pgtype.Timestamptz{}, pgtype.Timestamptz{}, []byte(`{}`),
		int32(2), pgtype.Text{}, now, now,
	}}, nil)
	response := func(user, text, state string, pts pgtype.Numeric) []any {
		return []any{user, int32(9), "", int32(4), []byte(text), state, pgtype.Text{}, pgtype.Float4{}, pgtype.Text{}, pts, int32(1), now, pgtype.Timestamptz{}}
	}
	mock.StubQuery("name: ListWorksheetResponsesByItem", [][]any{
		response("student-a", `{"text":"beta"}`, StatePendingTeacher, pgtype.Numeric{}),
		response("student-b", `{"text":"no"}`, StatePendingTeacher, pgtype.Numeric{}),
	}, nil)
	score := func(user string) []any {
		return []any{user, int32(4), ScoreInProgress, zero, points, int32(1), pgtype.Timestamptz{}, now}
	}
	mock.StubQuery("name: LockWorksheetScoresForUsers", [][]any{score("student-a"), score("student-b")}, nil)
	mock.StubQuery("name: ListWorksheetItems", [][]any{itemRow}, nil)
	mock.StubQuery("name: ListWorksheetResponsesForUsers", [][]any{
		response("student-a", `{"text":"beta"}`, StateCorrect, points),
		response("student-b", `{"text":"no"}`, StateIncorrect, zero),
	}, nil)

	applied, err := ApplyReview(context.Background(), "teacher-1", 9, []ReviewVerdict{
		{UserID: "student-a", Verdict: "accept", Feedback: "Yes."},
		{UserID: "student-b", Verdict: "reject"},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	if applied.Graded != 2 || applied.Promoted {
		t.Fatalf("applied = %+v", applied)
	}
	if n := len(mock.Calls("UPDATE worksheet_responses")); n != 1 {
		t.Fatalf("verdict updates = %d, want 1 for the whole class", n)
	}
	if n := len(mock.Calls("INSERT INTO worksheet_scores")); n != 2 {
		t.Fatalf("score writes = %d, want the ensure and the upsert", n)
	}
	if n := len(mock.Calls("FOR UPDATE")); n != 1 {
		t.Fatalf("score locks = %d, want 1", n)
	}
	// Regression: answers were written before the score rows were locked,
	// the opposite order to the AI settle, which can deadlock.
	lockAt, writeAt := -1, -1
	for i, call := range mock.Calls("") {
		if lockAt < 0 && strings.Contains(call.SQL, "FOR UPDATE") {
			lockAt = i
		}
		if writeAt < 0 && strings.Contains(call.SQL, "UPDATE worksheet_responses") {
			writeAt = i
		}
	}
	if lockAt < 0 || writeAt < 0 || lockAt > writeAt {
		t.Fatalf("score lock at %d, answer write at %d: lock must come first", lockAt, writeAt)
	}
}

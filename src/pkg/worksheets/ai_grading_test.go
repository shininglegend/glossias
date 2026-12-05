package worksheets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"glossias/src/alerting"
	"glossias/src/pkg/database"
	"glossias/src/pkg/models"
	"glossias/src/pkg/worksheets/grading"

	"github.com/jackc/pgx/v5/pgtype"
)

type fakeWorksheetGrader struct {
	mu    sync.Mutex
	calls []models.WorksheetGradeRequest
	grade models.WorksheetGrade
	errs  []error
	n     int
}

func (f *fakeWorksheetGrader) GradeWorksheet(_ context.Context, req models.WorksheetGradeRequest) (models.WorksheetGrade, models.ProduceGradeTrace, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, req)
	var err error
	if len(f.errs) > 0 {
		err = f.errs[min(f.n, len(f.errs)-1)]
		f.n++
	}
	if err != nil {
		return models.WorksheetGrade{}, models.ProduceGradeTrace{Model: "fake", UserPrompt: req.StudentAnswer}, err
	}
	return f.grade, models.ProduceGradeTrace{Model: "fake", UserPrompt: req.StudentAnswer, RawResponse: `{"verdict":"correct"}`}, nil
}

func (f *fakeWorksheetGrader) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func newTestAIService(t *testing.T, grader models.WorksheetGrader) (*AIGradingService, *database.MockDBTX) {
	t.Helper()
	models.ResetGradingAPIStreak()
	mock := database.NewMockDBTX()
	mock.StubExecRows("state = 'pending_ai'", 1)
	// The score lock reads and rewrites this row around the verdict update.
	mock.StubQuery("worksheet_scores", [][]any{{
		"student-1", int32(3), "in_progress",
		pgtype.Numeric{}, pgtype.Numeric{}, int32(0),
		pgtype.Timestamptz{}, pgtype.Timestamptz{},
	}}, nil)
	SetDB(mock)
	t.Cleanup(func() {
		SetDB(struct{}{})
		models.SetAlerter(nil)
		models.ResetGradingAPIStreak()
	})
	return NewAIGradingService(grader, nil), mock
}

func responseJob(text string) aiJob {
	return aiJob{
		UserID: "student-1",
		Item: Item{
			ID:          7,
			WorksheetID: 3,
			Type:        "response",
			Points:      2,
			Grading:     grading.ModeAutoThenAI,
			Config:      json.RawMessage(`{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Who holds the cup?"}]}]},"language":"he","picture_facts":"A man holds a cup."}`),
			AnswerKey:   json.RawMessage(`{"accepted":["הָאִישׁ"],"reference":"הָאִישׁ","rubric":"Either order."}`),
		},
		Answer:   json.RawMessage(`{"text":` + jsonString(text) + `}`),
		Language: "he",
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func settleCalls(mock *database.MockDBTX) []database.MockCall {
	return mock.Calls("state = 'pending_ai'")
}

func TestDecide(t *testing.T) {
	cases := []struct {
		verdict string
		conf    float64
		state   string
		source  string
		points  bool
	}{
		{models.WorksheetVerdictCorrect, 0.8, StateCorrect, "ai", true},
		{models.WorksheetVerdictCorrect, 0.79, StatePendingTeacher, "", false},
		{models.WorksheetVerdictIncorrect, 1, StateIncorrect, "ai", true},
		{models.WorksheetVerdictIncorrect, 0.2, StatePendingTeacher, "", false},
		{models.WorksheetVerdictPartiallyCorrect, 0.99, StatePendingTeacher, "", false},
		{"other", 1, StatePendingTeacher, "", false},
	}
	for _, tc := range cases {
		state, source, points := decide(tc.verdict, tc.conf, 2)
		if state != tc.state || source != tc.source || (points != nil) != tc.points {
			t.Errorf("%s @ %.2f: got %s %q points=%v", tc.verdict, tc.conf, state, source, points)
		}
		if tc.state == StateCorrect && points != nil && *points != 2 {
			t.Errorf("correct points = %v", *points)
		}
		if tc.state == StateIncorrect && points != nil && *points != 0 {
			t.Errorf("incorrect points = %v", *points)
		}
	}
}

func TestNormalizedAnswerFoldsMarksAndOrder(t *testing.T) {
	pointed := responseJob("לֹא")
	plain := responseJob("לא")
	if normalizedAnswer(pointed) != normalizedAnswer(plain) || normalizedAnswer(plain) == "" {
		t.Fatalf("pointed %q plain %q", normalizedAnswer(pointed), normalizedAnswer(plain))
	}

	set := aiJob{
		Item:     Item{Type: "response", Config: json.RawMessage(`{"language":"en"}`)},
		Language: "en",
		Answer:   json.RawMessage(`{"items":["Beta","alpha"]}`),
	}
	other := set
	other.Answer = json.RawMessage(`{"items":["alpha","Beta"]}`)
	if normalizedAnswer(set) != normalizedAnswer(other) {
		t.Fatalf("set order should share a cache key: %q vs %q", normalizedAnswer(set), normalizedAnswer(other))
	}
}

func TestPlainTextAndParentFacts(t *testing.T) {
	got := plainText(json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello"},{"type":"text","text":"world"}]}]}`))
	if got != "Hello world" {
		t.Fatalf("plain text = %q", got)
	}
	job := responseJob("לא")
	job.Item.Config = json.RawMessage(`{"language":"he"}`)
	job.Parent = itemStimulus{PictureFacts: "Two panels. A negation circle is present.", PersonCue: "3fs", AnswerAsAddressed: true}
	stim := mergedStimulus(job)
	if stim.PictureFacts != job.Parent.PictureFacts || stim.PersonCue != "3fs" || !stim.AnswerAsAddressed {
		t.Fatalf("parent stimulus = %+v", stim)
	}
}

func TestAIGrading_ConfidentCorrect(t *testing.T) {
	grader := &fakeWorksheetGrader{grade: models.WorksheetGrade{Verdict: models.WorksheetVerdictCorrect, Confidence: 0.95, Feedback: "The man is holding it."}}
	svc, mock := newTestAIService(t, grader)

	svc.Enqueue([]aiJob{responseJob("האיש")})
	svc.Close()

	if grader.callCount() != 1 {
		t.Fatalf("grader calls = %d", grader.callCount())
	}
	req := grader.calls[0]
	if req.PictureFacts != "A man holds a cup." || !strings.Contains(req.Prompt, "Who holds the cup?") || !req.ExactMiss {
		t.Fatalf("request = %+v", req)
	}
	if req.SystemPrompt != models.DefaultWorksheetGradingSystemPrompt {
		t.Fatal("expected the built-in prompt when none is active")
	}
	calls := settleCalls(mock)
	if len(calls) != 1 {
		var sqls []string
		for _, c := range mock.Calls("") {
			sqls = append(sqls, c.SQL)
		}
		t.Fatalf("settles = %d; all SQL:\n%s", len(calls), strings.Join(sqls, "\n---\n"))
	}
	if calls[0].Args[0] != StateCorrect || calls[0].Args[1] != "ai" || calls[0].Args[4] != "2" {
		t.Fatalf("settle args = %#v", calls[0].Args)
	}
	if len(mock.Calls("INSERT INTO worksheet_grading_log")) != 1 {
		t.Fatal("expected a grading log row")
	}
	if len(mock.Calls("INSERT INTO worksheet_ai_verdicts")) != 1 {
		t.Fatal("expected the verdict to be cached")
	}
	if len(mock.Calls("INSERT INTO worksheet_events")) != 1 {
		t.Fatal("expected an ai_grade event")
	}
}

func TestAIGrading_PartialAndLowConfidenceGoToTeacher(t *testing.T) {
	for _, grade := range []models.WorksheetGrade{
		{Verdict: models.WorksheetVerdictPartiallyCorrect, Confidence: 0.99, Feedback: "Half."},
		{Verdict: models.WorksheetVerdictCorrect, Confidence: 0.4, Feedback: "Unsure."},
	} {
		grader := &fakeWorksheetGrader{grade: grade}
		svc, mock := newTestAIService(t, grader)
		svc.Enqueue([]aiJob{responseJob("האיש")})
		svc.Close()
		calls := settleCalls(mock)
		if len(calls) != 1 || calls[0].Args[0] != StatePendingTeacher || calls[0].Args[1] != "" || calls[0].Args[4] != "" {
			t.Fatalf("%s @ %.2f settle = %#v", grade.Verdict, grade.Confidence, calls)
		}
	}
}

func TestAIGrading_CacheSkipsTheModel(t *testing.T) {
	grader := &fakeWorksheetGrader{grade: models.WorksheetGrade{Verdict: models.WorksheetVerdictIncorrect, Confidence: 1}}
	svc, mock := newTestAIService(t, grader)
	job := responseJob("האיש")
	mock.StubQuery("FROM worksheet_ai_verdicts", [][]any{{
		int32(job.Item.ID),
		"",
		normalizedAnswer(job),
		models.WorksheetVerdictIncorrect,
		pgtype.Float4{Float32: 0.9, Valid: true},
		pgtype.Text{String: "Not quite.", Valid: true},
		pgtype.Int4{Int32: 1, Valid: true},
	}}, nil)

	svc.Enqueue([]aiJob{job})
	svc.Close()

	if grader.callCount() != 0 {
		t.Fatalf("cache hit called the model %d times", grader.callCount())
	}
	calls := settleCalls(mock)
	if len(calls) != 1 || calls[0].Args[0] != StateIncorrect || calls[0].Args[1] != "ai" || calls[0].Args[4] != "0" {
		t.Fatalf("settle args = %#v", calls[0].Args)
	}
	if len(mock.Calls("INSERT INTO worksheet_grading_log")) != 0 {
		t.Fatal("a cache hit is not a model call and is not logged as one")
	}
}

func TestAIGrading_APIFailureRoutesToTeacherAndAlerts(t *testing.T) {
	a := &recordingAlerter{}
	models.SetAlerter(a)
	down := &models.GradingAPIError{StatusCode: 503, Err: errors.New("overloaded")}
	grader := &fakeWorksheetGrader{errs: []error{down}}
	svc, mock := newTestAIService(t, grader)

	svc.Enqueue([]aiJob{responseJob("האיש")})
	svc.Close()
	if len(a.raisedFor(models.GradingIncidentKey)) != 0 {
		t.Fatal("one API failure must not raise")
	}

	svc.Enqueue([]aiJob{responseJob("אחר")})
	svc.Close()
	raised := a.raisedFor(models.GradingIncidentKey)
	if len(raised) != 1 || !strings.Contains(raised[0].Summary, "teacher") || !strings.Contains(raised[0].Summary, "503") {
		t.Fatalf("incident = %+v", raised)
	}
	calls := settleCalls(mock)
	if len(calls) != 2 || calls[0].Args[0] != StatePendingTeacher || calls[1].Args[0] != StatePendingTeacher {
		t.Fatalf("settle args = %#v", calls)
	}

	grader.mu.Lock()
	grader.errs = []error{nil}
	grader.grade = models.WorksheetGrade{Verdict: models.WorksheetVerdictCorrect, Confidence: 0.9, Feedback: "Yes."}
	grader.mu.Unlock()
	svc.Enqueue([]aiJob{responseJob("טוב")})
	svc.Close()
	if a.resolvedFor(models.GradingIncidentKey) != 1 {
		t.Fatalf("resolved = %d", a.resolvedFor(models.GradingIncidentKey))
	}
}

func TestAIGrading_RejectedKeyRaisesImmediately(t *testing.T) {
	a := &recordingAlerter{}
	models.SetAlerter(a)
	denied := &models.GradingAPIError{StatusCode: 401, Err: errors.New("invalid x-api-key")}
	svc, _ := newTestAIService(t, &fakeWorksheetGrader{errs: []error{denied}})

	svc.Enqueue([]aiJob{responseJob("האיש")})
	svc.Close()
	raised := a.raisedFor(models.GradingIncidentKey)
	if len(raised) != 1 || !strings.Contains(raised[0].Title, "401") || !strings.Contains(raised[0].Summary, "ANTHROPIC_API_KEY") {
		t.Fatalf("incident = %+v", raised)
	}
}

func TestAIGrading_VerdictProblemsDoNotAlert(t *testing.T) {
	a := &recordingAlerter{}
	models.SetAlerter(a)
	svc, mock := newTestAIService(t, &fakeWorksheetGrader{errs: []error{errors.New("grading request refused by the model")}})

	for range models.GradingErrorStreakLimit + 1 {
		svc.Enqueue([]aiJob{responseJob("האיש")})
	}
	svc.Close()
	if len(a.raisedFor(models.GradingIncidentKey)) != 0 {
		t.Fatalf("raised = %+v", a.raisedFor(models.GradingIncidentKey))
	}
	if calls := settleCalls(mock); len(calls) != models.GradingErrorStreakLimit+1 {
		t.Fatalf("teacher routes = %d", len(calls))
	}
}

func TestAIGrading_QuotaRoutesToTeacherWithoutCalling(t *testing.T) {
	grader := &fakeWorksheetGrader{grade: models.WorksheetGrade{Verdict: models.WorksheetVerdictCorrect, Confidence: 1, Feedback: "Yes."}}
	svc, mock := newTestAIService(t, grader)
	frozen := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return frozen }
	userID := fmt.Sprintf("quota-%d", time.Now().UnixNano())
	jobs := make([]aiJob, 41)
	for i := range jobs {
		jobs[i] = responseJob("האיש")
		jobs[i].UserID = userID
		jobs[i].Item.ID = 7
	}
	svc.Enqueue(jobs)
	svc.Close()
	if grader.callCount() != 40 {
		t.Fatalf("model calls = %d, want 40", grader.callCount())
	}
	var teachers int
	for _, call := range settleCalls(mock) {
		if call.Args[0] == StatePendingTeacher {
			teachers++
		}
	}
	if teachers != 1 {
		t.Fatalf("quota routes = %d, want 1", teachers)
	}
}

func TestAIGrading_NilServiceIsSafe(t *testing.T) {
	var svc *AIGradingService
	svc.Enqueue([]aiJob{responseJob("האיש")})
	svc.Close()
	enqueueAI("student-1", session{}, nil, nil, []ItemOutcome{{ItemID: 1, State: StatePendingAI}})
}

type recordingAlerter struct {
	mu       sync.Mutex
	raised   []alerting.Incident
	resolved []string
}

func (a *recordingAlerter) Raise(_ context.Context, inc alerting.Incident) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.raised = append(a.raised, inc)
}

func (a *recordingAlerter) Resolve(_ context.Context, key, _ string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.resolved = append(a.resolved, key)
}

func (a *recordingAlerter) raisedFor(key string) []alerting.Incident {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []alerting.Incident
	for _, inc := range a.raised {
		if inc.Key == key {
			out = append(out, inc)
		}
	}
	return out
}

func (a *recordingAlerter) resolvedFor(key string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := 0
	for _, got := range a.resolved {
		if got == key {
			n++
		}
	}
	return n
}

// Regression: the settle matched only user, item, and state, so a verdict for
// an older answer could land on a newer one, and it was cached even when it
// matched no row.
func TestAIGrading_StaleVerdictIsNotAppliedOrCached(t *testing.T) {
	grader := &fakeWorksheetGrader{grade: models.WorksheetGrade{Verdict: models.WorksheetVerdictCorrect, Confidence: 0.95}}
	svc, mock := newTestAIService(t, grader)
	mock.StubExecRows("state = 'pending_ai'", 0) // the answer changed meanwhile
	job := responseJob("האיש")
	svc.Enqueue([]aiJob{job})
	svc.Close()
	calls := settleCalls(mock)
	if len(calls) != 1 {
		t.Fatalf("settles = %d", len(calls))
	}
	if !strings.Contains(calls[0].SQL, "AND value = ") || !slicesContainsArg(calls[0].Args, string(job.Answer)) {
		t.Fatalf("settle is not tied to the graded answer: %s %#v", calls[0].SQL, calls[0].Args)
	}
	if n := len(mock.Calls("INSERT INTO worksheet_ai_verdicts")); n != 0 {
		t.Fatalf("stale verdict cached %d times", n)
	}
}

func slicesContainsArg(args []any, want string) bool {
	for _, arg := range args {
		if fmt.Sprint(arg) == want {
			return true
		}
	}
	return false
}

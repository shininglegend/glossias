package models

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"glossias/src/alerting"

	"golang.org/x/time/rate"
)

// ProduceGradingService grades submissions in the background after they are
// stored (SUMMER_2026.md T13). The student never waits on it and never sees a
// grading failure: on any error the submission simply stays ungraded
// (ai_score NULL) and the Score page treats it as pending.
//
// Because every grade is a paid API call, the service enforces a per-user
// quota on top of the global per-IP rate limiter. Over quota, the attempt is
// still stored — it just isn't graded — so a runaway client cannot run up the
// bill and a legitimate student is never blocked from finishing the phase.
type ProduceGradingService struct {
	grader ProduceGrader
	log    *slog.Logger
	quota  *userQuota

	// apiErrors counts consecutive calls that never reached a verdict. At
	// GradingErrorStreakLimit (or at once for a rejected key) an incident is
	// raised through the process-wide alerter; the next answer from the
	// model resolves it. Verdict problems and quota refusals do not count.
	// Produce and worksheet grading share this streak: one Claude outage,
	// one ai_grading incident.
	apiErrors *failureStreak

	// sem bounds concurrent grading calls so a burst of submissions cannot
	// open an unbounded number of API connections.
	sem chan struct{}
	// wg lets Close wait for in-flight grades (tests and graceful shutdown).
	wg sync.WaitGroup

	// timeout bounds one grading job, independent of any HTTP request.
	timeout time.Duration
	// now is swappable for tests.
	now func() time.Time
}

// Per-user grading quota: comfortably above legitimate use (two segments per
// story, one attempt each) while capping the cost one account can incur.
const (
	gradingPerMinute       = 10
	gradingPerDay          = 50
	gradingMaxConcurrent   = 4
	gradingJobTimeout      = 90 * time.Second
	gradingQuotaIdleExpiry = 48 * time.Hour
	// gradingStoreTimeout bounds each database write made after the model
	// call, independent of the job context (which may have expired).
	gradingStoreTimeout = 5 * time.Second

	// A worksheet check can grade every item on the sheet at once, so the
	// per-minute cap sits above one worksheet. The daily cap still bounds
	// what one account can spend.
	worksheetGradingPerMinute = 40
	worksheetGradingPerDay    = 200
)

// worksheetGradingQuota is separate from the Produce quota: the two features
// share the API and the ai_grading alert, and each has its own budget.
var worksheetGradingQuota = newUserQuota(worksheetGradingPerMinute, worksheetGradingPerDay, gradingQuotaIdleExpiry)

// AllowWorksheetGrading reports whether this user may spend one worksheet
// grading call right now.
func AllowWorksheetGrading(userID string, now time.Time) bool {
	return worksheetGradingQuota.allow(userID, now)
}

// ErrGradingQuotaExceeded is recorded in produce_grading_log when a submission
// was left ungraded because the user was over the per-user grading quota.
var ErrGradingQuotaExceeded = errors.New("grading quota exceeded for user; submission not sent to the model")

// GradingErrorStreakLimit is how many consecutive grading calls must fail at
// the API level before an incident is raised. The SDK already retries each
// call twice, so one failure here is already a persistent one; two in a row
// rules out a single unlucky call. The cohort is small, so a higher limit
// would mean a long wait for the page. A rejected key (401/403) raises on
// the first failure: it never clears alone.
const GradingErrorStreakLimit = 2

// GradingIncidentKey is the alerting.Incident key for a grading outage.
const GradingIncidentKey = "ai_grading"

// NewProduceGradingService wires a grader into the background pipeline.
func NewProduceGradingService(grader ProduceGrader, logger *slog.Logger) *ProduceGradingService {
	return &ProduceGradingService{
		grader:    grader,
		log:       logger,
		quota:     newUserQuota(gradingPerMinute, gradingPerDay, gradingQuotaIdleExpiry),
		apiErrors: &gradingAPIErrors,
		sem:       make(chan struct{}, gradingMaxConcurrent),
		timeout:   gradingJobTimeout,
		now:       time.Now,
	}
}

// Enqueue schedules grading of a freshly stored submission. It returns
// immediately; the caller has already answered the student.
//
// Segment supplies the Hebrew, the reference English and the grammar point. A nil service
// (grading disabled) is safe to call.
func (s *ProduceGradingService) Enqueue(userID string, submission ProduceSubmission, segment ProduceSegment) {
	if s == nil {
		// Grading disabled: stamp it so the student is not left waiting.
		_ = MarkProduceGradingFailed(context.Background(), submission.ID)
		return
	}
	if !s.quota.allow(userID, s.now()) {
		s.log.Warn("Produce grading quota exceeded; leaving submission ungraded",
			"userID", userID, "submissionID", submission.ID)
		// No model call, but the log must still account for the submission:
		// an ungraded attempt with no row is indistinguishable from a lost one.
		ctx, cancel := context.WithTimeout(context.Background(), gradingStoreTimeout)
		defer cancel()
		s.logGrading(ctx, ProduceGradingLogEntry{Submission: submission, Segment: segment, Err: ErrGradingQuotaExceeded})
		s.markFailed(submission.ID)
		return
	}

	s.wg.Go(func() {
		s.sem <- struct{}{}
		defer func() { <-s.sem }()

		ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
		defer cancel()
		if err := s.grade(ctx, submission, segment); err != nil {
			// Fail open: log, leave ai_score NULL, stamp graded_at as failed.
			s.log.Error("Produce grading failed; submission left ungraded",
				"error", err, "userID", userID, "submissionID", submission.ID, "segmentID", segment.ID)
			s.markFailed(submission.ID)
		}
	})
}

func (s *ProduceGradingService) markFailed(submissionID int) {
	ctx, cancel := context.WithTimeout(context.Background(), gradingStoreTimeout)
	defer cancel()
	if err := MarkProduceGradingFailed(ctx, submissionID); err != nil {
		s.log.Error("Failed to mark produce grading as failed", "error", err, "submissionID", submissionID)
	}
}

// logGrading appends to produce_grading_log, best-effort: a failure to log
// is reported and never fails the grade.
func (s *ProduceGradingService) logGrading(ctx context.Context, e ProduceGradingLogEntry) {
	if err := LogProduceGrading(ctx, e); err != nil {
		s.log.Error("Failed to write produce grading log", "error", err, "submissionID", e.Submission.ID)
	}
}

// Close waits for in-flight grading to finish.
func (s *ProduceGradingService) Close() {
	if s == nil {
		return
	}
	s.wg.Wait()
}

// grade produces and stores the verdict for one submission, and records the
// whole exchange in produce_grading_log whatever the outcome. Logging is
// best-effort: a failure to log never fails the grade.
func (s *ProduceGradingService) grade(ctx context.Context, submission ProduceSubmission, segment ProduceSegment) error {
	grade, trace, promptID, err := s.gradeAttempt(ctx, submission, segment)

	// The job context bounds the model call and is often already expired
	// here: a call that ran out the clock is the usual failure, and the row
	// recording it is the one most worth keeping. Writing it on the dead
	// context silently lost those rows, so the stores get their own deadline.
	storeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), gradingStoreTimeout)
	defer cancel()

	s.logGrading(storeCtx, ProduceGradingLogEntry{
		Submission: submission,
		Segment:    segment,
		Grade:      grade,
		Trace:      trace,
		PromptID:   promptID,
		Err:        err,
	})

	if err != nil {
		return err
	}
	if err := GradeProduceSubmission(storeCtx, submission.ID, grade.Score, grade.Feedback); err != nil {
		return errors.Join(errors.New("store grade"), err)
	}
	return nil
}

// gradeAttempt decides the grade. A blank attempt (the timer ran out before
// the student wrote anything) is graded locally — there is nothing for the
// model to assess and no reason to pay for the call — and has an empty trace.
//
// The returned prompt ID is the produce_grading_prompts version the call ran
// with, or 0 for the built-in default (no version readable, or no call made).
func (s *ProduceGradingService) gradeAttempt(ctx context.Context, submission ProduceSubmission, segment ProduceSegment) (ProduceGrade, ProduceGradeTrace, int, error) {
	if strings.TrimSpace(submission.StudentText) == "" {
		return emptyAttemptGrade, ProduceGradeTrace{}, 0, nil
	}

	// The active prompt is read per run so an edit on the System page takes
	// effect immediately. Falling back to the default keeps grading alive if
	// the table is unreadable; the log then shows prompt_id NULL.
	prompt, err := GetActiveProduceGradingPrompt(ctx)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			s.log.Warn("Could not read active grading prompt; using built-in default", "error", err)
		}
		prompt = defaultGradingPrompt()
	}

	req := ProduceGradeRequest{
		SystemPrompt:     prompt.Text,
		ReferenceEnglish: segment.ReferenceEnglish,
		HebrewText:       segment.HebrewText,
		StudentText:      submission.StudentText,
		GrammarPointName: segment.GrammarPointName,
	}
	if segment.GrammarPointID != nil {
		// The description gives the model the author's framing of the point;
		// it is context, not a requirement, so a lookup failure is not fatal.
		if gp, err := GetGrammarPoint(ctx, *segment.GrammarPointID); err == nil && gp != nil {
			req.GrammarPointDescription = gp.Description
			if req.GrammarPointName == "" {
				req.GrammarPointName = gp.Name
			}
		}
	}

	grade, trace, err := s.grader.GradeProduce(ctx, req)
	s.noteAPIOutcome(ctx, err)
	return grade, trace, prompt.ID, err
}

// gradingAPIErrors is the one Claude-API failure streak for Produce and
// worksheet grading. A success from either proves the API is up.
var gradingAPIErrors failureStreak

// ResetGradingAPIStreak zeroes the shared streak. Tests call it so one case
// cannot leak into the next.
func ResetGradingAPIStreak() { gradingAPIErrors = failureStreak{} }

// NoteGradingAPIOutcome records one grading call on the shared streak and
// raises or resolves the ai_grading incident. A nil error, a refusal, a
// cut-off, or an unparseable verdict means the model answered. Quota
// refusals must not be passed here. log may be nil.
func NoteGradingAPIOutcome(ctx context.Context, log *slog.Logger, err error) {
	if log == nil {
		log = slog.Default()
	}
	noteGradingAPIOutcome(ctx, &gradingAPIErrors, err, log)
}

// noteAPIOutcome feeds one Produce call's result to the shared detector.
func (s *ProduceGradingService) noteAPIOutcome(ctx context.Context, err error) {
	NoteGradingAPIOutcome(ctx, s.log, err)
}

// noteGradingAPIOutcome is the outage detector. Any outcome other than a
// GradingAPIError means the model answered, even if the verdict was
// unusable, and proves the API is up.
func noteGradingAPIOutcome(ctx context.Context, streak *failureStreak, err error, log *slog.Logger) {
	var apiErr *GradingAPIError
	if !errors.As(err, &apiErr) {
		if streak.reset() {
			log.InfoContext(ctx, "AI grading recovered; resolving incident")
			if a := currentAlerter(); a != nil {
				a.Resolve(ctx, GradingIncidentKey, "a grading call reached the model")
			}
		}
		return
	}

	n := streak.fail()
	if n < GradingErrorStreakLimit && !apiErr.Permanent() {
		log.WarnContext(ctx, "Claude API call failed", "streak", n,
			"raise_at", GradingErrorStreakLimit, "status", apiErr.StatusCode, "error", err)
		return
	}
	if !streak.report() {
		// Already raised for this outage; the caller's ERROR line keeps
		// recording each failure.
		return
	}
	inc := gradingIncident(n, apiErr)
	log.ErrorContext(ctx, "AI grading failing; raising incident",
		"streak", n, "status", apiErr.StatusCode, "permanent", apiErr.Permanent(), "error", err)
	if a := currentAlerter(); a != nil {
		a.Raise(ctx, inc)
	}
}

// gradingIncident is what the on-call reader sees for a grading outage.
func gradingIncident(streak int, apiErr *GradingAPIError) alerting.Incident {
	inc := alerting.Incident{
		Key:    GradingIncidentKey,
		Title:  "AI grading failing",
		Detail: fmt.Sprintf("last error: %v", apiErr),
	}
	switch {
	case apiErr.Permanent():
		inc.Title = fmt.Sprintf("AI grading key rejected (HTTP %d)", apiErr.StatusCode)
		inc.Summary = "The Claude API rejected ANTHROPIC_API_KEY; Produce submissions are stored ungraded and worksheet answers wait on the teacher until the key is fixed."
	case apiErr.StatusCode != 0:
		inc.Summary = fmt.Sprintf("%d consecutive Claude API calls failed (last HTTP %d); Produce submissions are stored ungraded and worksheet answers wait on the teacher.", streak, apiErr.StatusCode)
	default:
		inc.Summary = fmt.Sprintf("%d consecutive Claude API calls failed to complete; Produce submissions are stored ungraded and worksheet answers wait on the teacher.", streak)
	}
	return inc
}

// emptyAttemptGrade is stored for blank submissions without an API call.
var emptyAttemptGrade = ProduceGrade{
	Score:    0,
	Feedback: "Nothing was written before the time ran out — next time, get a few words down early and build from there.",
}

// userQuota is a per-user limiter: a token bucket for the per-minute rate plus
// a rolling daily count. Idle users are evicted so the map cannot grow without
// bound (the leak developer_review.md #2 describes in the IP limiter).
type userQuota struct {
	mu         sync.Mutex
	perMinute  int
	perDay     int
	idleExpiry time.Duration
	users      map[string]*userQuotaEntry
	lastSweep  time.Time
}

type userQuotaEntry struct {
	minute   *rate.Limiter
	day      time.Time // UTC date the daily count belongs to
	dayCount int
	lastSeen time.Time
}

func newUserQuota(perMinute, perDay int, idleExpiry time.Duration) *userQuota {
	return &userQuota{
		perMinute:  perMinute,
		perDay:     perDay,
		idleExpiry: idleExpiry,
		users:      make(map[string]*userQuotaEntry),
	}
}

// allow consumes one grading slot for the user if both limits permit.
func (q *userQuota) allow(userID string, now time.Time) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.sweepLocked(now)

	e, ok := q.users[userID]
	if !ok {
		e = &userQuotaEntry{
			minute: rate.NewLimiter(rate.Every(time.Minute/time.Duration(q.perMinute)), q.perMinute),
		}
		q.users[userID] = e
	}
	e.lastSeen = now

	today := now.UTC().Truncate(24 * time.Hour)
	if !e.day.Equal(today) {
		e.day = today
		e.dayCount = 0
	}
	if e.dayCount >= q.perDay {
		return false
	}
	if !e.minute.AllowN(now, 1) {
		return false
	}
	e.dayCount++
	return true
}

// sweepLocked drops users not seen for idleExpiry, at most once a minute.
func (q *userQuota) sweepLocked(now time.Time) {
	if now.Sub(q.lastSweep) < time.Minute {
		return
	}
	q.lastSweep = now
	for id, e := range q.users {
		if now.Sub(e.lastSeen) > q.idleExpiry {
			delete(q.users, id)
		}
	}
}

// size reports tracked users, for tests.
func (q *userQuota) size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.users)
}

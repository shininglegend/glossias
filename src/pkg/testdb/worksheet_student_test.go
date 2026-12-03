//go:build integration

package testdb

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"glossias/src/pkg/models"
	"glossias/src/pkg/testdb/seed"
	"glossias/src/pkg/worksheets"
)

// studentSheet finds the published worksheet in the first paid course and
// its items by type.
type studentSheet struct {
	ref      seed.WorksheetRef
	response int // auto-graded response, key "bah"
	task     int
	duration int
	child    int // auto_then_ai response inside a group, no key
	sel      int // select item, target unit 0 under label "form"
	draft    seed.WorksheetRef
}

func findStudentSheet(t *testing.T, f *Fixture) studentSheet {
	t.Helper()
	var s studentSheet
	for _, ref := range f.Data.Worksheets {
		if ref.CourseID != f.Data.PaidCourses[0] {
			continue
		}
		if ref.Status == "published" {
			s.ref = ref
		} else {
			s.draft = ref
		}
	}
	if s.ref.ID == 0 || s.draft.ID == 0 {
		t.Fatal("seed lacks a published and a draft worksheet in the first paid course")
	}
	items, err := worksheets.ListItems(context.Background(), s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		switch {
		case it.ID == s.ref.ResponseItemID:
			s.response = it.ID
		case it.Type == worksheets.TypeTask:
			s.task = it.ID
		case it.Type == worksheets.TypeDuration:
			s.duration = it.ID
		case it.Type == worksheets.TypeResponse && it.ParentID != nil:
			s.child = it.ID
		case it.Type == worksheets.TypeSelect:
			s.sel = it.ID
		}
	}
	if s.response == 0 || s.task == 0 || s.duration == 0 || s.child == 0 || s.sel == 0 {
		t.Fatalf("seeded sheet is missing an item type: %+v", s)
	}
	return s
}

func answer(id int, v string) worksheets.Answer {
	return worksheets.Answer{ItemID: id, Value: json.RawMessage(v)}
}

func outcomeFor(t *testing.T, out worksheets.GradeOutcome, id int) worksheets.ItemOutcome {
	t.Helper()
	for _, o := range out.Items {
		if o.ItemID == id {
			return o
		}
	}
	t.Fatalf("item %d not graded: items %+v skipped %+v", id, out.Items, out.Skipped)
	return worksheets.ItemOutcome{}
}

func skippedFor(out worksheets.GradeOutcome, id int) string {
	for _, s := range out.Skipped {
		if s.ItemID == id {
			return s.Reason
		}
	}
	return ""
}

func TestStudentWorksheetFlow(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	now := time.Now()
	s := findStudentSheet(t, f)
	user := f.Data.Students[seed.KindPaid][0] // seeded with a saved "bah" on the response item

	// Opening hides every key and shows the saved answer.
	sheet, err := worksheets.OpenForStudent(ctx, user, s.ref.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range sheet.Items {
		if len(it.AnswerKey) > 0 {
			t.Fatalf("key for item %d released before any check", it.ID)
		}
	}
	if !sheet.Window.Open || sheet.Settings.ChecksPerItem != 1 || sheet.Settings.Feedback != worksheets.FeedbackPerItem {
		t.Fatalf("window %+v settings %+v", sheet.Window, sheet.Settings)
	}

	// Check the saved answer: right, key released, one point.
	out, err := worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.response}, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	got := outcomeFor(t, out, s.response)
	if got.State != worksheets.StateCorrect || got.Points == nil || *got.Points != 1 || len(got.AnswerKey) == 0 {
		t.Fatalf("checked response = %+v", got)
	}
	if out.Score.Points != 1 || out.Score.MaxPoints != 5 || out.Score.Status != worksheets.ScoreInProgress {
		t.Fatalf("score after first check = %+v", out.Score)
	}

	// A settled answer can't be checked again or overwritten.
	out, err = worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.response, s.task, 999999}, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if skippedFor(out, s.response) != "locked" || skippedFor(out, s.task) != "not_checkable" || skippedFor(out, 999999) != "unknown_item" {
		t.Fatalf("skipped = %+v", out.Skipped)
	}
	saved, err := worksheets.AutosaveForStudent(ctx, user, s.ref.ID, []worksheets.Answer{answer(s.response, `{"text":"pah"}`)}, now)
	if err != nil || len(saved.Locked) != 1 || saved.Locked[0] != s.response {
		t.Fatalf("autosave over a settled answer = %+v, %v", saved, err)
	}

	// Save and check in one request: the select is right, the keyless
	// group child waits for the AI tier and counts as pending.
	out, err = worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.sel, s.child}, []worksheets.Answer{
		answer(s.sel, `{"selections":[{"label":"form","unit":0}]}`),
		answer(s.child, `{"text":"לֹא"}`),
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if o := outcomeFor(t, out, s.sel); o.State != worksheets.StateCorrect {
		t.Fatalf("select = %+v", o)
	}
	if o := outcomeFor(t, out, s.child); o.State != worksheets.StatePendingAI || o.Points != nil {
		t.Fatalf("group child = %+v", o)
	}
	if out.Score.Points != 2 || out.Score.PendingCount != 1 {
		t.Fatalf("score after second check = %+v", out.Score)
	}

	// Completion items are scored on submit.
	if _, err := worksheets.AutosaveForStudent(ctx, user, s.ref.ID, []worksheets.Answer{
		answer(s.task, `{"checked":[true]}`),
		answer(s.duration, `{"minutes":1,"seconds":5}`),
	}, now); err != nil {
		t.Fatal(err)
	}
	out, err = worksheets.SubmitForStudent(ctx, user, s.ref.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if out.Score.Status != worksheets.ScoreSubmitted || out.Score.Points != 4 || out.Score.MaxPoints != 5 || out.Score.SubmittedAt == nil {
		t.Fatalf("score after submit = %+v", out.Score)
	}

	// After submitting, nothing changes and every key is released.
	if _, err := worksheets.AutosaveForStudent(ctx, user, s.ref.ID, []worksheets.Answer{answer(s.task, `{"checked":[false]}`)}, now); !errors.Is(err, worksheets.ErrAlreadySubmitted) {
		t.Fatalf("save after submit = %v", err)
	}
	if _, err := worksheets.SubmitForStudent(ctx, user, s.ref.ID, now); !errors.Is(err, worksheets.ErrAlreadySubmitted) {
		t.Fatalf("second submit = %v", err)
	}
	sheet, err = worksheets.OpenForStudent(ctx, user, s.ref.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range sheet.Items {
		if (it.ID == s.response || it.ID == s.sel) && len(it.AnswerKey) == 0 {
			t.Fatalf("key for item %d not released after submit", it.ID)
		}
	}
	if sheet.Score == nil || sheet.Score.Status != worksheets.ScoreSubmitted {
		t.Fatalf("opened score = %+v", sheet.Score)
	}

	list, err := worksheets.ListForStudent(ctx, user, s.ref.CourseID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != s.ref.ID || list[0].Status != worksheets.ScoreSubmitted || list[0].Points != 4 {
		t.Fatalf("list = %+v (drafts must not appear)", list)
	}
}

func TestStudentWorksheetRetryWithChecksLeft(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	now := time.Now()
	s := findStudentSheet(t, f)
	paid := f.Data.Students[seed.KindPaid]
	if len(paid) < 2 {
		t.Skip("needs a second paid student")
	}
	user := paid[1]

	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	sheet.Settings = json.RawMessage(`{"feedback":"per_item","checks_per_item":2,"graded_marks":[]}`)
	if _, err := worksheets.UpdateWorksheet(ctx, sheet); err != nil {
		t.Fatal(err)
	}

	out, err := worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.response}, []worksheets.Answer{answer(s.response, `{"text":"pah"}`)}, now)
	if err != nil {
		t.Fatal(err)
	}
	if o := outcomeFor(t, out, s.response); o.State != worksheets.StateIncorrect || o.ChecksLeft != 1 || len(o.AnswerKey) != 0 {
		t.Fatalf("first wrong check must keep the key hidden with a check left: %+v", o)
	}
	saved, err := worksheets.AutosaveForStudent(ctx, user, s.ref.ID, []worksheets.Answer{answer(s.response, `{"text":"bah"}`)}, now)
	if err != nil || len(saved.Locked) != 0 || saved.Saved[0].State != worksheets.StateSaved {
		t.Fatalf("retry autosave = %+v, %v", saved, err)
	}
	out, err = worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.response}, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if o := outcomeFor(t, out, s.response); o.State != worksheets.StateCorrect || o.ChecksLeft != 0 || len(o.AnswerKey) == 0 {
		t.Fatalf("second check = %+v", o)
	}
	if out.Score.Points != 1 {
		t.Fatalf("score after retry = %+v", out.Score)
	}
}

func TestStudentWorksheetAccess(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	now := time.Now()
	s := findStudentSheet(t, f)

	if _, err := worksheets.OpenForStudent(ctx, f.Data.Students[seed.KindUnenrolled][0], s.ref.ID, now); !errors.Is(err, worksheets.ErrNotFound) {
		t.Fatalf("unenrolled student = %v, want ErrNotFound", err)
	}
	if _, err := worksheets.OpenForStudent(ctx, f.Data.Students[seed.KindPaid][0], s.draft.ID, now); !errors.Is(err, worksheets.ErrNotFound) {
		t.Fatalf("draft = %v, want ErrNotFound", err)
	}
	if _, err := worksheets.ListForStudent(ctx, f.Data.Students[seed.KindUnenrolled][0], s.ref.CourseID, now); !errors.Is(err, worksheets.ErrNotFound) {
		t.Fatalf("unenrolled list = %v, want ErrNotFound", err)
	}

	unpaid := f.Data.Students[seed.KindUnpaid][0]
	if _, err := worksheets.OpenForStudent(ctx, unpaid, s.ref.ID, now); err != nil {
		t.Fatalf("paywall off: unpaid student = %v", err)
	}
	t.Setenv("PAYWALL_ENABLED", "true")
	var pay *models.PaymentRequiredError
	if _, err := worksheets.OpenForStudent(ctx, unpaid, s.ref.ID, now); !errors.As(err, &pay) || len(pay.PayableCourseIDs) == 0 {
		t.Fatalf("paywall on: unpaid student = %v, want PaymentRequiredError", err)
	}
	if _, err := worksheets.OpenForStudent(ctx, f.Data.Students[seed.KindPaid][0], s.ref.ID, now); err != nil {
		t.Fatalf("paywall on: paid student = %v", err)
	}
	if _, err := worksheets.OpenForStudent(ctx, f.Data.CourseAdmins[s.ref.CourseID], s.ref.ID, now); err != nil {
		t.Fatalf("paywall on: course admin = %v", err)
	}
}

func TestStudentWorksheetWindow(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	user := f.Data.Students[seed.KindPaid][0]
	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	opens := time.Now().Add(48 * time.Hour)
	sheet.AvailableFrom = &opens
	sheet.Settings = json.RawMessage(`{"feedback":"per_item","checks_per_item":1,"graded_marks":[],"late_policy":"closed"}`)
	if _, err := worksheets.UpdateWorksheet(ctx, sheet); err != nil {
		t.Fatal(err)
	}

	if _, err := worksheets.OpenForStudent(ctx, user, s.ref.ID, time.Now()); !errors.Is(err, worksheets.ErrNotOpen) {
		t.Fatalf("before open = %v, want ErrNotOpen", err)
	}
	if _, err := worksheets.OpenForStudent(ctx, f.Data.CourseAdmins[s.ref.CourseID], s.ref.ID, time.Now()); err != nil {
		t.Fatalf("admin before open = %v", err)
	}
	afterDue := sheet.DueAt.Add(time.Hour)
	if _, err := worksheets.AutosaveForStudent(ctx, user, s.ref.ID, []worksheets.Answer{answer(s.response, `{"text":"bah"}`)}, afterDue); !errors.Is(err, worksheets.ErrClosed) {
		t.Fatalf("after due with late_policy closed = %v, want ErrClosed", err)
	}
	open, err := worksheets.OpenForStudent(ctx, user, s.ref.ID, afterDue)
	if err != nil || !open.Window.Late || !open.Window.Closed {
		t.Fatalf("reading after due should work and say closed: %+v, %v", open.Window, err)
	}
}

func TestStudentWorksheetConcurrentChecksKeepScore(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	now := time.Now()
	s := findStudentSheet(t, f)
	user := f.Data.Students[seed.KindPaid][0]
	if _, err := worksheets.AutosaveForStudent(ctx, user, s.ref.ID, []worksheets.Answer{
		answer(s.sel, `{"selections":[{"label":"form","unit":0}]}`),
	}, now); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, id := range []int{s.response, s.sel} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{id}, nil, now)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	score, err := worksheets.GetScore(ctx, user, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	if score.Points != 2 {
		t.Fatalf("two concurrent right answers left a score of %v, want 2", score.Points)
	}
}

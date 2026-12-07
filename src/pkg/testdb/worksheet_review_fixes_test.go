//go:build integration

package testdb

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"glossias/src/pkg/testdb/seed"
	"glossias/src/pkg/worksheets"
)

const instructionConfig = `{"prompt":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Added in the test.","lang":"en"}]}]}}`

func responseOf(t *testing.T, userID string, worksheetID, itemID int) worksheets.Response {
	t.Helper()
	responses, err := worksheets.ListResponses(context.Background(), worksheetID, userID)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range responses {
		if r.ItemID == itemID && r.PartKey == "" {
			return r
		}
	}
	t.Fatalf("no response from %s on item %d", userID, itemID)
	return worksheets.Response{}
}

// Regression: a second teacher review on the same item re-ran the
// auto-grader on the whole class and sent the first student's accepted
// answer back to pending_teacher (refused as a point loss).
func TestReviewSecondVerdictKeepsTheFirst(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	paid := f.Data.Students[seed.KindPaid]
	if len(paid) < 2 {
		t.Skip("seed has fewer than two paid students")
	}
	a, b := paid[0], paid[1]
	for _, user := range []string{a, b} {
		if _, err := worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.child},
			[]worksheets.Answer{answer(s.child, `{"text":"the king went"}`)}, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := worksheets.ApplyReview(ctx, f.Data.SuperAdmin, s.child, []worksheets.ReviewVerdict{
		{UserID: a, Verdict: "accept", Feedback: "Good."},
	}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := worksheets.ApplyReview(ctx, f.Data.SuperAdmin, s.child, []worksheets.ReviewVerdict{
		{UserID: b, Verdict: "reject"},
	}, false); err != nil {
		t.Fatalf("second review: %v", err)
	}
	ra := responseOf(t, a, s.ref.ID, s.child)
	if ra.State != worksheets.StateCorrect || ra.VerdictSource != "teacher" || ra.Feedback != "Good." {
		t.Fatalf("first student's verdict changed: %+v", ra)
	}
	rb := responseOf(t, b, s.ref.ID, s.child)
	if rb.State != worksheets.StateIncorrect || rb.VerdictSource != "teacher" {
		t.Fatalf("second student = %+v", rb)
	}
}

// Regression: restoring a revision that still had a deleted item failed on
// the position index once a newer item reused the position, and a draft
// snapshot unpublished a live worksheet.
func TestRestoreUndoesADeleteAndKeepsStatus(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)

	before, err := worksheets.LoadEditor(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	// A snapshot of the published sheet as if it had been saved as a draft.
	snapSheet := before.Worksheet
	snapSheet.Status = worksheets.StatusDraft
	raw, err := json.Marshal(map[string]any{"worksheet": snapSheet, "items": before.Items})
	if err != nil {
		t.Fatal(err)
	}
	rev, err := worksheets.CreateRevision(ctx, worksheets.Revision{
		WorksheetID: s.ref.ID, Snapshot: raw, Reason: "restore", SavedBy: f.Data.SuperAdmin,
	})
	if err != nil {
		t.Fatal(err)
	}
	var last worksheets.Item
	for _, item := range before.Items {
		if item.ParentID == nil && item.Position > last.Position {
			last = item
		}
	}
	version := before.Worksheet.Version
	if err := worksheets.SoftDeleteItem(ctx, s.ref.ID, last.ID, version); err != nil {
		t.Fatal(err)
	}
	version++
	added, err := worksheets.CreateItem(ctx, worksheets.Item{
		WorksheetID: s.ref.ID, WorksheetVersion: version,
		Type: worksheets.TypeInstruction, Grading: worksheets.GradingNone,
		Config: json.RawMessage(instructionConfig),
	})
	if err != nil {
		t.Fatal(err)
	}
	version++
	if added.Position != last.Position {
		t.Fatalf("new item at %d, want the deleted item's position %d", added.Position, last.Position)
	}
	doc, err := worksheets.Restore(ctx, s.ref.ID, rev.ID, version, f.Data.SuperAdmin, false)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if doc.Worksheet.Status != worksheets.StatusPublished {
		t.Fatalf("restore changed status to %s", doc.Worksheet.Status)
	}
	if len(doc.Items) != len(before.Items) {
		t.Fatalf("items = %d, want %d", len(doc.Items), len(before.Items))
	}
	for _, item := range doc.Items {
		if item.ID == added.ID {
			t.Fatal("item added after the revision is still live")
		}
	}
	back := false
	for _, item := range doc.Items {
		if item.ID == last.ID && item.Position == last.Position {
			back = true
		}
	}
	if !back {
		t.Fatalf("deleted item %d not restored at %d: %+v", last.ID, last.Position, doc.Items)
	}
}

// Regression: raising a published item's points left answers already graded
// and the gradebook total at the old value.
func TestItemPointsChangeRegrades(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	user := f.Data.Students[seed.KindPaid][0] // a saved "bah" on the response item
	out, err := worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.response}, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	maxBefore := out.Score.MaxPoints
	item, err := worksheets.GetItem(ctx, s.response)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	item.Points = 2
	item.WorksheetVersion = sheet.Version
	if _, err := worksheets.UpdateItem(ctx, item); err != nil {
		t.Fatal(err)
	}
	r := responseOf(t, user, s.ref.ID, s.response)
	if r.PointsAwarded == nil || *r.PointsAwarded != 2 {
		t.Fatalf("points after the change = %v", r.PointsAwarded)
	}
	score, err := worksheets.GetScore(ctx, user, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	if score.MaxPoints != maxBefore+1 || score.Points < 2 {
		t.Fatalf("score = %+v, max before %v", score, maxBefore)
	}
}

// Regression: a chart could be renamed while items used its key, and every
// check on those items then failed.
func TestChartKeyCannotChangeWhileUsed(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	definition, key, err := worksheets.BuildChartFromTable("custom", "lexeme\tani\tatah\nמָצָא\tמָצָאתִי\tמָצָאתָ\n")
	if err != nil {
		t.Fatal(err)
	}
	chart, err := worksheets.CreateChart(ctx, worksheets.Chart{
		CourseID: s.ref.CourseID, Key: "11-test-qatal", Definition: definition, AnswerKey: key,
	})
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := worksheets.CreateItem(ctx, worksheets.Item{
		WorksheetID: s.ref.ID, WorksheetVersion: sheet.Version,
		Type: worksheets.TypeGrid, Grading: worksheets.GradingAuto, Points: 1,
		Config: json.RawMessage(`{"chart_ref":{"chart_key":"11-test-qatal","rows":["r1"]}}`),
	}); err != nil {
		t.Fatal(err)
	}
	chart.Key = "11-renamed"
	if _, err := worksheets.UpdateChart(ctx, chart, false); !errors.Is(err, worksheets.ErrInvalid) {
		t.Fatalf("rename err = %v, want invalid", err)
	}
}

// Regression: a course copy shares storage objects with its source, and
// deleting the copy's media deleted the source's file.
func TestMediaObjectSharedAcrossCopies(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	course := f.Data.PaidCourses[0]
	var first, second int
	for i, name := range []string{"Shared clip A", "Shared clip B"} {
		var id int
		if err := f.Pool.QueryRow(ctx, `INSERT INTO worksheet_media (course_id, name, kind, bucket, file_path)
			VALUES ($1, $2, 'image', 'images', 'worksheets/1/media/shared.png') RETURNING media_id`, course, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = id
		} else {
			second = id
		}
	}
	shared, err := worksheets.MediaObjectShared(ctx, first, "images", "worksheets/1/media/shared.png")
	if err != nil || !shared {
		t.Fatalf("shared = %v err = %v", shared, err)
	}
	if err := worksheets.DeleteMedia(ctx, second); err != nil {
		t.Fatal(err)
	}
	shared, err = worksheets.MediaObjectShared(ctx, first, "images", "worksheets/1/media/shared.png")
	if err != nil || shared {
		t.Fatalf("after delete shared = %v err = %v", shared, err)
	}
}

// Regression: copying a worksheet dropped per-item graded-marks overrides.
func TestCopyKeepsGradedMarks(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	item, err := worksheets.GetItem(ctx, s.response)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	item.GradedMarks = []string{"vowels"}
	item.WorksheetVersion = sheet.Version
	if _, err := worksheets.UpdateItem(ctx, item); err != nil {
		t.Fatal(err)
	}
	copied, err := worksheets.CopyWorksheet(ctx, s.ref.ID, 0, "29.1", "")
	if err != nil {
		t.Fatal(err)
	}
	items, err := worksheets.ListItems(ctx, copied.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range items {
		if it.Type == worksheets.TypeResponse && it.Position == item.Position && it.ParentID == nil {
			found = true
			if len(it.GradedMarks) != 1 || it.GradedMarks[0] != "vowels" {
				t.Fatalf("copied graded marks = %#v", it.GradedMarks)
			}
		}
	}
	if !found {
		t.Fatal("copied response item not found")
	}
}

// A copy keeps the source's title unless the teacher gives a new one, and is
// always a draft.
func TestCopyWorksheetTitle(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	source, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	kept, err := worksheets.CopyWorksheet(ctx, s.ref.ID, 0, "28.1", "")
	if err != nil {
		t.Fatal(err)
	}
	if kept.Title != source.Title || kept.Status != worksheets.StatusDraft {
		t.Fatalf("kept copy = title %q status %q, want %q draft", kept.Title, kept.Status, source.Title)
	}
	renamed, err := worksheets.CopyWorksheet(ctx, s.ref.ID, 0, "28.2", "Week 28 part 2")
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Title != "Week 28 part 2" {
		t.Fatalf("renamed copy title = %q", renamed.Title)
	}
}

// Regression: changing a chart's answer key left chart-backed answers and the
// student's accumulated chart cells graded against the old key.
func TestChartKeyChangeRegradesAnswersAndCells(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	user := f.Data.Students[seed.KindPaid][0]
	definition, key, err := worksheets.BuildChartFromTable("custom", "lexeme\tani\tatah\nמָצָא\tמָצָאתִי\tמָצָאתָ\n")
	if err != nil {
		t.Fatal(err)
	}
	chart, err := worksheets.CreateChart(ctx, worksheets.Chart{
		CourseID: s.ref.CourseID, Key: "11-test-qatal", Definition: definition, AnswerKey: key,
	})
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := worksheets.CreateItem(ctx, worksheets.Item{
		WorksheetID: s.ref.ID, WorksheetVersion: sheet.Version,
		Type: worksheets.TypeGrid, Grading: worksheets.GradingAuto, Points: 1,
		Config: json.RawMessage(`{"chart_ref":{"chart_key":"11-test-qatal","rows":["r1"]}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{item.ID}, []worksheets.Answer{{
		ItemID: item.ID, Value: json.RawMessage(`{"cells":{"r1/atah":"מצאת"}}`),
	}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	if r := responseOf(t, user, s.ref.ID, item.ID); r.State != worksheets.StateCorrect {
		t.Fatalf("before = %+v", r)
	}
	newDef, newKey, err := worksheets.BuildChartFromTable("custom", "lexeme\tani\tatah\nמָצָא\tמָצָאתִי\tמְצָאתֶם\n")
	if err != nil {
		t.Fatal(err)
	}
	chart.Definition, chart.AnswerKey = newDef, newKey
	if _, err := worksheets.UpdateChart(ctx, chart, false); !errors.Is(err, worksheets.ErrPointLoss) {
		t.Fatalf("unconfirmed key change err = %v, want point loss", err)
	}
	if _, err := worksheets.UpdateChart(ctx, chart, true); err != nil {
		t.Fatal(err)
	}
	r := responseOf(t, user, s.ref.ID, item.ID)
	if r.State != worksheets.StateIncorrect || r.PointsAwarded == nil || *r.PointsAwarded != 0 {
		t.Fatalf("after = %+v", r)
	}
	cells, err := worksheets.ListChartCells(ctx, user, chart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cells) != 1 || cells[0].Correct == nil || *cells[0].Correct {
		t.Fatalf("cells = %+v", cells)
	}
}

// Regression: a pending_ai answer released the key with checks still left; a
// later "incorrect" reopened the answer and the student could paste the key.
func TestPendingAnswerKeepsKeyHiddenWhileChecksRemain(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	user := f.Data.Students[seed.KindPaid][0]
	sheet, err := worksheets.GetWorksheet(ctx, s.ref.ID)
	if err != nil {
		t.Fatal(err)
	}
	sheet.Settings = json.RawMessage(`{"feedback":"per_item","checks_per_item":2,"graded_marks":[]}`)
	if sheet, err = worksheets.UpdateWorksheet(ctx, sheet); err != nil {
		t.Fatal(err)
	}
	item, err := worksheets.GetItem(ctx, s.child)
	if err != nil {
		t.Fatal(err)
	}
	item.AnswerKey = json.RawMessage(`{"accepted":["the king went to the city"]}`)
	item.WorksheetVersion = sheet.Version
	if _, err := worksheets.UpdateItem(ctx, item); err != nil {
		t.Fatal(err)
	}
	out, err := worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.child},
		[]worksheets.Answer{answer(s.child, `{"text":"the king walked to the city"}`)}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	o := outcomeFor(t, out, s.child)
	if o.State != worksheets.StatePendingAI || len(o.AnswerKey) != 0 {
		t.Fatalf("check = %+v (key %s)", o, o.AnswerKey)
	}
	// The grader (here the teacher) says incorrect; one check is left.
	if _, err := worksheets.ApplyReview(ctx, f.Data.SuperAdmin, s.child, []worksheets.ReviewVerdict{
		{UserID: user, Verdict: "reject"},
	}, false); err != nil {
		t.Fatal(err)
	}
	view, err := worksheets.LoadForStudent(ctx, s.ref.ID, user)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range view.Items {
		if it.ID == s.child && len(it.AnswerKey) != 0 {
			t.Fatalf("key released with a check left: %s", it.AnswerKey)
		}
	}
}

// Regression: a pending_ai answer whose job was lost (redeploy, no AI
// service, store failure) never reached the teacher queue.
func TestStalePendingAIJoinsTeacherQueue(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	s := findStudentSheet(t, f)
	user := f.Data.Students[seed.KindPaid][0]
	if _, err := worksheets.CheckForStudent(ctx, user, s.ref.ID, []int{s.child},
		[]worksheets.Answer{answer(s.child, `{"text":"the king went"}`)}, time.Now()); err != nil {
		t.Fatal(err)
	}
	inQueue := func() bool {
		queue, err := worksheets.ListReviewQueue(ctx, s.ref.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range queue.Groups {
			for _, a := range g.Answers {
				if g.ItemID == s.child && a.UserID == user {
					return a.State == worksheets.StatePendingAI
				}
			}
		}
		return false
	}
	if inQueue() {
		t.Fatal("a fresh pending_ai answer is already in the teacher queue")
	}
	if _, err := f.Pool.Exec(ctx, `UPDATE worksheet_responses SET updated_at = now() - interval '11 minutes'
		WHERE user_id = $1 AND item_id = $2`, user, s.child); err != nil {
		t.Fatal(err)
	}
	if !inQueue() {
		t.Fatal("a stale pending_ai answer is missing from the teacher queue")
	}
}

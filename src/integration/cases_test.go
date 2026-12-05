//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"glossias/src/pkg/testdb/seed"
	ws "glossias/src/pkg/worksheets"
)

// Case is one measured request.
type Case struct {
	// Name is the stable key in the baseline file: group/endpoint/who[/variant].
	Name   string
	Method string
	Path   string
	As     string // seeded user id; "" sends no user
	// Body is sent as JSON. Prepare, when set, builds the body instead; it
	// runs unmeasured right before the request (e.g. a GET to round-trip).
	Body    any
	Prepare func(t *testing.T) any
	// PreparePath, when set, builds the path instead of Path. It runs
	// unmeasured after Prepare (e.g. to name a row Prepare created).
	PreparePath func(t *testing.T) string
	// Paywall turns PAYWALL_ENABLED on for this case.
	Paywall bool
	// Mutates runs the case on a fresh clone and skips the warm measurement.
	Mutates bool
	// Want is the expected status; 0 accepts anything below 500.
	Want int
}

// fixtures are the seeded rows the cases are built around.
type fixtures struct {
	ds *seed.Dataset

	paid, expired, unpaid, trial, unenrolled string
	super                                    string
	admin                                    string // course admin of story's owner course

	story     seed.Story // paid story the paid student has progress and an archived attempt on
	course1   seed.Story // a paid story in the first paid course (expired/unpaid students' course)
	trialSt   seed.Story
	ownCourse int

	recallIDs                []int
	targetID, targetLine     int
	targetOther              int
	vocabLineIdx             int
	vocabAnswer              string
	grammarPoint, grammarLn  int
	grammarPos, produceSegID int

	sheet, draftSheet seed.WorksheetRef // published and draft worksheet in the first paid course
	trialSheet        seed.WorksheetRef // published worksheet in the first trial course
	sheetAdmin        string            // course admin of sheet's course
	sheetSel          int               // select item on sheet
}

func newFixtures(t *testing.T, ds *seed.Dataset) *fixtures {
	t.Helper()
	f := &fixtures{ds: ds, super: ds.SuperAdmin}
	f.expired = ds.Students[seed.KindExpired][0]
	f.unpaid = ds.Students[seed.KindUnpaid][0]
	f.trial = ds.Students[seed.KindTrial][0]
	f.unenrolled = ds.Students[seed.KindUnenrolled][0]
	for _, u := range ds.Students[seed.KindPaid] {
		if len(ds.Archived[u]) > 0 {
			f.paid = u
			f.story = storyByID(ds, ds.Archived[u][0])
			break
		}
	}
	if f.paid == "" {
		t.Fatal("seed has no paid student with an archived attempt")
	}
	f.ownCourse = f.story.Courses[0]
	f.admin = ds.CourseAdmins[f.ownCourse]
	for _, s := range ds.Stories {
		if !s.Trial && s.Courses[0] == ds.PaidCourses[0] {
			f.course1 = s
			break
		}
	}
	f.trialSt, _ = ds.TrialStory()

	sid := int32(f.story.ID)
	for _, r := range ds.Table("recall_sentences").Rows {
		if r[1].(int32) == sid {
			f.recallIDs = append(f.recallIDs, int(r[0].(int32)))
		}
	}
	forms := map[string]int{}
	for _, r := range ds.Table("vocabulary_items").Rows {
		if r[1].(int32) != sid {
			continue
		}
		if f.vocabAnswer == "" {
			f.vocabLineIdx = int(r[2].(int32)) - 1
			f.vocabAnswer = r[4].(string)
		}
		if _, ok := forms[r[4].(string)]; !ok {
			forms[r[4].(string)] = int(r[2].(int32))
		}
	}
	for _, r := range ds.Table("target_vocabulary").Rows {
		if r[1].(int32) != sid {
			continue
		}
		if f.targetID == 0 {
			f.targetID = int(r[0].(int32))
			f.targetLine = forms[r[2].(string)]
		} else if f.targetOther == 0 {
			f.targetOther = int(r[0].(int32))
		}
	}
	for _, r := range ds.Table("grammar_items").Rows {
		if r[1].(int32) == sid {
			f.grammarLn, f.grammarPoint, f.grammarPos = int(r[2].(int32)), int(r[3].(int32)), int(r[5].(int32))
			break
		}
	}
	for _, r := range ds.Table("produce_segments").Rows {
		if r[1].(int32) == sid {
			f.produceSegID = int(r[0].(int32))
			break
		}
	}
	for _, ref := range ds.Worksheets {
		switch {
		case ref.CourseID == ds.PaidCourses[0] && ref.Status == "published":
			f.sheet = ref
		case ref.CourseID == ds.PaidCourses[0]:
			f.draftSheet = ref
		case len(ds.TrialCourses) > 0 && ref.CourseID == ds.TrialCourses[0] && ref.Status == "published":
			f.trialSheet = ref
		}
	}
	if f.sheet.ID == 0 || f.draftSheet.ID == 0 || f.trialSheet.ID == 0 {
		t.Fatal("seed lacks the worksheets the cases need")
	}
	f.sheetAdmin = ds.CourseAdmins[f.sheet.CourseID]
	for _, r := range ds.Table("worksheet_items").Rows {
		if int(r[1].(int32)) == f.sheet.ID && r[4].(string) == "select" {
			f.sheetSel = int(r[0].(int32))
		}
	}
	if f.sheetSel == 0 {
		t.Fatal("seeded worksheet has no select item")
	}
	return f
}

func storyByID(ds *seed.Dataset, id int) seed.Story {
	for _, s := range ds.Stories {
		if s.ID == id {
			return s
		}
	}
	panic(fmt.Sprintf("no story %d", id))
}

// cases lists every measured request. Names are the baseline keys: keep them
// stable, and add new cases rather than renaming.
func (f *fixtures) cases() []Case {
	s := fmt.Sprintf("/api/stories/%d", f.story.ID)
	adm := fmt.Sprintf("/api/admin/stories/%d", f.story.ID)
	var cs []Case
	add := func(c ...Case) { cs = append(cs, c...) }

	// Story list: every paywall situation, with the paywall off and on.
	for _, who := range []struct{ name, id string }{
		{"paid", f.paid}, {"expired", f.expired}, {"unpaid", f.unpaid},
		{"trial", f.trial}, {"unenrolled", f.unenrolled},
		{"course-admin", f.admin}, {"super-admin", f.super},
	} {
		add(
			Case{Name: "list/stories/" + who.name + "/paywall-off", Method: "GET", Path: "/api/stories", As: who.id, Want: 200},
			Case{Name: "list/stories/" + who.name + "/paywall-on", Method: "GET", Path: "/api/stories", As: who.id, Paywall: true, Want: 200},
		)
	}
	add(
		Case{Name: "list/by-course/paid", Method: "GET", Path: fmt.Sprintf("/api/stories/by-course/%d", f.ownCourse), As: f.paid, Want: 200},
		Case{Name: "list/by-course/trial", Method: "GET", Path: fmt.Sprintf("/api/stories/by-course/%d", f.trialSt.Courses[0]), As: f.trial, Want: 200},
		Case{Name: "user/me/paid", Method: "GET", Path: "/api/me", As: f.paid, Want: 200},
		Case{Name: "user/me/course-admin", Method: "GET", Path: "/api/me", As: f.admin, Want: 200},
		Case{Name: "user/pricing/unpaid", Method: "GET", Path: "/api/pricing", As: f.unpaid},
	)

	// Story pages, as the paid student with the paywall off and on.
	pages := []string{"metadata", "story-with-audio", "vocab", "grammar", "translate", "identify", "recall", "produce", "scores"}
	for _, p := range pages {
		add(
			Case{Name: "page/" + p + "/paid/paywall-off", Method: "GET", Path: s + "/" + p, As: f.paid},
			Case{Name: "page/" + p + "/paid/paywall-on", Method: "GET", Path: s + "/" + p, As: f.paid, Paywall: true},
		)
	}
	c1 := fmt.Sprintf("/api/stories/%d", f.course1.ID)
	add(
		Case{Name: "page/vocab/expired/paywall-on", Method: "GET", Path: c1 + "/vocab", As: f.expired, Paywall: true, Want: http.StatusPaymentRequired},
		Case{Name: "page/vocab/unpaid/paywall-on", Method: "GET", Path: c1 + "/vocab", As: f.unpaid, Paywall: true, Want: http.StatusPaymentRequired},
		Case{Name: "page/vocab/unenrolled", Method: "GET", Path: c1 + "/vocab", As: f.unenrolled, Want: http.StatusNotFound},
		Case{Name: "page/vocab/trial/paywall-on", Method: "GET", Path: fmt.Sprintf("/api/stories/%d/vocab", f.trialSt.ID), As: f.trial, Paywall: true, Want: 200},
		Case{Name: "page/identify/course-admin", Method: "GET", Path: s + "/identify", As: f.admin},
	)

	// Worksheets (W4).
	wsp := fmt.Sprintf("/api/worksheets/%d", f.sheet.ID)
	wsList := fmt.Sprintf("/api/worksheets?course_id=%d", f.sheet.CourseID)
	wsAnswers := []map[string]any{
		{"itemId": f.sheet.ResponseItemID, "value": map[string]any{"text": "bah"}},
		{"itemId": f.sheetSel, "value": map[string]any{"selections": []any{map[string]any{"label": "form", "unit": 0}}}},
	}
	add(
		Case{Name: "worksheets/list/paid/paywall-off", Method: "GET", Path: wsList, As: f.paid, Want: 200},
		Case{Name: "worksheets/list/paid/paywall-on", Method: "GET", Path: wsList, As: f.paid, Paywall: true, Want: 200},
		Case{Name: "worksheets/list/unpaid/paywall-on", Method: "GET", Path: wsList, As: f.unpaid, Paywall: true, Want: http.StatusPaymentRequired},
		Case{Name: "worksheets/list/unenrolled", Method: "GET", Path: wsList, As: f.unenrolled, Want: http.StatusNotFound},
		Case{Name: "worksheets/list/trial/paywall-on", Method: "GET", Path: fmt.Sprintf("/api/worksheets?course_id=%d", f.trialSheet.CourseID), As: f.trial, Paywall: true, Want: 200},
		Case{Name: "worksheets/open/paid/paywall-off", Method: "GET", Path: wsp, As: f.paid, Want: 200},
		Case{Name: "worksheets/open/paid/paywall-on", Method: "GET", Path: wsp, As: f.paid, Paywall: true, Want: 200},
		Case{Name: "worksheets/open/unpaid/paywall-on", Method: "GET", Path: wsp, As: f.unpaid, Paywall: true, Want: http.StatusPaymentRequired},
		Case{Name: "worksheets/open/unenrolled", Method: "GET", Path: wsp, As: f.unenrolled, Want: http.StatusNotFound},
		Case{Name: "worksheets/open/draft/paid", Method: "GET", Path: fmt.Sprintf("/api/worksheets/%d", f.draftSheet.ID), As: f.paid, Want: http.StatusNotFound},
		Case{Name: "worksheets/open/course-admin/paywall-on", Method: "GET", Path: wsp, As: f.sheetAdmin, Paywall: true, Want: 200},
		Case{Name: "worksheets/save/paid", Method: "PUT", Path: wsp + "/responses", As: f.paid, Mutates: true, Want: 200,
			Body: map[string]any{"answers": wsAnswers}},
		Case{Name: "worksheets/save/unenrolled", Method: "PUT", Path: wsp + "/responses", As: f.unenrolled, Mutates: true, Want: http.StatusNotFound,
			Body: map[string]any{"answers": wsAnswers}},
		Case{Name: "worksheets/check/paid", Method: "POST", Path: wsp + "/check", As: f.paid, Mutates: true, Want: 200,
			Body: map[string]any{"itemIds": []int{f.sheet.ResponseItemID, f.sheetSel}, "answers": wsAnswers}},
		Case{Name: "worksheets/submit/paid", Method: "POST", Path: wsp + "/submit", As: f.paid, Mutates: true, Want: 200},
	)

	// Gradebook (W8). Reads the score table; the roster is the course's active students.
	gb := fmt.Sprintf("/api/admin/worksheets/gradebook?course_id=%d", f.sheet.CourseID)
	scored := f.ds.Students[seed.KindPaid][0]
	add(
		Case{Name: "admin/gradebook/course-admin", Method: "GET", Path: gb, As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/gradebook/super-admin", Method: "GET", Path: gb, As: f.super, Want: 200},
		Case{Name: "admin/gradebook/student-denied", Method: "GET", Path: gb, As: f.paid, Want: http.StatusForbidden},
		Case{Name: "admin/gradebook/bad-section", Method: "GET", Path: gb + "&section=999999", As: f.sheetAdmin, Want: http.StatusBadRequest},
		Case{Name: "admin/gradebook-csv/course-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/worksheets/gradebook.csv?course_id=%d", f.sheet.CourseID), As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/gradebook-speed/course-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/worksheets/gradebook/reading-speed?course_id=%d", f.sheet.CourseID), As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/gradebook-cell/course-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/worksheets/%d/students/%s?course_id=%d", f.sheet.ID, scored, f.sheet.CourseID), As: f.sheetAdmin, Want: 200},
	)
	otherAdmin := ""
	otherCourse := int(^uint(0) >> 1)
	for course, id := range f.ds.CourseAdmins {
		if course == f.sheet.CourseID || id == f.sheetAdmin || id == f.super {
			continue
		}
		if course < otherCourse {
			otherCourse = course
			otherAdmin = id
		}
	}
	if otherAdmin != "" {
		add(Case{Name: "admin/gradebook/other-admin", Method: "GET", Path: gb, As: otherAdmin, Want: http.StatusForbidden})
	}

	// Worksheet editor, library, charts, and review queue (W7, W9-W11).
	editor := fmt.Sprintf("/api/admin/worksheets/%d", f.draftSheet.ID)
	review := fmt.Sprintf("/api/admin/worksheets/%d/review", f.sheet.ID)
	charts := fmt.Sprintf("/api/admin/courses/%d/charts", f.sheet.CourseID)
	library := fmt.Sprintf("/api/admin/worksheets/library?course_id=%d", f.sheet.CourseID)
	add(
		Case{Name: "admin/worksheet-editor/course-admin", Method: "GET", Path: editor + "/editor", As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/worksheet-editor/student-denied", Method: "GET", Path: editor + "/editor", As: f.paid, Want: http.StatusForbidden},
		Case{Name: "admin/worksheet-revisions/course-admin", Method: "GET", Path: editor + "/revisions", As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/worksheet-list/course-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/courses/%d/worksheets", f.sheet.CourseID), As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/worksheet-review/course-admin", Method: "GET", Path: review, As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/worksheet-charts/course-admin", Method: "GET", Path: charts, As: f.sheetAdmin, Want: 200},
		Case{Name: "admin/worksheet-library/course-admin", Method: "GET", Path: library, As: f.sheetAdmin, Want: 200},
		// An item id from another worksheet is not found through this one,
		// even for a super admin and with the right version for its own sheet.
		Case{Name: "admin-write/worksheet-item-delete/cross-worksheet", Method: "DELETE",
			Path: fmt.Sprintf("%s/items/%d?version=1", editor, f.sheet.ResponseItemID),
			As:   f.super, Mutates: true, Want: http.StatusNotFound},
	)
	// Editor writes: an item save and a restore of the draft as it was.
	var restoreRev, savedItem int
	add(
		Case{Name: "admin-write/worksheet-item-save/course-admin", Method: "PUT",
			As: f.sheetAdmin, Mutates: true, Want: 200,
			Prepare: func(t *testing.T) any {
				var body map[string]any
				savedItem, body = editorItemBody(t, f.draftSheet.ID)
				return body
			},
			PreparePath: func(t *testing.T) string { return fmt.Sprintf("%s/items/%d", editor, savedItem) }},
		Case{Name: "admin-write/worksheet-restore/course-admin", Method: "POST",
			As: f.sheetAdmin, Mutates: true, Want: 200,
			Prepare: func(t *testing.T) any {
				var version int
				restoreRev, version = snapshotRevision(t, f.draftSheet.ID, f.sheetAdmin)
				return map[string]any{"version": version}
			},
			PreparePath: func(t *testing.T) string {
				return fmt.Sprintf("%s/revisions/%d/restore", editor, restoreRev)
			}},
	)
	if otherAdmin != "" {
		add(
			Case{Name: "admin/worksheet-editor/other-admin", Method: "GET", Path: editor + "/editor", As: otherAdmin, Want: http.StatusForbidden},
			Case{Name: "admin/worksheet-review/other-admin", Method: "GET", Path: review, As: otherAdmin, Want: http.StatusForbidden},
			Case{Name: "admin/worksheet-charts/other-admin", Method: "GET", Path: charts, As: otherAdmin, Want: http.StatusForbidden},
			Case{Name: "admin/worksheet-library/other-admin", Method: "GET", Path: library, As: otherAdmin, Want: http.StatusForbidden},
			Case{Name: "admin-write/worksheet-item-delete/other-admin", Method: "DELETE",
				Path: fmt.Sprintf("%s/items/%d?version=1", editor, f.draftSheet.ResponseItemID),
				As:   otherAdmin, Mutates: true, Want: http.StatusForbidden},
		)
	}

	// Student writes.
	add(
		Case{Name: "write/check-vocab/paid", Method: "POST", Path: s + "/check-vocab", As: f.paid, Mutates: true,
			Body: map[string]any{"vocab_key": fmt.Sprintf("%d-0", f.vocabLineIdx), "answer": f.vocabAnswer}},
		Case{Name: "write/check-grammar/paid", Method: "POST", Path: s + "/check-grammar", As: f.paid, Mutates: true,
			Body: map[string]any{"grammar_point_id": f.grammarPoint, "line_number": f.grammarLn - 1, "position": f.grammarPos}},
		Case{Name: "write/check-identify/paid", Method: "POST", Path: s + "/check-identify", As: f.paid, Mutates: true,
			Body: map[string]any{"line_index": f.targetLine - 1, "target_vocab_id": f.targetID, "selected_target_vocab_id": f.targetOther}},
		Case{Name: "write/check-recall/paid", Method: "POST", Path: s + "/check-recall", As: f.paid, Mutates: true,
			Body: map[string]any{"ordered_sentence_ids": f.recallIDs}},
		Case{Name: "write/check-recall-pick/paid", Method: "POST", Path: s + "/check-recall-pick", As: f.paid, Mutates: true,
			Body: map[string]any{"sentence_id": f.recallIDs[0], "position": 1}},
		// Line indexes go in ?lines=[...] (0-based).
		Case{Name: "write/translate/paid", Method: "PUT", Path: s + "/translate?lines=%5B3%5D", As: f.paid, Mutates: true, Want: 200},
		Case{Name: "write/translate/unenrolled", Method: "PUT", Path: s + "/translate?lines=%5B3%5D", As: f.unenrolled, Mutates: true, Want: http.StatusNotFound},
		Case{Name: "write/next/paid", Method: "POST", Path: s + "/next", As: f.paid, Mutates: true,
			Body: map[string]any{"currentPage": "vocab"}},
		Case{Name: "write/produce-start/paid", Method: "POST", Path: s + "/produce/start", As: f.paid, Mutates: true,
			Body: map[string]any{"segment_id": f.produceSegID}},
		Case{Name: "write/produce-submit/paid", Method: "POST", Path: s + "/produce", As: f.paid, Mutates: true,
			Body: map[string]any{"segment_id": f.produceSegID, "student_text": "A seeded attempt."}},
		Case{Name: "write/time-tracking-start/paid", Method: "POST", Path: "/api/time-tracking/start", As: f.paid, Mutates: true,
			Body: map[string]any{"route": fmt.Sprintf("/stories/%d/vocab", f.story.ID), "story_id": f.story.ID}},
	)

	// Admin reads, as the owning course admin; the heavy ones as super admin too.
	cq := fmt.Sprintf("?course_id=%d", f.ownCourse)
	for _, p := range []string{"", "/metadata", "/courses", "/annotations", "/translations", "/content-readiness",
		"/target-vocabulary", "/produce", "/recall", "/students" + cq,
		"/students/" + f.paid + cq, "/students/" + f.paid + "/attempts" + cq} {
		key := strings.TrimPrefix(p, "/")
		key = strings.TrimSuffix(key, cq)
		key = strings.ReplaceAll(key, f.paid, "student")
		switch key {
		case "":
			key = "story"
		case "courses":
			key = "story-courses"
		}
		add(Case{Name: "admin/" + key + "/course-admin", Method: "GET", Path: adm + p, As: f.admin, Want: 200})
	}
	add(
		Case{Name: "admin/story/super-admin", Method: "GET", Path: adm, As: f.super, Want: 200},
		Case{Name: "admin/annotations/super-admin", Method: "GET", Path: adm + "/annotations", As: f.super, Want: 200},
		Case{Name: "admin/annotations-line/course-admin", Method: "GET", Path: adm + "/annotations?line=" + fmt.Sprint(f.story.Lines/2), As: f.admin},
		Case{Name: "admin/story/student-denied", Method: "GET", Path: adm, As: f.paid, Want: http.StatusForbidden},
		Case{Name: "admin/courses/super-admin", Method: "GET", Path: "/api/admin/courses", As: f.super, Want: 200},
		Case{Name: "admin/courses/course-admin", Method: "GET", Path: "/api/admin/courses", As: f.admin, Want: 200},
		Case{Name: "admin/course/course-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/courses/%d", f.ownCourse), As: f.admin, Want: 200},
		Case{Name: "admin/course-admins/super-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/courses/%d/admins", f.ownCourse), As: f.super, Want: 200},
		Case{Name: "admin/course-sections/course-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/courses/%d/sections", f.ownCourse), As: f.admin},
		Case{Name: "admin/course-users/course-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/course-users/%d", f.ownCourse), As: f.admin, Want: 200},
		Case{Name: "admin/course-users/super-admin", Method: "GET", Path: fmt.Sprintf("/api/admin/course-users/%d", f.ownCourse), As: f.super, Want: 200},
		Case{Name: "admin/system-payments/super-admin", Method: "GET", Path: "/api/admin/system/payments", As: f.super, Want: 200},
		Case{Name: "admin/system-grading-prompt/super-admin", Method: "GET", Path: "/api/admin/system/grading-prompt", As: f.super, Want: 200},
	)

	// Admin writes.
	add(
		// A full-story save cannot replace existing lines: 409 (see TestSaveStoryConflict).
		Case{Name: "admin-write/save-story/course-admin", Method: "PUT", Path: adm, As: f.admin, Mutates: true, Want: http.StatusConflict,
			Prepare: func(t *testing.T) any { return getJSON(t, adm, f.admin, "story") }},
		Case{Name: "admin-write/bulk-translations/course-admin", Method: "PUT", Path: adm + "/translations", As: f.admin, Mutates: true,
			Body: map[string]any{"languageCode": "es", "translations": lineTranslations(f.story.Lines)}},
		Case{Name: "admin-write/link-course/super-admin", Method: "POST", Path: adm + "/courses", As: f.super, Mutates: true,
			Body: map[string]any{"courseId": f.trialSt.Courses[0]}},
		Case{Name: "admin-write/reset-progress/course-admin", Method: "DELETE", Path: adm + "/students/" + f.paid + "/progress?phase=all", As: f.admin, Mutates: true},
		Case{Name: "admin-write/delete-attempt/course-admin", Method: "DELETE", Path: adm + "/students/" + f.paid + "/attempts/1", As: f.admin, Mutates: true},
		Case{Name: "admin-write/add-course-users/course-admin", Method: "POST", Path: fmt.Sprintf("/api/admin/course-users/%d", f.ownCourse), As: f.admin, Mutates: true,
			Body: map[string]any{"emails": f.unenrolledEmails()}, Want: 200},
		Case{Name: "admin-write/grant-access/super-admin", Method: "POST", Path: "/api/admin/users/" + f.unpaid + "/access", As: f.super, Mutates: true,
			Body: map[string]any{"course_id": f.ownCourse}},
		Case{Name: "admin-write/worksheet-import/super-admin", Method: "POST",
			Path: fmt.Sprintf("/api/admin/worksheets/import?course_id=%d", f.sheet.CourseID),
			As:   f.super, Mutates: true, Want: http.StatusCreated, Body: worksheetImportBody(f.sheet.CourseID)},
		Case{Name: "admin-write/worksheet-import/student-denied", Method: "POST",
			Path: fmt.Sprintf("/api/admin/worksheets/import?course_id=%d", f.sheet.CourseID),
			As:   f.paid, Want: http.StatusForbidden, Body: worksheetImportBody(f.sheet.CourseID)},
		Case{Name: "admin-write/worksheet-quick-entry/super-admin", Method: "POST",
			Path: fmt.Sprintf("/api/admin/worksheets/%d/quick-entry", f.draftSheet.ID),
			As:   f.super, Mutates: true, Want: http.StatusOK,
			Body: map[string]any{"text": "= Answer each question with a full sentence.", "version": 1, "confirm": true}},
		Case{Name: "admin-write/worksheet-copy/super-admin", Method: "POST",
			Path: fmt.Sprintf("/api/admin/worksheets/%d/copy", f.draftSheet.ID),
			As:   f.super, Mutates: true, Want: http.StatusOK,
			Body: map[string]any{"code": "30.1", "courseId": f.draftSheet.CourseID}},
	)
	return cs
}

// unenrolledEmails are the emails of every unenrolled student, for bulk
// enrollment.
func (f *fixtures) unenrolledEmails() []string {
	var out []string
	for _, id := range f.ds.Students[seed.KindUnenrolled] {
		out = append(out, seedUsers[id][0])
	}
	return out
}

func worksheetImportBody(courseID int) map[string]any {
	// A real chart: the import validates charts against the chart schemas.
	def, key, err := ws.BuildChartFromTable("qatal", "\tאתה\nמָצָא\tמָצָאתָ")
	if err != nil {
		panic(err)
	}
	return map[string]any{
		"courseId": courseID,
		"worksheet": map[string]any{
			"code": "12.1", "title": "Imported", "languageCode": "he", "sourceRef": "w12",
			"settings": map[string]any{"feedback": "per_item", "graded_marks": []any{}},
		},
		"items": []any{map[string]any{
			"clientId": "i1", "position": 1, "type": "instruction", "grading": "none", "points": 0,
			"config": map[string]any{"prompt": map[string]any{
				"type": "doc",
				"content": []any{map[string]any{
					"type":    "paragraph",
					"content": []any{map[string]any{"type": "text", "text": "Imported directions.", "lang": "en"}},
				}},
			}},
		}},
		"media": []any{map[string]any{"name": "W12 Import Clip", "kind": "video"}},
		"charts": []any{map[string]any{
			"key":        "12-paal-qatal",
			"definition": def,
			"answerKey":  key,
		}},
	}
}

func lineTranslations(n int) []map[string]any {
	out := make([]map[string]any, n)
	for i := range out {
		out[i] = map[string]any{"lineNumber": i + 1, "translation": fmt.Sprintf("Linea %d", i+1)}
	}
	return out
}

// getJSON fetches path as user (unmeasured) and returns the decoded body's
// envelope field (e.g. "story" of {"story": ..., "success": true}).
// editorItemBody is the editor's save body for the worksheet's first
// non-group item as it stands, and that item's id.
func editorItemBody(t *testing.T, worksheetID int) (int, map[string]any) {
	t.Helper()
	doc, err := ws.LoadEditor(context.Background(), worksheetID)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range doc.Items {
		if item.Type != ws.TypeGroup {
			return item.ID, map[string]any{
				"version": doc.Worksheet.Version, "type": item.Type, "parentId": item.ParentID,
				"points": item.Points, "grading": item.Grading, "config": item.Config,
				"answerKey": item.AnswerKey, "gradedMarks": item.GradedMarks,
				"passageId": item.PassageID, "reviewFlags": item.ReviewFlags, "position": item.Position,
			}
		}
	}
	t.Fatalf("no item on worksheet %d", worksheetID)
	return 0, nil
}

// snapshotRevision stores a restorable revision of the worksheet as it stands
// and returns its id and the worksheet's version.
func snapshotRevision(t *testing.T, worksheetID int, user string) (int, int) {
	t.Helper()
	ctx := context.Background()
	doc, err := ws.LoadEditor(ctx, worksheetID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{"worksheet": doc.Worksheet, "items": doc.Items})
	if err != nil {
		t.Fatal(err)
	}
	rev, err := ws.CreateRevision(ctx, ws.Revision{WorksheetID: worksheetID, Snapshot: raw, Reason: "autosave", SavedBy: user})
	if err != nil {
		t.Fatal(err)
	}
	return rev.ID, doc.Worksheet.Version
}

func getJSON(t *testing.T, path, user, field string) any {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set(testUserHeader, user)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("prepare GET %s: %d %s", path, rr.Code, rr.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("prepare GET %s: %v", path, err)
	}
	d, ok := body[field]
	if !ok {
		t.Fatalf("prepare GET %s: no %q in response", path, field)
	}
	return d
}

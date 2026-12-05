//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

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
	sheetChild        int               // response item inside sheet's group (auto_then_ai)

	// otherAdmin administers otherCourse, a course other than sheet's.
	otherAdmin  string
	otherCourse int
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
		if int(r[1].(int32)) != f.sheet.ID {
			continue
		}
		switch {
		case r[4].(string) == "select":
			f.sheetSel = int(r[0].(int32))
		case r[4].(string) == "response" && r[2] != nil:
			f.sheetChild = int(r[0].(int32))
		}
	}
	if f.sheetSel == 0 || f.sheetChild == 0 {
		t.Fatal("seeded worksheet lacks a select item or a group child")
	}
	f.otherCourse = int(^uint(0) >> 1)
	for course, id := range ds.CourseAdmins {
		if course == f.sheet.CourseID || id == f.sheetAdmin || id == f.super {
			continue
		}
		if course < f.otherCourse {
			f.otherCourse, f.otherAdmin = course, id
		}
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
	otherAdmin := f.otherAdmin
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

	add(f.worksheetAdminCases()...)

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

// worksheetAdminCases covers every admin worksheet route (src/admin/worksheets)
// that the cases above leave out, plus the roles they leave out: each route
// as the super admin, as the sheet's course admin, and as the admin of
// another course (403). Rows named by id that belong to the sheet's course
// are also tried by the other admin through its own course: 404.
func (f *fixtures) worksheetAdminCases() []Case {
	var cs []Case
	c := f.sheet.CourseID
	paid := f.ds.Students[seed.KindPaid][0]
	courseWS := fmt.Sprintf("/api/admin/courses/%d", c)
	sheet := fmt.Sprintf("/api/admin/worksheets/%d", f.sheet.ID)
	draft := fmt.Sprintf("/api/admin/worksheets/%d", f.draftSheet.ID)
	lib := "/api/admin/worksheets/library"
	q := fmt.Sprintf("?course_id=%d", c)

	// roles adds c once per role not in skip: super admin and course admin
	// with c.Want, the other course's admin with 403. Every write mutates.
	roles := func(base Case, skip ...string) {
		for _, r := range []struct {
			who, id string
			want    int
		}{
			{"super-admin", f.super, base.Want},
			{"course-admin", f.sheetAdmin, base.Want},
			{"other-admin", f.otherAdmin, http.StatusForbidden},
		} {
			if r.id == "" || slices.Contains(skip, r.who) {
				continue
			}
			rc := base
			rc.Name, rc.As, rc.Want = base.Name+"/"+r.who, r.id, r.want
			rc.Mutates = base.Method != http.MethodGet
			cs = append(cs, rc)
		}
	}
	// foreign is the other admin asking, through its own course, for a row
	// that belongs to the sheet's course.
	foreign := func(base Case) {
		if f.otherAdmin == "" {
			return
		}
		base.Name, base.As, base.Want = base.Name+"/other-admin-foreign-row", f.otherAdmin, http.StatusNotFound
		base.Mutates = base.Method != http.MethodGet
		cs = append(cs, base)
	}
	oq := fmt.Sprintf("?course_id=%d", f.otherCourse)

	// Reads and writes that already had some roles.
	roles(Case{Name: "admin/worksheet-editor", Method: "GET", Path: draft + "/editor", Want: 200}, "course-admin", "other-admin")
	roles(Case{Name: "admin/worksheet-revisions", Method: "GET", Path: draft + "/revisions", Want: 200}, "course-admin")
	roles(Case{Name: "admin/worksheet-list", Method: "GET", Path: courseWS + "/worksheets", Want: 200}, "course-admin")
	roles(Case{Name: "admin/worksheet-review", Method: "GET", Path: sheet + "/review", Want: 200}, "course-admin", "other-admin")
	roles(Case{Name: "admin/worksheet-charts", Method: "GET", Path: courseWS + "/charts", Want: 200}, "course-admin", "other-admin")
	roles(Case{Name: "admin/worksheet-library", Method: "GET", Path: lib + q, Want: 200}, "course-admin", "other-admin")
	roles(Case{Name: "admin/gradebook-csv", Method: "GET", Path: "/api/admin/worksheets/gradebook.csv" + q, Want: 200}, "course-admin")
	roles(Case{Name: "admin/gradebook-speed", Method: "GET", Path: "/api/admin/worksheets/gradebook/reading-speed" + q, Want: 200}, "course-admin")
	roles(Case{Name: "admin/gradebook-cell", Method: "GET", Path: fmt.Sprintf("%s/students/%s%s", sheet, paid, q), Want: 200}, "course-admin")
	var itemID int
	roles(Case{Name: "admin-write/worksheet-item-save", Method: "PUT", Want: 200,
		Prepare: func(t *testing.T) any {
			var body map[string]any
			itemID, body = editorItemBody(t, f.draftSheet.ID)
			return body
		},
		PreparePath: func(t *testing.T) string { return fmt.Sprintf("%s/items/%d", draft, itemID) }}, "course-admin")
	var revID int
	roles(Case{Name: "admin-write/worksheet-restore", Method: "POST", Want: 200,
		Prepare: func(t *testing.T) any {
			var version int
			revID, version = snapshotRevision(t, f.draftSheet.ID, f.sheetAdmin)
			return map[string]any{"version": version}
		},
		PreparePath: func(t *testing.T) string { return fmt.Sprintf("%s/revisions/%d/restore", draft, revID) }}, "course-admin")
	roles(Case{Name: "admin-write/worksheet-import", Method: "POST", Path: "/api/admin/worksheets/import" + q,
		Want: http.StatusCreated, Body: worksheetImportBody(c)}, "super-admin")
	roles(Case{Name: "admin-write/worksheet-quick-entry", Method: "POST", Path: draft + "/quick-entry", Want: 200,
		Body: map[string]any{"text": "= Answer each question with a full sentence.", "version": 1, "confirm": true}}, "super-admin")
	roles(Case{Name: "admin-write/worksheet-copy", Method: "POST", Path: draft + "/copy", Want: 200,
		Body: map[string]any{"code": "30.1", "courseId": c}}, "super-admin")

	// Editor (W9).
	roles(Case{Name: "admin-write/worksheet-create", Method: "POST", Path: courseWS + "/worksheets", Want: 200,
		Body: map[string]any{"code": "32.1", "title": "New sheet", "languageCode": "he", "expectedPoints": 20}})
	roles(Case{Name: "admin-write/worksheet-sheet-save", Method: "PUT", Path: draft, Want: 200,
		Prepare: func(t *testing.T) any {
			doc, err := ws.LoadEditor(context.Background(), f.draftSheet.ID)
			if err != nil {
				t.Fatal(err)
			}
			doc.Worksheet.Title = "Renamed"
			return doc.Worksheet
		}})
	roles(Case{Name: "admin-write/worksheet-item-create", Method: "POST", Path: draft + "/items", Want: 200,
		Body: map[string]any{"version": 1, "type": "instruction"}})
	roles(Case{Name: "admin-write/worksheet-reorder", Method: "POST", Path: draft + "/reorder", Want: 200,
		Prepare: func(t *testing.T) any {
			items, err := ws.ListItems(context.Background(), f.draftSheet.ID)
			if err != nil {
				t.Fatal(err)
			}
			var ids []int
			for _, it := range items {
				if it.ParentID == nil {
					ids = append(ids, it.ID)
				}
			}
			slices.Reverse(ids)
			return map[string]any{"version": 1, "parentId": nil, "itemIds": ids}
		}})
	roles(Case{Name: "admin-write/worksheet-publish", Method: "POST", Path: draft + "/publish", Want: 200,
		Body: map[string]any{"version": 1}})
	tryPath := fmt.Sprintf("%s/items/%d", sheet, f.sheet.ResponseItemID)
	roles(Case{Name: "admin-write/worksheet-try", Method: "POST", Path: tryPath + "/try", Want: 200,
		Body: map[string]any{"value": map[string]any{"text": "bah"}}})
	roles(Case{Name: "admin-write/worksheet-suggest", Method: "POST", Path: tryPath + "/suggest", Want: 200})
	roles(Case{Name: "admin/worksheet-item-templates", Method: "GET", Path: courseWS + "/item-templates", Want: 200})
	roles(Case{Name: "admin-write/worksheet-item-template-save", Method: "POST", Path: courseWS + "/item-templates", Want: 200,
		Body: map[string]any{"name": "Short answer", "body": map[string]any{"type": "response"}}})

	// Templates and copies (W10).
	roles(Case{Name: "admin/worksheet-templates", Method: "GET", Path: courseWS + "/worksheet-templates", Want: 200})
	roles(Case{Name: "admin-write/worksheet-template-save", Method: "POST", Path: courseWS + "/worksheet-templates", Want: 200,
		Body: map[string]any{"kind": "worksheet", "name": "weekly-z", "body": map[string]any{"text": "= Read the story."}}})
	fromTemplate := courseWS + "/worksheets/from-template"
	roles(Case{Name: "admin-write/worksheet-from-template", Method: "POST", Path: fromTemplate, Want: 200,
		Body: map[string]any{"name": "weekly-b", "code": "31.1", "title": "From a template"}})
	cs = append(cs,
		Case{Name: "admin-write/worksheet-from-template/course-admin/language", Method: "POST", Path: fromTemplate,
			As: f.sheetAdmin, Mutates: true, Want: 200,
			Body: map[string]any{"name": "weekly-b", "code": "31.2", "title": "Greek", "language": "grc"}},
		Case{Name: "admin-write/worksheet-from-template/course-admin/bad-language", Method: "POST", Path: fromTemplate,
			As: f.sheetAdmin, Mutates: true, Want: http.StatusBadRequest,
			Body: map[string]any{"name": "weekly-b", "code": "31.3", "title": "Latin", "language": "la"}},
	)
	if f.otherAdmin != "" {
		copySet := courseWS + "/worksheets/copy-set"
		body := map[string]any{"destCourseId": f.otherCourse}
		cs = append(cs,
			Case{Name: "admin-write/worksheet-copy-set/super-admin", Method: "POST", Path: copySet,
				As: f.super, Mutates: true, Want: 200,
				Prepare: func(t *testing.T) any { f.recodeSheets(t, f.otherCourse); return body }},
			// The source is its own course; the destination is not.
			Case{Name: "admin-write/worksheet-copy-set/course-admin-foreign-dest", Method: "POST", Path: copySet,
				As: f.sheetAdmin, Mutates: true, Want: http.StatusForbidden, Body: body},
			Case{Name: "admin-write/worksheet-copy-set/other-admin", Method: "POST", Path: copySet,
				As: f.otherAdmin, Mutates: true, Want: http.StatusForbidden, Body: body},
		)
	}

	// Paradigm charts (W11). Seeded chart ids equal their course ids.
	chart := fmt.Sprintf("%s/charts/%d", courseWS, c)
	foreignChart := fmt.Sprintf("/api/admin/courses/%d/charts/%d", f.otherCourse, c)
	def, key, err := ws.BuildChartFromTable("qatal", "\tאתה\nמָצָא\tמָצָאתָ")
	if err != nil {
		panic(err)
	}
	roles(Case{Name: "admin/worksheet-chart-shapes", Method: "GET", Path: "/api/admin/worksheets/chart-shapes", Want: 200}, "other-admin")
	roles(Case{Name: "admin-write/worksheet-chart-generate", Method: "POST", Path: courseWS + "/charts/generate", Want: 200,
		Body: map[string]any{"shape": "qatal", "table": "\tאתה\nמָצָא\tמָצָאתָ"}})
	roles(Case{Name: "admin-write/worksheet-chart-create", Method: "POST", Path: courseWS + "/charts", Want: 200,
		Body: map[string]any{"key": "12-new-qatal", "definition": def, "answerKey": key}})
	roles(Case{Name: "admin/worksheet-chart", Method: "GET", Path: chart, Want: 200})
	foreign(Case{Name: "admin/worksheet-chart", Method: "GET", Path: foreignChart})
	seededChart := func(t *testing.T) any {
		got, err := ws.GetChart(context.Background(), c)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]any{"key": got.Key, "definition": got.Definition, "answerKey": got.AnswerKey}
	}
	roles(Case{Name: "admin-write/worksheet-chart-update", Method: "PUT", Path: chart, Want: 200, Prepare: seededChart})
	foreign(Case{Name: "admin-write/worksheet-chart-update", Method: "PUT", Path: foreignChart, Prepare: seededChart})
	// A key change that takes a point from a graded chart answer.
	var lossChart int
	lossBody := func(confirm bool) func(t *testing.T) any {
		return func(t *testing.T) any {
			var body map[string]any
			lossChart, body = chartPointLoss(t, f.sheet, paid)
			body["confirmPointLoss"] = confirm
			return body
		}
	}
	lossPath := func(t *testing.T) string { return fmt.Sprintf("%s/charts/%d", courseWS, lossChart) }
	cs = append(cs,
		Case{Name: "admin-write/worksheet-chart-update/course-admin/point-loss", Method: "PUT", As: f.sheetAdmin,
			Mutates: true, Want: http.StatusConflict, Prepare: lossBody(false), PreparePath: lossPath},
		Case{Name: "admin-write/worksheet-chart-update/course-admin/point-loss-confirmed", Method: "PUT", As: f.sheetAdmin,
			Mutates: true, Want: 200, Prepare: lossBody(true), PreparePath: lossPath},
	)
	var newChart int
	makeChart := func(t *testing.T) any {
		got, err := ws.CreateChart(context.Background(), ws.Chart{CourseID: c, Key: "12-delete-me", Definition: def, AnswerKey: key})
		if err != nil {
			t.Fatal(err)
		}
		newChart = got.ID
		return nil
	}
	roles(Case{Name: "admin-write/worksheet-chart-delete", Method: "DELETE", Want: 200, Prepare: makeChart,
		PreparePath: func(t *testing.T) string { return fmt.Sprintf("%s/charts/%d", courseWS, newChart) }})
	foreign(Case{Name: "admin-write/worksheet-chart-delete", Method: "DELETE", Prepare: makeChart,
		PreparePath: func(t *testing.T) string {
			return fmt.Sprintf("/api/admin/courses/%d/charts/%d", f.otherCourse, newChart)
		}})

	// Library (W10). Seeded media and passage ids equal their course ids.
	media := fmt.Sprintf("%s/media/%d", lib, c)
	mediaBody := func(course int) map[string]any {
		return map[string]any{"courseId": course, "name": "Puppet Story 01a", "kind": "youtube", "url": "https://video.example.test/puppet-01a-v2"}
	}
	roles(Case{Name: "admin-write/worksheet-media-create", Method: "POST", Path: lib + "/media", Want: 200,
		Body: map[string]any{"courseId": c, "name": "New clip", "kind": "youtube", "url": "https://video.example.test/new"}})
	roles(Case{Name: "admin-write/worksheet-media-update", Method: "PUT", Path: media, Want: 200, Body: mediaBody(c)})
	foreign(Case{Name: "admin-write/worksheet-media-update", Method: "PUT", Path: media, Body: mediaBody(f.otherCourse)})
	roles(Case{Name: "admin-write/worksheet-media-delete", Method: "DELETE", Path: media + q, Want: http.StatusNoContent})
	foreign(Case{Name: "admin-write/worksheet-media-delete", Method: "DELETE", Path: media + oq})
	roles(Case{Name: "admin-write/worksheet-media-match", Method: "POST", Path: lib + "/media/match", Want: 200,
		Body: map[string]any{"courseId": c, "files": []string{"Puppet Story 01a.mp4"}}})
	roles(Case{Name: "admin-write/worksheet-media-upload", Method: "POST", Path: media + "/upload" + q, Want: 200,
		Body: map[string]any{"fileName": "clip.mp4"}})
	foreign(Case{Name: "admin-write/worksheet-media-upload", Method: "POST", Path: media + "/upload" + oq,
		Body: map[string]any{"fileName": "clip.mp4"}})
	bucket, object, err := ws.NewMediaObject(c, c, "clip.mp4", time.Unix(1700000000, 0))
	if err != nil {
		panic(err)
	}
	roles(Case{Name: "admin-write/worksheet-media-file", Method: "POST", Path: media + "/file" + q, Want: 200,
		Body: map[string]any{"filePath": object, "fileBucket": bucket}})
	foreign(Case{Name: "admin-write/worksheet-media-file", Method: "POST", Path: media + "/file" + oq,
		Body: map[string]any{"filePath": object, "fileBucket": bucket}})
	roles(Case{Name: "admin/worksheet-media-url", Method: "GET", Path: media + "/url" + q, Want: 200})
	foreign(Case{Name: "admin/worksheet-media-url", Method: "GET", Path: media + "/url" + oq})

	passage := fmt.Sprintf("%s/passages/%d", lib, c)
	roles(Case{Name: "admin-write/worksheet-passage-create", Method: "POST", Path: lib + "/passages", Want: 200,
		Body: map[string]any{"courseId": c, "name": "New passage", "languageCode": "he", "text": "וַיֵּלֶךְ הַמֶּלֶךְ"}})
	roles(Case{Name: "admin-write/worksheet-passage-update", Method: "PUT", Path: passage, Want: 200,
		Body: map[string]any{"courseId": c, "name": "Story 01a (edited)", "languageCode": "he"}})
	foreign(Case{Name: "admin-write/worksheet-passage-update", Method: "PUT", Path: passage,
		Body: map[string]any{"courseId": f.otherCourse, "name": "Story 01a (edited)", "languageCode": "he"}})
	roles(Case{Name: "admin-write/worksheet-passage-delete", Method: "DELETE", Path: passage + q, Want: http.StatusNoContent})
	foreign(Case{Name: "admin-write/worksheet-passage-delete", Method: "DELETE", Path: passage + oq})

	roles(Case{Name: "admin-write/worksheet-legend-defaults", Method: "POST", Path: lib + "/legend/defaults", Want: 200,
		Body: map[string]any{"courseId": c}})
	roles(Case{Name: "admin-write/worksheet-legend-create", Method: "POST", Path: lib + "/legend", Want: 200,
		Body: map[string]any{"courseId": c, "name": "Shepherd", "kind": ws.LegendCharacter, "label": "ש", "position": 0}})
	var legendID int
	makeLegend := func(t *testing.T) {
		got, err := ws.SaveLegend(context.Background(), ws.LegendEntry{CourseID: c, Name: "King", Kind: ws.LegendCharacter, Label: "מ"})
		if err != nil {
			t.Fatal(err)
		}
		legendID = got.ID
	}
	legendBody := func(course int) func(t *testing.T) any {
		return func(t *testing.T) any {
			makeLegend(t)
			return map[string]any{"courseId": course, "name": "King", "kind": ws.LegendCharacter, "label": "מֶ", "position": 0}
		}
	}
	legendPath := func(t *testing.T) string { return fmt.Sprintf("%s/legend/%d", lib, legendID) }
	roles(Case{Name: "admin-write/worksheet-legend-update", Method: "PUT", Want: 200, Prepare: legendBody(c), PreparePath: legendPath})
	foreign(Case{Name: "admin-write/worksheet-legend-update", Method: "PUT", Prepare: legendBody(f.otherCourse), PreparePath: legendPath})
	roles(Case{Name: "admin-write/worksheet-legend-delete", Method: "DELETE", Want: http.StatusNoContent,
		Prepare:     func(t *testing.T) any { makeLegend(t); return nil },
		PreparePath: func(t *testing.T) string { return legendPath(t) + q }})
	foreign(Case{Name: "admin-write/worksheet-legend-delete", Method: "DELETE",
		Prepare:     func(t *testing.T) any { makeLegend(t); return nil },
		PreparePath: func(t *testing.T) string { return legendPath(t) + oq }})

	storyLink := fmt.Sprintf("%s/worksheets/%d/story", lib, f.draftSheet.ID)
	roles(Case{Name: "admin-write/worksheet-story-link", Method: "PUT", Path: storyLink, Want: 200,
		Body: map[string]any{"courseId": c, "storyId": f.course1.ID, "version": 1}})
	foreign(Case{Name: "admin-write/worksheet-story-link", Method: "PUT", Path: storyLink,
		Body: map[string]any{"courseId": f.otherCourse, "storyId": nil, "version": 1}})

	// Review (W7): a student's answer waiting for the teacher, accepted.
	roles(Case{Name: "admin-write/worksheet-review-verdict", Method: "POST", Want: 200,
		Path: fmt.Sprintf("/api/admin/worksheets/items/%d/review", f.sheetChild),
		Prepare: func(t *testing.T) any {
			if _, err := ws.CheckForStudent(context.Background(), paid, f.sheet.ID, []int{f.sheetChild},
				[]ws.Answer{{ItemID: f.sheetChild, Value: json.RawMessage(`{"text":"the king went"}`)}}, time.Now()); err != nil {
				t.Fatal(err)
			}
			return map[string]any{"verdicts": []any{map[string]any{"userId": paid, "verdict": "accept", "feedback": "Good."}}}
		}})
	return cs
}

// recodeSheets moves the seeded worksheets of course to week 40 and up, so a
// copy of another course's set (the same codes) has room.
func (f *fixtures) recodeSheets(t *testing.T, course int) {
	t.Helper()
	ctx := context.Background()
	for _, ref := range f.ds.Worksheets {
		if ref.CourseID != course {
			continue
		}
		sheet, err := ws.GetWorksheet(ctx, ref.ID)
		if err != nil {
			t.Fatal(err)
		}
		sheet.Week += 40
		sheet.Code = fmt.Sprintf("%d.%d", sheet.Week, sheet.Part)
		if _, err := ws.UpdateWorksheet(ctx, sheet); err != nil {
			t.Fatal(err)
		}
	}
}

// chartPointLoss adds a chart, a grid item on sheet backed by it, and the
// student's correct answer to it, and returns the chart id and an update
// body whose new key marks that answer wrong.
func chartPointLoss(t *testing.T, sheet seed.WorksheetRef, student string) (int, map[string]any) {
	t.Helper()
	ctx := context.Background()
	def, key, err := ws.BuildChartFromTable("custom", "lexeme\tani\tatah\nמָצָא\tמָצָאתִי\tמָצָאתָ\n")
	if err != nil {
		t.Fatal(err)
	}
	chart, err := ws.CreateChart(ctx, ws.Chart{CourseID: sheet.CourseID, Key: "11-loss-qatal", Definition: def, AnswerKey: key})
	if err != nil {
		t.Fatal(err)
	}
	current, err := ws.GetWorksheet(ctx, sheet.ID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := ws.CreateItem(ctx, ws.Item{
		WorksheetID: sheet.ID, WorksheetVersion: current.Version,
		Type: ws.TypeGrid, Grading: ws.GradingAuto, Points: 1,
		Config: json.RawMessage(`{"chart_ref":{"chart_key":"11-loss-qatal","rows":["r1"]}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ws.CheckForStudent(ctx, student, sheet.ID, []int{item.ID}, []ws.Answer{{
		ItemID: item.ID, Value: json.RawMessage(`{"cells":{"r1/atah":"מצאת"}}`),
	}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	newDef, newKey, err := ws.BuildChartFromTable("custom", "lexeme\tani\tatah\nמָצָא\tמָצָאתִי\tמְצָאתֶם\n")
	if err != nil {
		t.Fatal(err)
	}
	return chart.ID, map[string]any{"key": chart.Key, "definition": newDef, "answerKey": newKey}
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

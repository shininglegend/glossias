package worksheets

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"glossias/src/auth"
	"glossias/src/pkg/database"
	"glossias/src/pkg/models"
	"glossias/src/pkg/testutil"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestGradebookMatrix(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	mockDB := database.NewMockDBTX()
	stubCourseAdmin(mockDB, 7)
	mockDB.StubQuery("name: GetCourse :one", courseRow(7), nil)
	mockDB.StubQuery("name: ListCourseSections :many", nil, nil)
	mockDB.StubQuery("name: ListGradebookStudents :many", [][]any{
		{"student-1", "ada@school.edu", "Ada Lovelace"},
	}, nil)
	mockDB.StubQuery("name: ListGradebookWorksheets :many", [][]any{
		{int32(4), "7.1", int32(7), int32(1), pgtype.Text{String: "Story", Valid: true}, mustNum(t, "20")},
	}, nil)
	when := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	mockDB.StubQuery("name: ListWorksheetScoresByCourse :many", [][]any{
		{"student-1", int32(4), "graded", mustNum(t, "15"), mustNum(t, "20"), int32(0),
			pgtype.Timestamptz{Time: when, Valid: true}, pgtype.Timestamptz{Time: when, Valid: true},
			"7.1", int32(7), int32(1), pgtype.Text{String: "Story", Valid: true}},
	}, nil)
	useMockDB(t, mockDB)

	req := gradebookRequest("/api/admin/worksheets/gradebook?course_id=7", nil)
	rr := assertQueryBudget(t, 7, h.matrix, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Success bool         `json:"success"`
		Data    ws.Gradebook `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Success || len(resp.Data.Students) != 1 || len(resp.Data.Worksheets) != 1 {
		t.Fatalf("body = %s", rr.Body.String())
	}
	cell := resp.Data.Students[0].Cells[0]
	if cell.Points == nil || *cell.Points != 15 || resp.Data.Students[0].TotalMax != 20 {
		t.Fatalf("cell = %+v total max %v", cell, resp.Data.Students[0].TotalMax)
	}
}

func TestGradebookExport(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	mockDB := database.NewMockDBTX()
	stubCourseAdmin(mockDB, 7)
	mockDB.StubQuery("name: GetCourse :one", courseRow(7), nil)
	mockDB.StubQuery("name: ListCourseSections :many", nil, nil)
	mockDB.StubQuery("name: ListGradebookStudents :many", [][]any{
		{"student-1", "ada@school.edu", "Ada"},
	}, nil)
	mockDB.StubQuery("name: ListGradebookWorksheets :many", [][]any{
		{int32(4), "7.1", int32(7), int32(1), pgtype.Text{String: "Story", Valid: true}, mustNum(t, "20")},
	}, nil)
	when := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	mockDB.StubQuery("name: ListWorksheetScoresByCourse :many", [][]any{
		{"student-1", int32(4), "graded", mustNum(t, "15"), mustNum(t, "20"), int32(0),
			pgtype.Timestamptz{Time: when, Valid: true}, pgtype.Timestamptz{Time: when, Valid: true},
			"7.1", int32(7), int32(1), pgtype.Text{}},
	}, nil)
	useMockDB(t, mockDB)

	req := gradebookRequest("/api/admin/worksheets/gradebook.csv?course_id=7", nil)
	rr := assertQueryBudget(t, 7, h.export, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	if got := rr.Header().Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Fatalf("content type = %q", got)
	}
	if body := rr.Body.String(); body != "Student ID,7.1\nada@school.edu,15\n" {
		t.Fatalf("csv = %q", body)
	}
}

func TestGradebookDetail(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	mockDB := database.NewMockDBTX()
	stubCourseAdmin(mockDB, 7)
	mockDB.StubQuery("name: GetUser :one", [][]any{{
		"student-1", "ada@school.edu", "Ada", pgtype.Bool{}, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}, nil)
	mockDB.StubQuery("name: GetWorksheet :one", worksheetRow(t, 4, 7, "published"), nil)
	mockDB.StubQuery("name: GetGradebookCellStudent :one", [][]any{{"student-1", "ada@school.edu", "Ada"}}, nil)
	mockDB.StubQuery("name: ListGradebookItems :many", [][]any{
		{int32(9), pgtype.Int4{}, int32(3), "duration", mustNum(t, "1"), "completion",
			[]byte(`{"prompt":{"type":"text","text":"Speed-read"},"pair_key":"01a"}`),
			[]byte(nil), pgtype.Timestamptz{}},
	}, nil)
	when := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	mockDB.StubQuery("name: ListGradebookResponses :many", [][]any{
		{int32(9), "", []byte(`{"minutes":1,"seconds":5}`), "correct",
			pgtype.Text{String: "completion", Valid: true}, pgtype.Text{}, mustNum(t, "1"),
			pgtype.Timestamptz{Time: when, Valid: true}},
	}, nil)
	mockDB.StubQuery("name: GetWorksheetScore :one", [][]any{
		{"student-1", int32(4), "graded", mustNum(t, "1"), mustNum(t, "1"), int32(0),
			pgtype.Timestamptz{Time: when, Valid: true}, pgtype.Timestamptz{Time: when, Valid: true}},
	}, nil)
	useMockDB(t, mockDB)

	req := gradebookRequest("/api/admin/worksheets/4/students/student-1?course_id=7", map[string]string{
		"id": "4", "userId": "student-1",
	})
	rr := assertQueryBudget(t, 7, h.detail, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Success bool               `json:"success"`
		Data    ws.GradebookDetail `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Success || len(resp.Data.Answers) != 1 || resp.Data.Answers[0].Prompt != "Speed-read" {
		t.Fatalf("body = %s", rr.Body.String())
	}
	if len(resp.Data.Answers[0].Parts) != 1 || resp.Data.Score == nil || resp.Data.Score.Points == nil || *resp.Data.Score.Points != 1 {
		t.Fatalf("detail = %+v", resp.Data)
	}
}

// Regression: the cell returned the name and email of any user id, course
// member or not.
func TestGradebookDetailHidesOutsiders(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	mockDB := database.NewMockDBTX()
	stubCourseAdmin(mockDB, 7)
	mockDB.StubQuery("name: GetUser :one", [][]any{{
		"stranger", "stranger@school.edu", "Stranger", pgtype.Bool{}, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}, nil)
	mockDB.StubQuery("name: GetWorksheet :one", worksheetRow(t, 4, 7, "published"), nil)
	useMockDB(t, mockDB)
	req := gradebookRequest("/api/admin/worksheets/4/students/stranger?course_id=7", map[string]string{
		"id": "4", "userId": "stranger",
	})
	rr := httptest.NewRecorder()
	h.detail(rr, req)
	if rr.Code != http.StatusNotFound || strings.Contains(rr.Body.String(), "stranger@school.edu") {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
}

func TestReadingSpeeds(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	mockDB := database.NewMockDBTX()
	stubCourseAdmin(mockDB, 7)
	mockDB.StubQuery("name: GetCourse :one", courseRow(7), nil)
	mockDB.StubQuery("name: ListCourseSections :many", nil, nil)
	mockDB.StubQuery("name: ListGradebookStudents :many", [][]any{
		{"student-1", "ada@school.edu", "Ada"},
	}, nil)
	when := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	mockDB.StubQuery("name: ListReadingSpeeds :many", [][]any{
		{"student-1", int32(4), "7.1", int32(7), int32(1), pgtype.Text{String: "Story", Valid: true},
			int32(9), int32(3),
			[]byte(`{"prompt":{"type":"text","text":"Speed-read"},"pair_key":"01a"}`),
			[]byte(`{"minutes":2,"seconds":0}`), "correct",
			pgtype.Timestamptz{Time: when, Valid: true}, pgtype.Timestamptz{}},
	}, nil)
	useMockDB(t, mockDB)

	req := gradebookRequest("/api/admin/worksheets/gradebook/reading-speed?course_id=7&user_id=student-1", nil)
	rr := assertQueryBudget(t, 6, h.speeds, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Data []ws.ReadingSpeed `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Data) != 1 || resp.Data[0].TotalSeconds != 120 || resp.Data[0].PairKey != "01a" {
		t.Fatalf("speeds = %+v", resp.Data)
	}
}

func TestGradebookRejectsStudentAndBadSection(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	mockDB := database.NewMockDBTX()
	mockDB.StubQuery("name: GetUser :one", [][]any{{
		"student-1", "ada@school.edu", "Ada", pgtype.Bool{}, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}, nil)
	mockDB.StubQuery("name: GetUserCourseAdminRights :many", nil, nil)
	useMockDB(t, mockDB)

	req := gradebookRequest("/api/admin/worksheets/gradebook?course_id=7", nil)
	rr := assertQueryBudget(t, 2, h.matrix, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("student status = %d, body: %s", rr.Code, rr.Body.String())
	}

	mockDB.StubQuery("name: GetUserCourseAdminRights :many", testutil.CourseAdminRightsRows(7), nil)
	mockDB.StubQuery("name: GetCourse :one", courseRow(7), nil)
	mockDB.StubQuery("name: ListCourseSections :many", nil, nil)
	req = gradebookRequest("/api/admin/worksheets/gradebook?course_id=7&section=99", nil)
	rr = assertQueryBudget(t, 4, h.matrix, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("section status = %d, body: %s", rr.Code, rr.Body.String())
	}

	req = gradebookRequest("/api/admin/worksheets/gradebook", nil)
	rr = assertQueryBudget(t, 0, h.matrix, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("missing course status = %d", rr.Code)
	}
}

func useMockDB(t *testing.T, mockDB *database.MockDBTX) {
	t.Helper()
	models.SetDB(mockDB)
	ws.SetDB(mockDB)
	t.Cleanup(func() {
		models.SetDB(struct{}{})
		ws.SetDB(struct{}{})
	})
}

func stubCourseAdmin(mockDB *database.MockDBTX, courseID int32) {
	mockDB.StubQuery("name: GetUser :one", [][]any{{
		"admin-1", "admin@school.edu", "Admin", pgtype.Bool{}, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}, nil)
	mockDB.StubQuery("name: GetUserCourseAdminRights :many", testutil.CourseAdminRightsRows(courseID), nil)
}

func courseRow(id int32) [][]any {
	return [][]any{{
		id, "HEBR-101", "Hebrew", pgtype.Text{}, false, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}
}

func worksheetRow(t *testing.T, id, course int32, status string) [][]any {
	t.Helper()
	return [][]any{{
		id, course, "7.1", int32(7), int32(1), pgtype.Text{String: "Story", Valid: true}, "he",
		pgtype.Int4{}, mustNum(t, "20"), status, pgtype.Timestamptz{}, pgtype.Timestamptz{},
		[]byte(`{}`), int32(1), pgtype.Text{}, pgtype.Timestamptz{}, pgtype.Timestamptz{},
	}}
}

func gradebookRequest(path string, vars map[string]string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if vars != nil {
		req = mux.SetURLVars(req, vars)
	}
	return req.WithContext(context.WithValue(req.Context(), auth.UserIDKey, "admin-1"))
}

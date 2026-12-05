package worksheets

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"glossias/src/auth"
	"glossias/src/pkg/database"
	"glossias/src/pkg/models"
	"glossias/src/pkg/testutil"
	ws "glossias/src/pkg/worksheets"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestImportQueryBudget(t *testing.T) {
	mock := database.NewMockDBTX()
	mock.StubQuery("name: GetUser :one", [][]any{{
		"admin-1", "a@example.com", "Admin", pgtype.Bool{Bool: true, Valid: true}, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}, nil)
	mock.StubQuery("name: CreateWorksheet :one", [][]any{testutil.WorksheetRow{ID: 9, CourseID: 1, Code: "12.1", Week: 12, Title: "Imported", SourceRef: "fixture"}.Row()}, nil)
	mock.StubQuery("name: CreateImportedWorksheetItems :many", [][]any{{int32(3), "i1"}}, nil)
	mock.StubQuery("name: CreateWorksheetRevision :one", [][]any{testutil.RevisionRow(9, `{"code":"12.1"}`, "import")}, nil)
	models.SetDB(mock)
	ws.SetDB(mock)
	t.Cleanup(func() {
		models.SetDB(struct{}{})
		ws.SetDB(struct{}{})
	})

	h := NewHandler(slog.New(slog.DiscardHandler))
	body := `{
		"courseId": 1,
		"worksheet": {"code": "12.1", "languageCode": "he", "title": "Imported"},
		"items": [{
			"clientId": "i1",
			"type": "instruction",
			"grading": "none",
			"points": 0,
			"config": {"prompt": {"type": "doc", "content": [{"type": "paragraph", "content": [{"type": "text", "text": "Imported directions.", "lang": "en"}]}]}}
		}]
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/admin/worksheets/import?course_id=1", strings.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), auth.UserIDKey, "admin-1"))
	rr := testutil.AssertQueryBudget(t, 6, http.HandlerFunc(h.Import), req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
}

func TestImportForbidden(t *testing.T) {
	mock := database.NewMockDBTX()
	mock.StubQuery("name: GetUser :one", [][]any{{
		"student-1", "s@example.com", "Student", pgtype.Bool{Bool: false, Valid: true}, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}, nil)
	models.SetDB(mock)
	ws.SetDB(mock)
	t.Cleanup(func() {
		models.SetDB(struct{}{})
		ws.SetDB(struct{}{})
	})
	h := NewHandler(slog.New(slog.DiscardHandler))
	req := httptest.NewRequest(http.MethodPost, "/api/admin/worksheets/import?course_id=1", strings.NewReader(`{}`))
	req = req.WithContext(context.WithValue(req.Context(), auth.UserIDKey, "student-1"))
	rr := httptest.NewRecorder()
	h.Import(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
}

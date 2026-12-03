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
	mock.StubQuery("name: CreateWorksheet :one", [][]any{wsRow(9, 1, "12.1")}, nil)
	mock.StubQuery("name: CreateImportedWorksheetItems :many", [][]any{{int32(3), "i1"}}, nil)
	mock.StubQuery("name: CreateWorksheetRevision :one", [][]any{revRow(9)}, nil)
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

func wsRow(id, course int32, code string) []any {
	return []any{
		id, course, code, int32(12), int32(1),
		pgtype.Text{String: "Imported", Valid: true},
		"he",
		pgtype.Int4{},
		pgtype.Numeric{},
		"draft",
		pgtype.Timestamptz{},
		pgtype.Timestamptz{},
		[]byte(`{"feedback":"per_item","graded_marks":[]}`),
		int32(1),
		pgtype.Text{String: "fixture", Valid: true},
		pgtype.Timestamptz{},
		pgtype.Timestamptz{},
	}
}

func revRow(worksheetID int32) []any {
	return []any{
		int64(1), worksheetID, []byte(`{"code":"12.1"}`), "import",
		pgtype.Text{String: "admin-1", Valid: true},
		pgtype.Timestamptz{},
	}
}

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

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestQuickEntryPreviewBudget(t *testing.T) {
	mock := database.NewMockDBTX()
	mock.StubQuery("name: GetUser :one", [][]any{superUser()}, nil)
	mock.StubQuery("name: GetWorksheet :one", [][]any{testutil.WorksheetRow{ID: 9, CourseID: 1, Title: "Imported", SourceRef: "fixture"}.Row()}, nil)
	models.SetDB(mock)
	ws.SetDB(mock)
	t.Cleanup(func() {
		models.SetDB(struct{}{})
		ws.SetDB(struct{}{})
	})
	h := NewHandler(slog.New(slog.DiscardHandler))
	body := `{"text":"= Answer each question with a full sentence.","version":1,"confirm":false}`
	req := httptest.NewRequest(http.MethodPost, "/api/admin/worksheets/9/quick-entry", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	req = req.WithContext(context.WithValue(req.Context(), auth.UserIDKey, "admin-1"))
	rr := testutil.AssertQueryBudget(t, 3, http.HandlerFunc(h.quickEntry), req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"type":"instruction"`) {
		t.Fatalf("body = %s", rr.Body.String())
	}
}

func TestQuickEntryConfirmBudget(t *testing.T) {
	mock := database.NewMockDBTX()
	mock.StubQuery("name: GetUser :one", [][]any{superUser()}, nil)
	mock.StubQuery("name: GetWorksheet :one", [][]any{testutil.WorksheetRow{ID: 9, CourseID: 1, Title: "Imported", SourceRef: "fixture"}.Row()}, nil)
	mock.StubExecRows("name: BumpWorksheetVersion", 1)
	mock.StubQuery("name: MaxWorksheetItemPosition :one", [][]any{{int32(0)}}, nil)
	mock.StubQuery("name: CreateImportedWorksheetItems :many", [][]any{{int32(4), "n1"}}, nil)
	mock.StubQuery("name: CountWorksheetScores :one", [][]any{{int32(0)}}, nil)
	mock.StubQuery("name: CreateWorksheetRevision :one", [][]any{testutil.RevisionRow(9, `{"code":"12.1"}`, "import")}, nil)
	models.SetDB(mock)
	ws.SetDB(mock)
	t.Cleanup(func() {
		models.SetDB(struct{}{})
		ws.SetDB(struct{}{})
	})
	h := NewHandler(slog.New(slog.DiscardHandler))
	body := `{"text":"= Answer each question with a full sentence.","version":1,"confirm":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/admin/worksheets/9/quick-entry", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	req = req.WithContext(context.WithValue(req.Context(), auth.UserIDKey, "admin-1"))
	rr := testutil.AssertQueryBudget(t, 12, http.HandlerFunc(h.quickEntry), req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body %s", rr.Code, rr.Body.String())
	}
}

func superUser() []any {
	return []any{"admin-1", "a@example.com", "Admin", pgtype.Bool{Bool: true, Valid: true}, pgtype.Timestamp{}, pgtype.Timestamp{}}
}

func TestFromTemplateRejectsUnknownLanguage(t *testing.T) {
	h, mock := newLibraryHandler(t)
	body := `{"name":"weekly-a","code":"3.1","language":"la"}`
	req := asAdmin(httptest.NewRequest(http.MethodPost, "/api/admin/courses/3/worksheets/from-template", strings.NewReader(body)))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	rr := httptest.NewRecorder()
	h.worksheetFromTemplate(rr, req)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "language") {
		t.Fatalf("status = %d body %s", rr.Code, rr.Body.String())
	}
	if n := len(mock.Calls("INSERT INTO worksheets")); n != 0 {
		t.Fatalf("inserts = %d, want none", n)
	}
}

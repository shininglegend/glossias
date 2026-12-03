package worksheets

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"glossias/src/auth"
	"glossias/src/pkg/database"
	"glossias/src/pkg/models"
	"glossias/src/pkg/testutil"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestEditorListBudget(t *testing.T) {
	h, _ := newLibraryHandler(t)
	req := asAdmin(httptest.NewRequest(http.MethodGet, "/api/admin/courses/3/worksheets", nil))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	rr := assertQueryBudget(t, 2, h.listEditorSheets, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
}

func TestLibraryListBudget(t *testing.T) {
	h, mock := newLibraryHandler(t)
	req := asAdmin(httptest.NewRequest(http.MethodGet, "/api/admin/worksheets/library?course_id=3", nil))
	rr := assertQueryBudget(t, 6, h.library, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Media    []ws.Media `json:"media"`
			Missing  []ws.Media `json:"missing"`
			Passages []any      `json:"passages"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Data.Media == nil || body.Data.Missing == nil {
		t.Fatalf("body = %s", rr.Body.String())
	}
	if n := len(mock.Calls("SELECT")); n < 5 {
		t.Errorf("list queries = %d, want at least 5", n)
	}
}

func TestMatchMediaBudget(t *testing.T) {
	h, mock := newLibraryHandler(t)
	mock.StubQuery("name: ListWorksheetMediaByCourse", [][]any{
		{int32(4), int32(3), "07a Verb Answers", "audio", pgtype.Text{}, pgtype.Text{}, pgtype.Text{}, pgtype.Int4{}},
		{int32(5), int32(3), "Puppet Story 01a", "youtube", pgtype.Text{String: "https://youtu.be/x", Valid: true}, pgtype.Text{}, pgtype.Text{}, pgtype.Int4{}},
	}, nil)
	payload, _ := json.Marshal(map[string]any{
		"courseId": 3,
		"files":    []string{"07a Verb Answers.mp3", "Puppet Story 01a.mp4", "other.pdf"},
	})
	req := asAdmin(httptest.NewRequest(http.MethodPost, "/api/admin/worksheets/library/media/match", bytes.NewReader(payload)))
	rr := assertQueryBudget(t, 2, h.matchMedia, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	var body struct {
		Data struct {
			Matches []ws.MediaMatch `json:"matches"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Data.Matches) != 3 {
		t.Fatalf("matches = %+v", body.Data.Matches)
	}
	if body.Data.Matches[0].Status != "matched" || body.Data.Matches[0].MediaID != 4 {
		t.Fatalf("first = %+v", body.Data.Matches[0])
	}
	if body.Data.Matches[1].Status != "filled" || body.Data.Matches[2].Status != "unmatched" {
		t.Fatalf("rest = %+v", body.Data.Matches[1:])
	}
}

func TestCreatePassageSplitsLines(t *testing.T) {
	h, mock := newLibraryHandler(t)
	lines := []byte(`[{"label":"1","text":"שָׁלוֹם","tokens":["שָׁלוֹם"]}]`)
	mock.StubQuery("name: CreateWorksheetPassage", [][]any{{
		int32(8), int32(3), "Jonah 2", pgtype.Int4{}, lines, "he", "hebrew", true, false,
	}}, nil)
	payload, _ := json.Marshal(map[string]any{
		"courseId":     3,
		"name":         "Jonah 2",
		"languageCode": "he",
		"text":         "שָׁלוֹם עוֹלָם\nאֵת־הָאִישׁ",
		"numbering":    "hebrew",
	})
	req := asAdmin(httptest.NewRequest(http.MethodPost, "/api/admin/worksheets/library/passages", bytes.NewReader(payload)))
	rr := assertQueryBudget(t, 2, h.createPassage, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	calls := mock.Calls("INSERT INTO worksheet_passages")
	if len(calls) != 1 {
		t.Fatalf("inserts = %d", len(calls))
	}
	var stored string
	for _, arg := range calls[0].Args {
		text, ok := arg.(pgtype.Text)
		if ok && text.Valid && stringsContains(text.String, "label") {
			stored = text.String
		}
	}
	var parsed []ws.PassageLine
	if err := json.Unmarshal([]byte(stored), &parsed); err != nil {
		t.Fatalf("stored lines %q: %v", stored, err)
	}
	if len(parsed) != 2 || parsed[0].Label != "א" || parsed[1].Label != "ב" {
		t.Fatalf("lines = %+v", parsed)
	}
	if len(parsed[1].Tokens) != 2 || parsed[1].Tokens[0] != "אֵת" {
		t.Fatalf("tokens = %+v", parsed[1].Tokens)
	}
}

func newLibraryHandler(t *testing.T) (*Handler, *database.MockDBTX) {
	t.Helper()
	mock := database.NewMockDBTX()
	mock.StubQuery("name: GetUser :one", [][]any{{
		"admin-1", "a@example.com", "Admin", pgtype.Bool{Bool: true, Valid: true}, pgtype.Timestamp{}, pgtype.Timestamp{},
	}}, nil)
	models.SetDB(mock)
	ws.SetDB(mock)
	t.Cleanup(func() {
		models.SetDB(struct{}{})
		ws.SetDB(struct{}{})
	})
	return NewHandler(slog.New(slog.DiscardHandler)), mock
}

func asAdmin(req *http.Request) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), auth.UserIDKey, "admin-1"))
}

func assertQueryBudget(t *testing.T, max int, handler http.HandlerFunc, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	return testutil.AssertQueryBudget(t, max, handler, req)
}

func stringsContains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || bytes.Contains([]byte(s), []byte(sub)))
}

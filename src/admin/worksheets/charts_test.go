package worksheets

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"glossias/src/apis/types"
	"glossias/src/auth"
	"glossias/src/pkg/database"
	"glossias/src/pkg/models"
	"glossias/src/pkg/testutil"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

func assertQueryBudget(t *testing.T, max int, handler http.HandlerFunc, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	return testutil.AssertQueryBudget(t, max, handler, req)
}

func superAdminDB(t *testing.T) *database.MockDBTX {
	t.Helper()
	mockDB := database.NewMockDBTX()
	now := pgtype.Timestamp{Time: time.Now(), Valid: true}
	mockDB.StubQuery("name: GetUser :one", [][]any{{
		"admin-1", "admin@example.com", "Admin",
		pgtype.Bool{Bool: true, Valid: true}, now, now,
	}}, nil)
	models.SetDB(mockDB)
	ws.SetDB(mockDB)
	t.Cleanup(func() {
		ws.SetDB(struct{}{})
		models.SetDB(struct{}{})
	})
	return mockDB
}

func asAdmin(req *http.Request) *http.Request {
	return req.WithContext(context.WithValue(req.Context(), auth.UserIDKey, "admin-1"))
}

func TestChartShapes(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	req := httptest.NewRequest(http.MethodGet, "/api/admin/worksheets/chart-shapes", nil)
	rr := assertQueryBudget(t, 0, h.shapes, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d %s", rr.Code, rr.Body)
	}
	var resp types.APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Success {
		t.Fatalf("body %s", rr.Body)
	}
}

func TestCreateChart(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	def, key, err := ws.BuildChart(ws.ShapeQatal, []ws.ChartVerb{{Lexeme: "מָצָא", Gloss: "find", Root: "מצא"}})
	if err != nil {
		t.Fatal(err)
	}
	mockDB := superAdminDB(t)
	mockDB.StubQuery("name: CreateWorksheetChart :one", [][]any{{
		int32(9), int32(3), "07-paal-qatal", []byte(def), []byte(key),
	}}, nil)

	body, _ := json.Marshal(map[string]any{
		"key": "07-paal-qatal", "definition": json.RawMessage(def), "answerKey": json.RawMessage(key),
	})
	req := httptest.NewRequest(http.MethodPost, "/api/admin/courses/3/charts", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	req = asAdmin(req)
	rr := assertQueryBudget(t, 2, h.create, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d %s", rr.Code, rr.Body)
	}
	if len(mockDB.Calls("CreateWorksheetChart")) != 1 {
		t.Fatal("chart was not inserted")
	}
}

func TestCreateChartRejectsItemKeyShape(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	superAdminDB(t)
	body := []byte(`{"key":"מָצָא","definition":{"shape":"qatal"},"answerKey":{"cells":{}}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/courses/3/charts", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	req = asAdmin(req)
	rr := assertQueryBudget(t, 1, h.create, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status %d %s", rr.Code, rr.Body)
	}
}

func TestGenerateChart(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	superAdminDB(t)
	body := []byte(`{"shape":"qatal","verbs":[{"lexeme":"מָצָא","gloss":"find","root":"מצא"}]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/admin/courses/3/charts/generate", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	req = asAdmin(req)
	rr := assertQueryBudget(t, 1, h.generate, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d %s", rr.Code, rr.Body)
	}
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			Definition struct {
				Rows []struct {
					GivenCol string `json:"given_col"`
				} `json:"rows"`
			} `json:"definition"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Success || resp.Data.Definition.Rows[0].GivenCol != "ani" {
		t.Fatalf("body %s", rr.Body)
	}
}

func TestChartRequiresAdmin(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	req := httptest.NewRequest(http.MethodGet, "/api/admin/courses/3/charts", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	rr := assertQueryBudget(t, 0, h.list, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rr.Code)
	}
}

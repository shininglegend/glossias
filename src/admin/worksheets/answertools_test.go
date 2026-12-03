package worksheets

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestTryAnswerBudget(t *testing.T) {
	h, mock := newLibraryHandler(t)
	mock.StubQuery("name: GetWorksheet :one", [][]any{{
		int32(9), int32(3), "7.1", int32(7), int32(1), pgtype.Text{String: "Story", Valid: true}, "he",
		pgtype.Int4{}, mustNum(t, "20"), "draft", pgtype.Timestamptz{}, pgtype.Timestamptz{},
		[]byte(`{"graded_marks":[]}`), int32(1), pgtype.Text{}, pgtype.Timestamptz{}, pgtype.Timestamptz{},
	}}, nil)
	mock.StubQuery("name: GetWorksheetItem :one", [][]any{{
		int32(4), int32(9), pgtype.Int4{}, int32(1), "response", int32(1),
		[]byte(`{"language":"en","size":"word","prompt":{"type":"text","text":"Write"}}`),
		[]byte(`{"accepted":["bah"]}`),
		mustNum(t, "1"), "auto", []string(nil), pgtype.Int4{}, []string{}, pgtype.Timestamptz{},
	}}, nil)

	body := bytes.NewBufferString(`{"value":{"text":"bah"}}`)
	req := asAdmin(httptest.NewRequest(http.MethodPost, "/api/admin/worksheets/9/items/4/try", body))
	req = mux.SetURLVars(req, map[string]string{"id": "9", "itemId": "4"})
	rr := assertQueryBudget(t, 3, h.tryAnswer, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Data ws.TryOutcome `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Data.Verdict != "exact match" {
		t.Fatalf("verdict = %+v", resp.Data)
	}
}

func TestItemTemplatesIncludeBuiltins(t *testing.T) {
	h, _ := newLibraryHandler(t)
	req := asAdmin(httptest.NewRequest(http.MethodGet, "/api/admin/courses/3/item-templates", nil))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	rr := assertQueryBudget(t, 2, h.itemTemplates, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rr.Code, rr.Body.String())
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("Speed-read")) {
		t.Fatalf("body = %s", rr.Body.String())
	}
}

func mustNum(t *testing.T, s string) pgtype.Numeric {
	t.Helper()
	var n pgtype.Numeric
	if err := n.Scan(s); err != nil {
		t.Fatal(err)
	}
	return n
}

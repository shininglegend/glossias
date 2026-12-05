package worksheets

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestReviewQueueBudget(t *testing.T) {
	h, mock := newLibraryHandler(t)
	var points pgtype.Numeric
	if err := points.Scan("2"); err != nil {
		t.Fatal(err)
	}
	now := pgtype.Timestamptz{Time: time.Unix(1_700_000_000, 0).UTC(), Valid: true}
	req := asAdmin(httptest.NewRequest(http.MethodGet, "/api/admin/worksheets/4/review", nil))
	req = mux.SetURLVars(req, map[string]string{"id": "4"})
	mock.StubQuery("name: GetWorksheet :one", [][]any{{
		int32(4), int32(3), "7.1", int32(7), int32(1),
		pgtype.Text{String: "Story", Valid: true}, "he", pgtype.Int4{}, pgtype.Numeric{},
		"published", pgtype.Timestamptz{}, pgtype.Timestamptz{}, []byte(`{}`), int32(2),
		pgtype.Text{}, now, now,
	}}, nil)
	mock.StubQuery("name: ListPendingTeacherQueue", [][]any{
		{"student-a", int32(9), "", []byte(`{"text":"beta"}`), "pending_teacher", pgtype.Text{String: "Close.", Valid: true},
			pgtype.Float4{Float32: 0.4, Valid: true}, now, int32(1), "response", points, "auto_then_ai",
			[]byte(`{"language":"en"}`), []byte(`{"accepted":["alpha"]}`)},
		{"student-b", int32(9), "", []byte(`{"text":"gama"}`), "pending_ai", pgtype.Text{},
			pgtype.Float4{}, now, int32(1), "response", points, "auto_then_ai",
			[]byte(`{"language":"en"}`), []byte(`{"accepted":["alpha"]}`)},
	}, nil)

	rr := assertQueryBudget(t, 3, h.reviewQueue, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body %s", rr.Code, rr.Body.String())
	}
	var body struct {
		Success bool           `json:"success"`
		Data    ws.ReviewQueue `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || len(body.Data.Groups) != 1 || len(body.Data.Groups[0].Answers) != 2 {
		t.Fatalf("queue = %+v", body.Data)
	}
	if body.Data.Groups[0].ItemID != 9 || body.Data.Groups[0].Answers[0].UserID != "student-a" ||
		body.Data.Groups[0].Answers[1].State != "pending_ai" {
		t.Fatalf("group = %+v", body.Data.Groups[0])
	}
	// The page sets answer direction from the sheet's language.
	if body.Data.Code != "7.1" || body.Data.Title != "Story" || body.Data.LanguageCode != "he" {
		t.Fatalf("sheet fields = %q %q %q", body.Data.Code, body.Data.Title, body.Data.LanguageCode)
	}
}

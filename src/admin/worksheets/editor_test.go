package worksheets

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

// Regression: the editor's item delete authorized the worksheet in the path
// and then soft-deleted whatever item id it was given, on any worksheet.
func TestDeleteEditorItemFromAnotherWorksheetIsNotFound(t *testing.T) {
	h, mock := newLibraryHandler(t)
	now := pgtype.Timestamptz{Time: time.Unix(1_700_000_000, 0).UTC(), Valid: true}
	mock.StubQuery("name: GetWorksheet :one", [][]any{{
		int32(10), int32(3), "7.1", int32(7), int32(1), pgtype.Text{}, "he", pgtype.Int4{},
		pgtype.Numeric{}, "draft", pgtype.Timestamptz{}, pgtype.Timestamptz{}, []byte(`{}`),
		int32(4), pgtype.Text{}, now, now,
	}}, nil)
	// Item 500 lives on worksheet 77, in another course.
	mock.StubQuery("name: GetWorksheetItem :one", [][]any{{
		int32(500), int32(77), pgtype.Int4{}, int32(1), "group", int32(1),
		[]byte(`{}`), []byte(nil), mustNum(t, "0"), "auto",
		[]string{}, pgtype.Int4{}, []string{}, pgtype.Timestamptz{},
	}}, nil)
	req := asAdmin(httptest.NewRequest(http.MethodDelete, "/api/admin/worksheets/10/items/500?version=4", nil))
	req = mux.SetURLVars(req, map[string]string{"id": "10", "itemId": "500"})
	rr := httptest.NewRecorder()
	h.editorItem(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d body %s", rr.Code, rr.Body.String())
	}
	if n := len(mock.Calls("UPDATE worksheet_items")) + len(mock.Calls("UPDATE worksheets")); n != 0 {
		t.Fatalf("writes = %d, want none", n)
	}
}

func TestWriteErrMapsEveryWorksheetError(t *testing.T) {
	h := NewHandler(slog.New(slog.DiscardHandler))
	for _, tc := range []struct {
		err    error
		status int
		msg    string
	}{
		{&ws.PointLossError{Losses: []ws.PointLoss{{UserID: "s1", Before: 2, After: 0}}}, http.StatusConflict, "confirm point loss"},
		{fmt.Errorf("save: %w", ws.ErrItemHasAnswers), http.StatusConflict, ws.ErrItemHasAnswers.Error()},
		{ws.ErrWorksheetHasAnswers, http.StatusConflict, ws.ErrWorksheetHasAnswers.Error()},
		{ws.ErrChartHasCells, http.StatusConflict, ws.ErrChartHasCells.Error()},
		{ws.ErrDuplicateCode, http.StatusConflict, "a worksheet with that code already exists"},
		{&ws.PublishError{}, http.StatusBadRequest, "publish blocked"},
		{ws.ErrConflict, http.StatusConflict, "edit conflict"},
	} {
		rr := httptest.NewRecorder()
		h.writeErr(rr, httptest.NewRequest(http.MethodGet, "/", nil), tc.err)
		var body struct {
			Error string          `json:"error"`
			Data  json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if rr.Code != tc.status || body.Error != tc.msg {
			t.Errorf("%v -> %d %q, want %d %q", tc.err, rr.Code, body.Error, tc.status, tc.msg)
		}
		if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("%v content type = %q", tc.err, ct)
		}
		if _, loss := tc.err.(*ws.PointLossError); loss && string(body.Data) != `[{"userId":"s1","before":2,"after":0}]` {
			t.Errorf("point loss data = %s", body.Data)
		}
	}
}

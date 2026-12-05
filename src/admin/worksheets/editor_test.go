package worksheets

import (
	"encoding/json"
	"fmt"
	"glossias/src/pkg/testutil"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgtype"
)

// Regression: the editor's item delete authorized the worksheet in the path
// and then soft-deleted whatever item id it was given, on any worksheet.
func TestDeleteEditorItemFromAnotherWorksheetIsNotFound(t *testing.T) {
	h, mock := newLibraryHandler(t)
	mock.StubQuery("name: GetWorksheet :one", [][]any{testutil.WorksheetRow{ID: 10, CourseID: 3, Settings: `{}`, Version: 4}.Row()}, nil)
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
		{ws.ErrLanguageLocked, http.StatusConflict, ws.ErrLanguageLocked.Error()},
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

// A language change on a worksheet students have answered is refused with
// the stored language and settings, so the editor can put them back.
func TestSaveSheetLanguageLocked(t *testing.T) {
	h, mock := newLibraryHandler(t)
	// The UPDATE matches no row (it is not stubbed) and the re-read shows the
	// same version: the language guard refused it.
	mock.StubQuery("name: GetWorksheet :one", [][]any{testutil.WorksheetRow{ID: 10, CourseID: 3, Version: 4}.Row()}, nil)
	body := `{"code":"7.1","week":7,"part":1,"languageCode":"grc","status":"draft","settings":{"feedback":"per_item","graded_marks":[]},"version":4}`
	req := asAdmin(httptest.NewRequest(http.MethodPut, "/api/admin/worksheets/10", strings.NewReader(body)))
	req = mux.SetURLVars(req, map[string]string{"id": "10"})
	rr := httptest.NewRecorder()
	h.saveEditorSheet(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("status = %d body %s", rr.Code, rr.Body.String())
	}
	var got struct {
		Error string `json:"error"`
		Data  struct {
			LanguageCode string          `json:"languageCode"`
			Settings     json.RawMessage `json:"settings"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Error != ws.ErrLanguageLocked.Error() || got.Data.LanguageCode != "he" || len(got.Data.Settings) == 0 {
		t.Fatalf("body = %s", rr.Body.String())
	}
	if n := len(mock.Calls("CreateWorksheetRevision")); n != 0 {
		t.Fatalf("revisions = %d, want none", n)
	}
}

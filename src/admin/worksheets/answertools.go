package worksheets

import (
	"encoding/json"
	"net/http"
	"strconv"

	"glossias/src/auth"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

func (h *Handler) tryAnswer(w http.ResponseWriter, r *http.Request) {
	sheet, item, ok := h.loadedEditorItem(w, r)
	if !ok {
		return
	}
	var body struct {
		Value json.RawMessage `json:"value"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	actor, _ := auth.GetUserIDWithOk(r)
	out, err := ws.TryItem(r.Context(), actor, sheet, item, body.Value)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, out)
}

func (h *Handler) suggestAnswers(w http.ResponseWriter, r *http.Request) {
	sheet, item, ok := h.loadedEditorItem(w, r)
	if !ok {
		return
	}
	actor, _ := auth.GetUserIDWithOk(r)
	h.ok(w, ws.SuggestAnswers(r.Context(), actor, sheet, item))
}

func (h *Handler) itemTemplates(w http.ResponseWriter, r *http.Request) {
	courseID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid course id")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	saved, err := ws.ListTemplates(r.Context(), courseID)
	if h.writeErr(w, r, err) {
		return
	}
	items := ws.BuiltinItemTemplates()
	for _, tpl := range saved {
		if tpl.Kind == "item" {
			items = append(items, tpl)
		}
	}
	h.ok(w, map[string]any{"templates": items})
}

func (h *Handler) saveItemTemplate(w http.ResponseWriter, r *http.Request) {
	courseID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid course id")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	var body struct {
		Name string          `json:"name"`
		Body json.RawMessage `json:"body"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	saved, err := ws.CreateTemplate(r.Context(), ws.Template{
		CourseID: courseID,
		Kind:     "item",
		Name:     body.Name,
		Body:     body.Body,
	})
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

func (h *Handler) loadedEditorItem(w http.ResponseWriter, r *http.Request) (ws.Worksheet, ws.Item, bool) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return ws.Worksheet{}, ws.Item{}, false
	}
	itemID, err := strconv.Atoi(mux.Vars(r)["itemId"])
	if err != nil || itemID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid item id")
		return ws.Worksheet{}, ws.Item{}, false
	}
	item, err := ws.GetItem(r.Context(), itemID)
	if h.writeErr(w, r, err) {
		return ws.Worksheet{}, ws.Item{}, false
	}
	if item.WorksheetID != sheet.ID {
		h.fail(w, http.StatusNotFound, "not found")
		return ws.Worksheet{}, ws.Item{}, false
	}
	return sheet, item, true
}

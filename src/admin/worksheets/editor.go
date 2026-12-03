package worksheets

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"glossias/src/apis/types"
	"glossias/src/auth"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

func (h *Handler) registerEditorRoutes(r *mux.Router) {
	r.HandleFunc("/courses/{id:[0-9]+}/worksheets", h.listEditorSheets).Methods(http.MethodGet)
	r.HandleFunc("/courses/{id:[0-9]+}/worksheets", h.createEditorSheet).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/editor", h.editorDoc).Methods(http.MethodGet)
	r.HandleFunc("/worksheets/{id:[0-9]+}", h.saveEditorSheet).Methods(http.MethodPut)
	r.HandleFunc("/worksheets/{id:[0-9]+}/items", h.createEditorItem).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/items/{itemId:[0-9]+}", h.editorItem).Methods(http.MethodPut, http.MethodDelete)
	r.HandleFunc("/worksheets/{id:[0-9]+}/reorder", h.reorderEditor).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/publish", h.publishEditor).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/revisions", h.editorRevisions).Methods(http.MethodGet)
	r.HandleFunc("/worksheets/{id:[0-9]+}/revisions/{revisionId:[0-9]+}/restore", h.restoreEditor).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/items/{itemId:[0-9]+}/try", h.tryAnswer).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/items/{itemId:[0-9]+}/suggest", h.suggestAnswers).Methods(http.MethodPost)
	r.HandleFunc("/courses/{id:[0-9]+}/item-templates", h.itemTemplates).Methods(http.MethodGet)
	r.HandleFunc("/courses/{id:[0-9]+}/item-templates", h.saveItemTemplate).Methods(http.MethodPost)
}

func (h *Handler) listEditorSheets(w http.ResponseWriter, r *http.Request) {
	courseID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid course id")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	sheets, err := ws.ListWorksheets(r.Context(), courseID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, map[string]any{"worksheets": sheets})
}

type createSheetBody struct {
	Code         string  `json:"code"`
	Title        string  `json:"title"`
	LanguageCode string  `json:"languageCode"`
	Points       float64 `json:"expectedPoints"`
}

func (h *Handler) createEditorSheet(w http.ResponseWriter, r *http.Request) {
	courseID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid course id")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	var body createSheetBody
	if !h.decode(w, r, &body) {
		return
	}
	week, part, err := ws.ParseCode(body.Code)
	if h.writeErr(w, r, err) {
		return
	}
	lang := body.LanguageCode
	if lang == "" {
		lang = ws.LangHebrew
	}
	points := body.Points
	sheet, err := ws.CreateWorksheet(r.Context(), ws.Worksheet{
		CourseID:       courseID,
		Code:           body.Code,
		Week:           week,
		Part:           part,
		Title:          body.Title,
		LanguageCode:   lang,
		ExpectedPoints: &points,
		Status:         ws.StatusDraft,
		Settings:       json.RawMessage(`{"feedback":"per_item","checks_per_item":1,"graded_marks":[]}`),
	})
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, sheet)
}

func (h *Handler) editorDoc(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	doc, err := ws.LoadEditor(r.Context(), sheet.ID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, doc)
}

func (h *Handler) saveEditorSheet(w http.ResponseWriter, r *http.Request) {
	current, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	var body ws.Worksheet
	if !h.decode(w, r, &body) {
		return
	}
	body.ID = current.ID
	body.CourseID = current.CourseID
	if body.Status == "" {
		body.Status = current.Status
	}
	if len(body.Settings) == 0 {
		body.Settings = current.Settings
	}
	saved, err := ws.UpdateWorksheet(r.Context(), body)
	if h.conflict(w, r, current.ID, err) {
		return
	}
	userID, _ := auth.GetUserIDWithOk(r)
	if err := ws.RecordRevision(r.Context(), current.ID, userID, "autosave"); h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

type itemBody struct {
	Version     int             `json:"version"`
	Type        string          `json:"type"`
	ParentID    *int            `json:"parentId"`
	Points      float64         `json:"points"`
	Grading     string          `json:"grading"`
	Config      json.RawMessage `json:"config"`
	AnswerKey   json.RawMessage `json:"answerKey"`
	GradedMarks []string        `json:"gradedMarks"`
	PassageID   *int            `json:"passageId"`
	ReviewFlags []string        `json:"reviewFlags"`
	Position    int             `json:"position"`
}

func (h *Handler) createEditorItem(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	var body itemBody
	if !h.decode(w, r, &body) {
		return
	}
	item := ws.Item{
		WorksheetID:      sheet.ID,
		WorksheetVersion: body.Version,
		ParentID:         body.ParentID,
		Type:             body.Type,
		Points:           body.Points,
		Grading:          body.Grading,
		Config:           body.Config,
		AnswerKey:        body.AnswerKey,
		GradedMarks:      body.GradedMarks,
		PassageID:        body.PassageID,
		ReviewFlags:      body.ReviewFlags,
		Position:         body.Position,
	}
	if len(item.Config) == 0 {
		fresh, err := ws.DefaultItem(body.Type)
		if h.writeErr(w, r, err) {
			return
		}
		item.Type = fresh.Type
		item.Config = fresh.Config
		item.Grading = fresh.Grading
		item.Points = fresh.Points
	}
	saved, err := ws.CreateItem(r.Context(), item)
	if h.conflict(w, r, sheet.ID, err) {
		return
	}
	userID, _ := auth.GetUserIDWithOk(r)
	if err := ws.RecordRevision(r.Context(), sheet.ID, userID, "autosave"); h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

func (h *Handler) editorItem(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		h.deleteEditorItem(w, r)
		return
	}
	h.saveEditorItem(w, r)
}

func (h *Handler) saveEditorItem(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	itemID, err := strconv.Atoi(mux.Vars(r)["itemId"])
	if err != nil || itemID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid item id")
		return
	}
	var body itemBody
	if !h.decode(w, r, &body) {
		return
	}
	saved, err := ws.UpdateItem(r.Context(), ws.Item{
		ID:               itemID,
		WorksheetID:      sheet.ID,
		WorksheetVersion: body.Version,
		ParentID:         body.ParentID,
		Type:             body.Type,
		Points:           body.Points,
		Grading:          body.Grading,
		Config:           body.Config,
		AnswerKey:        body.AnswerKey,
		GradedMarks:      body.GradedMarks,
		PassageID:        body.PassageID,
		ReviewFlags:      body.ReviewFlags,
		Position:         body.Position,
	})
	if h.conflict(w, r, sheet.ID, err) {
		return
	}
	userID, _ := auth.GetUserIDWithOk(r)
	if err := ws.RecordRevision(r.Context(), sheet.ID, userID, "autosave"); h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

func (h *Handler) deleteEditorItem(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	itemID, err := strconv.Atoi(mux.Vars(r)["itemId"])
	if err != nil || itemID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid item id")
		return
	}
	version, err := strconv.Atoi(r.URL.Query().Get("version"))
	if err != nil || version < 1 {
		h.fail(w, http.StatusBadRequest, "version is required")
		return
	}
	if err := ws.SoftDeleteItem(r.Context(), itemID, version); h.conflict(w, r, sheet.ID, err) {
		return
	}
	userID, _ := auth.GetUserIDWithOk(r)
	if err := ws.RecordRevision(r.Context(), sheet.ID, userID, "autosave"); h.writeErr(w, r, err) {
		return
	}
	h.ok(w, map[string]int{"version": version + 1})
}

type reorderBody struct {
	Version  int   `json:"version"`
	ParentID *int  `json:"parentId"`
	ItemIDs  []int `json:"itemIds"`
}

func (h *Handler) reorderEditor(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	var body reorderBody
	if !h.decode(w, r, &body) {
		return
	}
	version, err := ws.ReorderItems(r.Context(), sheet.ID, body.Version, body.ParentID, body.ItemIDs)
	if h.conflict(w, r, sheet.ID, err) {
		return
	}
	h.ok(w, map[string]int{"version": version})
}

func (h *Handler) publishEditor(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	var body struct {
		Version int `json:"version"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	userID, _ := auth.GetUserIDWithOk(r)
	doc, err := ws.Publish(r.Context(), sheet.ID, body.Version, userID)
	var blocked *ws.PublishError
	if errors.As(err, &blocked) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(types.APIResponse{Success: false, Error: "publish blocked", Data: blocked.Checklist})
		return
	}
	if h.conflict(w, r, sheet.ID, err) {
		return
	}
	h.ok(w, doc)
}

func (h *Handler) editorRevisions(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	revs, err := ws.ListRevisions(r.Context(), sheet.ID, 50)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, map[string]any{"revisions": revs})
}

func (h *Handler) restoreEditor(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	revisionID, err := strconv.Atoi(mux.Vars(r)["revisionId"])
	if err != nil || revisionID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid revision id")
		return
	}
	var body struct {
		Version int `json:"version"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	userID, _ := auth.GetUserIDWithOk(r)
	doc, err := ws.Restore(r.Context(), sheet.ID, revisionID, body.Version, userID)
	if h.conflict(w, r, sheet.ID, err) {
		return
	}
	h.ok(w, doc)
}

func (h *Handler) editorSheet(w http.ResponseWriter, r *http.Request) (ws.Worksheet, bool) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || id < 1 {
		h.fail(w, http.StatusBadRequest, "invalid worksheet id")
		return ws.Worksheet{}, false
	}
	sheet, err := ws.GetWorksheet(r.Context(), id)
	if h.writeErr(w, r, err) {
		return ws.Worksheet{}, false
	}
	if !h.allow(w, r, sheet.CourseID) {
		return ws.Worksheet{}, false
	}
	return sheet, true
}

func (h *Handler) conflict(w http.ResponseWriter, r *http.Request, worksheetID int, err error) bool {
	if err == nil {
		return false
	}
	if !errors.Is(err, ws.ErrConflict) {
		return h.writeErr(w, r, err)
	}
	current, getErr := ws.GetWorksheet(r.Context(), worksheetID)
	data := map[string]any{"version": 0}
	if getErr == nil {
		data["version"] = current.Version
		data["title"] = current.Title
		data["updatedAt"] = current.UpdatedAt
	}
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: false, Error: "edit conflict", Data: data})
	return true
}

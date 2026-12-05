package worksheets

import (
	"net/http"
	"strconv"

	"glossias/src/auth"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

func (h *Handler) registerComposeRoutes(r *mux.Router) {
	r.HandleFunc("/courses/{id:[0-9]+}/worksheet-templates", h.worksheetTemplates).Methods(http.MethodGet, http.MethodPost)
	r.HandleFunc("/courses/{id:[0-9]+}/worksheets/from-template", h.worksheetFromTemplate).Methods(http.MethodPost)
	r.HandleFunc("/courses/{id:[0-9]+}/worksheets/copy-set", h.copyWorksheetSet).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/quick-entry", h.quickEntry).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/copy", h.copyWorksheet).Methods(http.MethodPost)
}

func (h *Handler) worksheetTemplates(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseID(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		saved, err := ws.ListTemplates(r.Context(), courseID)
		if h.writeErr(w, r, err) {
			return
		}
		h.ok(w, map[string]any{"builtin": ws.BuiltinTemplates(), "saved": saved})
		return
	}
	var body ws.Template
	if !h.decode(w, r, &body) {
		return
	}
	body.CourseID = courseID
	saved, err := ws.CreateTemplate(r.Context(), body)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

type templateApplyBody struct {
	Name    string `json:"name"`
	Code    string `json:"code"`
	Title   string `json:"title"`
	Story   string `json:"story"`
	Chapter string `json:"chapter"`
	Cards   string `json:"cards"`
	Lecture string `json:"lecture"`
}

func (h *Handler) worksheetFromTemplate(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseID(w, r)
	if !ok {
		return
	}
	var body templateApplyBody
	if !h.decode(w, r, &body) {
		return
	}
	doc, err := ws.ApplyWorksheetTemplate(r.Context(), courseID, body.Name, body.Code, body.Title, ws.TemplateVars{
		Story: body.Story, Chapter: body.Chapter, Cards: body.Cards, Lecture: body.Lecture,
	})
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, doc)
}

type copySetBody struct {
	DestCourseID int `json:"destCourseId"`
}

func (h *Handler) copyWorksheetSet(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseID(w, r)
	if !ok {
		return
	}
	var body copySetBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.DestCourseID) {
		return
	}
	sheets, err := ws.CopyCourseSet(r.Context(), courseID, body.DestCourseID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, map[string]any{"worksheets": sheets})
}

type quickBody struct {
	Text    string `json:"text"`
	Version int    `json:"version"`
	Confirm bool   `json:"confirm"`
}

func (h *Handler) quickEntry(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	var body quickBody
	if !h.decode(w, r, &body) {
		return
	}
	if !body.Confirm {
		drafts, err := ws.ParseQuickEntry(body.Text)
		if h.writeErr(w, r, err) {
			return
		}
		h.ok(w, map[string]any{"items": drafts})
		return
	}
	userID, _ := auth.GetUserIDWithOk(r)
	doc, err := ws.CommitQuickEntry(r.Context(), sheet.ID, sheet.CourseID, body.Version, body.Text, userID)
	if h.conflict(w, r, sheet.ID, err) {
		return
	}
	h.ok(w, doc)
}

type copySheetBody struct {
	Code     string `json:"code"`
	CourseID int    `json:"courseId"`
}

func (h *Handler) copyWorksheet(w http.ResponseWriter, r *http.Request) {
	sheet, ok := h.editorSheet(w, r)
	if !ok {
		return
	}
	var body copySheetBody
	if !h.decode(w, r, &body) {
		return
	}
	dest := body.CourseID
	if dest == 0 {
		dest = sheet.CourseID
	}
	if dest != sheet.CourseID && !h.allow(w, r, dest) {
		return
	}
	copied, err := ws.CopyWorksheet(r.Context(), sheet.ID, dest, body.Code)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, copied)
}

func (h *Handler) courseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	courseID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid course id")
		return 0, false
	}
	if !h.allow(w, r, courseID) {
		return 0, false
	}
	return courseID, true
}

// Gradebook routes (W8). A course admin of the course, or a super admin, may read them.
package worksheets

import (
	"fmt"
	"net/http"
	"strconv"

	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

func (h *Handler) matrix(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseQuery(w, r)
	if !ok {
		return
	}
	book, err := ws.OpenGradebook(r.Context(), courseID, r.URL.Query().Get("section"))
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, book)
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseQuery(w, r)
	if !ok {
		return
	}
	book, err := ws.OpenGradebook(r.Context(), courseID, r.URL.Query().Get("section"))
	if h.writeErr(w, r, err) {
		return
	}
	body, err := ws.PopuliCSV(book)
	if h.writeErr(w, r, err) {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="gradebook-%d.csv"`, courseID))
	_, _ = w.Write(body)
}

func (h *Handler) speeds(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseQuery(w, r)
	if !ok {
		return
	}
	rows, err := ws.ReadingSpeeds(r.Context(), courseID, r.URL.Query().Get("section"), r.URL.Query().Get("user_id"))
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, rows)
}

func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseQuery(w, r)
	if !ok {
		return
	}
	worksheetID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil || worksheetID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid worksheet")
		return
	}
	studentID := mux.Vars(r)["userId"]
	if studentID == "" {
		h.fail(w, http.StatusBadRequest, "student is required")
		return
	}
	detail, err := ws.OpenGradebookCell(r.Context(), courseID, worksheetID, studentID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, detail)
}

// courseQuery reads course_id and applies the same admin check as the library.
func (h *Handler) courseQuery(w http.ResponseWriter, r *http.Request) (int, bool) {
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return 0, false
	}
	if !h.allow(w, r, courseID) {
		return 0, false
	}
	return courseID, true
}

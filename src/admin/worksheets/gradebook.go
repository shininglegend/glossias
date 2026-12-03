// Package worksheets serves the teacher gradebook under /api/admin/worksheets
// (WORKSHEETS.md task W8). A course admin of that course, or a super admin,
// may read it. Students may not.
package worksheets

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"glossias/src/apis/types"
	"glossias/src/auth"
	"glossias/src/pkg/models"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

// Handler serves the gradebook routes.
type Handler struct {
	log *slog.Logger
}

// NewHandler returns a Handler.
func NewHandler(logger *slog.Logger) *Handler {
	return &Handler{log: logger}
}

// RegisterRoutes mounts the gradebook on the /api/admin router.
func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/worksheets/gradebook", h.matrix).Methods("GET")
	r.HandleFunc("/worksheets/gradebook.csv", h.export).Methods("GET")
	r.HandleFunc("/worksheets/gradebook/reading-speed", h.speeds).Methods("GET")
	r.HandleFunc("/worksheets/{id:[0-9]+}/students/{userId}", h.detail).Methods("GET")
}

func (h *Handler) matrix(w http.ResponseWriter, r *http.Request) {
	_, courseID, ok := h.authorize(w, r)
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
	_, courseID, ok := h.authorize(w, r)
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
	_, courseID, ok := h.authorize(w, r)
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
	_, courseID, ok := h.authorize(w, r)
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

// authorize allows a course admin of course_id, or a super admin.
func (h *Handler) authorize(w http.ResponseWriter, r *http.Request) (string, int, bool) {
	userID, ok := auth.GetUserIDWithOk(r)
	if !ok {
		h.fail(w, http.StatusUnauthorized, "Unauthorized")
		return "", 0, false
	}
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return "", 0, false
	}
	if !auth.IsCourseOrSuperAdmin(r.Context(), userID, int32(courseID)) {
		h.fail(w, http.StatusUnauthorized, "Unauthorized")
		return "", 0, false
	}
	return userID, courseID, true
}

func (h *Handler) writeErr(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	switch {
	case errors.Is(err, ws.ErrNotFound), errors.Is(err, models.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not found")
	case errors.Is(err, models.ErrInvalidSectionFilter):
		h.fail(w, http.StatusBadRequest, "invalid section")
	case errors.Is(err, ws.ErrInvalid):
		h.fail(w, http.StatusBadRequest, "invalid request")
	default:
		h.log.Error("gradebook request failed", "error", err, "path", r.URL.Path)
		h.fail(w, http.StatusInternalServerError, "internal server error")
	}
	return true
}

func (h *Handler) fail(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: false, Error: msg})
}

func (h *Handler) ok(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: true, Data: data})
}

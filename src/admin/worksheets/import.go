package worksheets

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"glossias/src/auth"
	ws "glossias/src/pkg/worksheets"
)

const maxImportBytes = 8 << 20

// Import stores one Hebrew worksheet draft. The body is validated against the
// item-type schemas. Word files are parsed by the importer, not here.
func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDWithOk(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		http.Error(w, "course_id is required", http.StatusBadRequest)
		return
	}
	if !auth.IsCourseOrSuperAdmin(r.Context(), userID, int32(courseID)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	var in ws.ImportRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if in.CourseID != 0 && in.CourseID != courseID {
		http.Error(w, "course_id does not match the draft", http.StatusBadRequest)
		return
	}
	in.CourseID = courseID
	in.SavedBy = userID
	in.Replace = r.URL.Query().Get("replace") == "1"
	result, err := ws.ImportDraft(r.Context(), in)
	if err != nil {
		h.writeImportErr(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(result); err != nil {
		h.log.Error("encode worksheet import", "error", err)
	}
}

func (h *Handler) writeImportErr(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ws.ErrInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, ws.ErrConflict), errors.Is(err, ws.ErrWorksheetHasAnswers):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ws.ErrNotFound):
		http.Error(w, "Not found", http.StatusNotFound)
	default:
		h.log.Error("worksheet import", "error", err, "path", r.URL.Path)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

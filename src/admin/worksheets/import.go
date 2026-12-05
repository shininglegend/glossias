package worksheets

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"glossias/src/apis/types"
	"glossias/src/auth"
	ws "glossias/src/pkg/worksheets"
)

const maxImportBytes = 8 << 20

// Import stores one Hebrew worksheet draft. The body is validated against the
// item-type schemas. Word files are parsed by the importer, not here.
func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserIDWithOk(r)
	if !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return
	}
	if !auth.IsCourseOrSuperAdmin(r.Context(), userID, int32(courseID)) {
		h.fail(w, http.StatusForbidden, "forbidden")
		return
	}
	var in ws.ImportRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes)
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if in.CourseID != 0 && in.CourseID != courseID {
		h.fail(w, http.StatusBadRequest, "course_id does not match the draft")
		return
	}
	in.CourseID = courseID
	in.SavedBy = userID
	in.Replace = r.URL.Query().Get("replace") == "1"
	result, err := ws.ImportDraft(r.Context(), in)
	if errors.Is(err, ws.ErrConflict) {
		// The import's conflicts (published, edited since import) say what
		// to do next; the generic "edit conflict" would not.
		h.fail(w, http.StatusConflict, err.Error())
		return
	}
	if h.writeErr(w, r, err) {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: true, Data: result})
}

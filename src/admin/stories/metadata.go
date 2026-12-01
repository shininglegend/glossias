// glossias/src/admin/stories/metadata.go
package stories

import (
	"encoding/json"
	"glossias/src/auth"
	"glossias/src/pkg/models"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type MetadataResponse struct {
	Story   *models.Story `json:"story"`
	Success bool          `json:"success"`
}

func (h *Handler) metadataHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	storyID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid story ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleGetMetadata(w, r, storyID)
	case http.MethodPut:
		h.handleUpdateMetadata(w, r, storyID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) handleGetMetadata(w http.ResponseWriter, r *http.Request, storyID int) {
	story, err := models.GetStoryData(r.Context(), storyID, auth.GetUserID(r))
	if err != nil {
		if err == models.ErrNotFound {
			http.Error(w, "Story not found", http.StatusNotFound)
			return
		}
		h.log.Error("Failed to fetch story metadata", "error", err, "storyID", storyID)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	linkedIDs, err := models.ListStoryCourseIDs(r.Context(), int32(storyID))
	if err != nil {
		h.log.Error("Failed to list linked courses", "error", err, "storyID", storyID)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	story.Metadata.LinkedCourseIDs = linkedIDs

	json.NewEncoder(w).Encode(MetadataResponse{
		Story:   story,
		Success: true,
	})
}

func (h *Handler) handleUpdateMetadata(w http.ResponseWriter, r *http.Request, storyID int) {
	var metadata models.StoryMetadata
	if err := json.NewDecoder(r.Body).Decode(&metadata); err != nil {
		h.log.Debug("Invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := auth.GetUserIDWithOk(r)
	if !ok || !canAssignStoryCourse(r, userID, metadata.CourseID) {
		http.Error(w, "Forbidden: not a course admin", http.StatusForbidden)
		return
	}

	if err := models.EditStoryMetadata(r.Context(), storyID, metadata); err != nil {
		h.log.Error("Failed to update metadata", "error", err, "storyID", storyID)
		http.Error(w, "Failed to update metadata", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

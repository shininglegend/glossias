// Package worksheets serves the professor library (W10), paradigm charts (W11),
// and the gradebook (W8) under /api/admin.
package worksheets

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"glossias/src/apis/types"
	"glossias/src/auth"
	"glossias/src/pkg/models"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

const maxBodyBytes = 1 << 20

const signedURLExpiry = 60 * 60

// Handler serves the shared-library routes.
type Handler struct {
	log *slog.Logger
	now func() time.Time
}

// NewHandler returns a Handler that uses the wall clock.
func NewHandler(logger *slog.Logger) *Handler {
	return &Handler{log: logger, now: time.Now}
}

// RegisterRoutes mounts the library, paradigm charts, and gradebook on the /api/admin router.
func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/worksheets/gradebook", h.matrix).Methods(http.MethodGet)
	r.HandleFunc("/worksheets/gradebook.csv", h.export).Methods(http.MethodGet)
	r.HandleFunc("/worksheets/gradebook/reading-speed", h.speeds).Methods(http.MethodGet)
	r.HandleFunc("/worksheets/{id:[0-9]+}/students/{userId}", h.detail).Methods(http.MethodGet)

	lib := r.PathPrefix("/worksheets/library").Subrouter()
	lib.HandleFunc("", h.library).Methods(http.MethodGet)
	lib.HandleFunc("/media/match", h.matchMedia).Methods(http.MethodPost)
	lib.HandleFunc("/media", h.createMedia).Methods(http.MethodPost)
	lib.HandleFunc("/media/{id:[0-9]+}", h.media).Methods(http.MethodPut, http.MethodDelete)
	lib.HandleFunc("/media/{id:[0-9]+}/upload", h.uploadMedia).Methods(http.MethodPost)
	lib.HandleFunc("/media/{id:[0-9]+}/file", h.attachMedia).Methods(http.MethodPost)
	lib.HandleFunc("/media/{id:[0-9]+}/url", h.mediaURL).Methods(http.MethodGet)
	lib.HandleFunc("/passages", h.createPassage).Methods(http.MethodPost)
	lib.HandleFunc("/passages/{id:[0-9]+}", h.passage).Methods(http.MethodPut, http.MethodDelete)
	lib.HandleFunc("/legend/defaults", h.legendDefaults).Methods(http.MethodPost)
	lib.HandleFunc("/legend", h.createLegend).Methods(http.MethodPost)
	lib.HandleFunc("/legend/{id:[0-9]+}", h.legend).Methods(http.MethodPut, http.MethodDelete)
	lib.HandleFunc("/worksheets/{id:[0-9]+}/story", h.storyLink).Methods(http.MethodPut)
	h.registerChartRoutes(r)
	h.registerEditorRoutes(r)
	h.registerComposeRoutes(r)
	r.HandleFunc("/worksheets/import", h.Import).Methods(http.MethodPost)
	r.HandleFunc("/worksheets/{id:[0-9]+}/review", h.reviewQueue).Methods(http.MethodGet)
	r.HandleFunc("/worksheets/items/{id:[0-9]+}/review", h.applyReview).Methods(http.MethodPost)
}

func (h *Handler) library(w http.ResponseWriter, r *http.Request) {
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	lib, err := ws.LoadLibrary(r.Context(), courseID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, lib)
}

type mediaBody struct {
	CourseID  int    `json:"courseId"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	URL       string `json:"url"`
	StoryID   *int   `json:"storyId"`
	ClearFile bool   `json:"clearFile"`
}

func (h *Handler) createMedia(w http.ResponseWriter, r *http.Request) {
	var body mediaBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.CourseID) {
		return
	}
	media, err := h.mediaFromBody(r, body, ws.Media{})
	if h.writeErr(w, r, err) {
		return
	}
	saved, err := ws.CreateMedia(r.Context(), media)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

func (h *Handler) media(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	switch r.Method {
	case http.MethodDelete:
		h.deleteMedia(w, r, id)
	default:
		h.updateMedia(w, r, id)
	}
}

func (h *Handler) updateMedia(w http.ResponseWriter, r *http.Request, id int) {
	var body mediaBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.CourseID) {
		return
	}
	current, err := ws.GetMedia(r.Context(), id)
	if h.writeErr(w, r, err) {
		return
	}
	if current.CourseID != body.CourseID {
		h.fail(w, http.StatusNotFound, "not found")
		return
	}
	media, err := h.mediaFromBody(r, body, current)
	if h.writeErr(w, r, err) {
		return
	}
	saved, err := ws.UpdateMedia(r.Context(), media)
	if h.writeErr(w, r, err) {
		return
	}
	if body.ClearFile && current.Bucket != "" && current.FilePath != "" {
		h.removeObject(r, current.ID, current.Bucket, current.FilePath)
	}
	h.ok(w, saved)
}

func (h *Handler) deleteMedia(w http.ResponseWriter, r *http.Request, id int) {
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	current, err := ws.GetMedia(r.Context(), id)
	if h.writeErr(w, r, err) {
		return
	}
	if current.CourseID != courseID {
		h.fail(w, http.StatusNotFound, "not found")
		return
	}
	if err := ws.DeleteMedia(r.Context(), id); h.writeErr(w, r, err) {
		return
	}
	if current.Bucket != "" && current.FilePath != "" {
		h.removeObject(r, current.ID, current.Bucket, current.FilePath)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) mediaFromBody(r *http.Request, body mediaBody, current ws.Media) (ws.Media, error) {
	kind := strings.TrimSpace(body.Kind)
	url := strings.TrimSpace(body.URL)
	if kind == "" && url != "" {
		kind = ws.KindForURL(url)
	}
	if body.StoryID != nil {
		if err := ws.CheckStoryInCourse(r.Context(), body.CourseID, *body.StoryID); err != nil {
			return ws.Media{}, err
		}
	}
	media := ws.Media{
		ID:       current.ID,
		CourseID: body.CourseID,
		Name:     strings.TrimSpace(body.Name),
		Kind:     kind,
		URL:      url,
		Bucket:   current.Bucket,
		FilePath: current.FilePath,
		StoryID:  body.StoryID,
	}
	if body.ClearFile {
		media.Bucket = ""
		media.FilePath = ""
	}
	return media, nil
}

type matchBody struct {
	CourseID int      `json:"courseId"`
	Files    []string `json:"files"`
}

func (h *Handler) matchMedia(w http.ResponseWriter, r *http.Request) {
	var body matchBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.CourseID) {
		return
	}
	if len(body.Files) == 0 {
		h.fail(w, http.StatusBadRequest, "files is required")
		return
	}
	media, err := ws.ListMedia(r.Context(), body.CourseID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, map[string]any{"matches": ws.MatchMediaFiles(media, body.Files)})
}

type uploadBody struct {
	FileName string `json:"fileName"`
}

func (h *Handler) uploadMedia(w http.ResponseWriter, r *http.Request) {
	var body uploadBody
	if !h.decode(w, r, &body) {
		return
	}
	media, ok := h.mediaInCourse(w, r, pathID(r))
	if !ok {
		return
	}
	bucket, objectPath, err := ws.NewMediaObject(media.CourseID, media.ID, body.FileName, h.now())
	if h.writeErr(w, r, err) {
		return
	}
	uploadURL, err := models.GenerateSignedUploadURL(r.Context(), bucket, objectPath)
	if err != nil {
		h.log.Error("worksheet media upload url failed", "error", err, "media", media.ID)
		h.fail(w, http.StatusInternalServerError, "internal server error")
		return
	}
	h.ok(w, map[string]string{
		"uploadUrl":  uploadURL,
		"filePath":   objectPath,
		"fileBucket": bucket,
	})
}

type fileBody struct {
	FilePath   string `json:"filePath"`
	FileBucket string `json:"fileBucket"`
}

func (h *Handler) attachMedia(w http.ResponseWriter, r *http.Request) {
	var body fileBody
	if !h.decode(w, r, &body) {
		return
	}
	if _, ok := h.mediaInCourse(w, r, pathID(r)); !ok {
		return
	}
	saved, prevBucket, prevPath, err := ws.AttachMediaFile(r.Context(), pathID(r), body.FileBucket, body.FilePath)
	if h.writeErr(w, r, err) {
		return
	}
	if prevPath != "" && (prevBucket != saved.Bucket || prevPath != saved.FilePath) {
		h.removeObject(r, saved.ID, prevBucket, prevPath)
	}
	h.ok(w, saved)
}

func (h *Handler) mediaURL(w http.ResponseWriter, r *http.Request) {
	media, ok := h.mediaInCourse(w, r, pathID(r))
	if !ok {
		return
	}
	if media.URL != "" {
		h.ok(w, map[string]string{"url": media.URL})
		return
	}
	if media.Bucket == "" || media.FilePath == "" {
		h.fail(w, http.StatusNotFound, "not found")
		return
	}
	signed, err := models.GetSignedURLForPath(r.Context(), media.Bucket, media.FilePath, signedURLExpiry)
	if err != nil {
		h.log.Error("worksheet media read url failed", "error", err, "media", media.ID)
		h.fail(w, http.StatusInternalServerError, "internal server error")
		return
	}
	h.ok(w, map[string]string{"url": signed})
}

// mediaInCourse loads a row and checks the caller may edit its course.
// course_id in the query must match the row.
func (h *Handler) mediaInCourse(w http.ResponseWriter, r *http.Request, id int) (ws.Media, bool) {
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return ws.Media{}, false
	}
	if !h.allow(w, r, courseID) {
		return ws.Media{}, false
	}
	media, err := ws.GetMedia(r.Context(), id)
	if h.writeErr(w, r, err) {
		return ws.Media{}, false
	}
	if media.CourseID != courseID {
		h.fail(w, http.StatusNotFound, "not found")
		return ws.Media{}, false
	}
	return media, true
}

type passageBody struct {
	CourseID         int     `json:"courseId"`
	Name             string  `json:"name"`
	LanguageCode     string  `json:"languageCode"`
	StoryID          *int    `json:"storyId"`
	Text             *string `json:"text"`
	FromStory        bool    `json:"fromStory"`
	Numbering        string  `json:"numbering"`
	ShowVowels       *bool   `json:"showVowels"`
	ShowCantillation *bool   `json:"showCantillation"`
}

func (h *Handler) createPassage(w http.ResponseWriter, r *http.Request) {
	h.savePassage(w, r, 0)
}

func (h *Handler) passage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		h.deletePassage(w, r, pathID(r))
		return
	}
	h.savePassage(w, r, pathID(r))
}

func (h *Handler) savePassage(w http.ResponseWriter, r *http.Request, id int) {
	var body passageBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.CourseID) {
		return
	}
	saved, err := ws.SavePassage(r.Context(), ws.PassageDraft{
		ID:               id,
		CourseID:         body.CourseID,
		Name:             body.Name,
		LanguageCode:     body.LanguageCode,
		StoryID:          body.StoryID,
		Text:             body.Text,
		FromStory:        body.FromStory,
		Numbering:        body.Numbering,
		ShowVowels:       body.ShowVowels,
		ShowCantillation: body.ShowCantillation,
	})
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

func (h *Handler) deletePassage(w http.ResponseWriter, r *http.Request, id int) {
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	current, err := ws.GetPassage(r.Context(), id)
	if h.writeErr(w, r, err) {
		return
	}
	if current.CourseID != courseID {
		h.fail(w, http.StatusNotFound, "not found")
		return
	}
	if err := ws.DeletePassage(r.Context(), id); h.writeErr(w, r, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type legendBody struct {
	CourseID int    `json:"courseId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Label    string `json:"label"`
	MediaID  *int   `json:"mediaId"`
	Position int    `json:"position"`
}

func (h *Handler) createLegend(w http.ResponseWriter, r *http.Request) {
	h.saveLegend(w, r, 0)
}

func (h *Handler) legend(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		h.deleteLegend(w, r, pathID(r))
		return
	}
	h.saveLegend(w, r, pathID(r))
}

func (h *Handler) saveLegend(w http.ResponseWriter, r *http.Request, id int) {
	var body legendBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.CourseID) {
		return
	}
	saved, err := ws.SaveLegend(r.Context(), ws.LegendEntry{
		ID:       id,
		CourseID: body.CourseID,
		Name:     body.Name,
		Kind:     body.Kind,
		Label:    body.Label,
		MediaID:  body.MediaID,
		Position: body.Position,
	})
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, saved)
}

func (h *Handler) deleteLegend(w http.ResponseWriter, r *http.Request, id int) {
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return
	}
	if !h.allow(w, r, courseID) {
		return
	}
	if err := ws.DeleteLegend(r.Context(), courseID, id); h.writeErr(w, r, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type courseBody struct {
	CourseID int `json:"courseId"`
}

func (h *Handler) legendDefaults(w http.ResponseWriter, r *http.Request) {
	var body courseBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.CourseID) {
		return
	}
	entries, err := ws.EnsureLegendDefaults(r.Context(), body.CourseID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, entries)
}

type storyBody struct {
	CourseID int  `json:"courseId"`
	StoryID  *int `json:"storyId"`
	Version  int  `json:"version"`
}

func (h *Handler) storyLink(w http.ResponseWriter, r *http.Request) {
	var body storyBody
	if !h.decode(w, r, &body) {
		return
	}
	if !h.allow(w, r, body.CourseID) {
		return
	}
	link, err := ws.SetStoryLink(r.Context(), body.CourseID, pathID(r), body.Version, body.StoryID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, link)
}

// removeObject deletes a storage object that library row mediaID no longer
// uses, unless another row still points at it: a course copied to a new
// term shares its source's objects.
func (h *Handler) removeObject(r *http.Request, mediaID int, bucket, objectPath string) {
	shared, err := ws.MediaObjectShared(r.Context(), mediaID, bucket, objectPath)
	if err != nil {
		h.log.Warn("worksheet media object left in storage; could not check other references", "error", err, "bucket", bucket, "path", objectPath)
		return
	}
	if shared {
		return
	}
	if err := models.DeleteStorageObject(r.Context(), bucket, objectPath); err != nil {
		h.log.Warn("worksheet media object left in storage", "error", err, "bucket", bucket, "path", objectPath)
	}
}

func (h *Handler) allow(w http.ResponseWriter, r *http.Request, courseID int) bool {
	userID, ok := auth.GetUserIDWithOk(r)
	if !ok {
		h.fail(w, http.StatusUnauthorized, "unauthorized")
		return false
	}
	if !auth.IsCourseOrSuperAdmin(r.Context(), userID, int32(courseID)) {
		h.fail(w, http.StatusForbidden, "forbidden")
		return false
	}
	return true
}

func pathID(r *http.Request) int {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	return id
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}

// writeErr is the one mapping from worksheet errors to responses for every
// admin worksheet route.
func (h *Handler) writeErr(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	var loss *ws.PointLossError
	var blocked *ws.PublishError
	switch {
	case errors.As(err, &loss):
		h.failData(w, http.StatusConflict, "confirm point loss", loss.Losses)
	case errors.As(err, &blocked):
		h.failData(w, http.StatusBadRequest, "publish blocked", blocked.Checklist)
	case errors.Is(err, ws.ErrNotFound), errors.Is(err, models.ErrNotFound):
		h.fail(w, http.StatusNotFound, "not found")
	case errors.Is(err, ws.ErrConflict):
		h.fail(w, http.StatusConflict, "edit conflict")
	case errors.Is(err, ws.ErrItemHasAnswers):
		h.fail(w, http.StatusConflict, ws.ErrItemHasAnswers.Error())
	case errors.Is(err, ws.ErrWorksheetHasAnswers):
		h.fail(w, http.StatusConflict, ws.ErrWorksheetHasAnswers.Error())
	case errors.Is(err, ws.ErrLanguageLocked):
		h.fail(w, http.StatusConflict, ws.ErrLanguageLocked.Error())
	case errors.Is(err, ws.ErrChartHasCells):
		h.fail(w, http.StatusConflict, ws.ErrChartHasCells.Error())
	case errors.Is(err, ws.ErrDuplicateCode):
		h.fail(w, http.StatusConflict, "a worksheet with that code already exists")
	case errors.Is(err, models.ErrDuplicate):
		h.fail(w, http.StatusConflict, "a library entry with that name already exists")
	case errors.Is(err, models.ErrInvalidSectionFilter):
		h.fail(w, http.StatusBadRequest, "invalid section")
	case errors.Is(err, ws.ErrInvalid):
		h.fail(w, http.StatusBadRequest, err.Error())
	default:
		h.log.Error("worksheet admin request failed", "error", err, "path", r.URL.Path)
		h.fail(w, http.StatusInternalServerError, "internal server error")
	}
	return true
}

func (h *Handler) fail(w http.ResponseWriter, status int, msg string) {
	h.failData(w, status, msg, nil)
}

// failData is fail with a payload the client acts on (current version,
// point losses, publish checklist).
func (h *Handler) failData(w http.ResponseWriter, status int, msg string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: false, Error: msg, Data: data})
}

// courseFromPath reads the {id} course id and checks the caller may act on it.
func (h *Handler) courseFromPath(w http.ResponseWriter, r *http.Request) (int, bool) {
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

func (h *Handler) ok(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: true, Data: data})
}

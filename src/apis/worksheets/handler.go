// Package worksheets serves the student worksheet API under /api/worksheets
// (WORKSHEETS.md task W4). Handlers only parse requests and map errors to
// statuses; the rules live in src/pkg/worksheets.
package worksheets

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"glossias/src/apis/types"
	"glossias/src/auth"
	"glossias/src/pkg/models"
	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

// maxBodyBytes caps a request body: a whole worksheet of answers fits well
// inside it.
const maxBodyBytes = 1 << 20

// Handler serves the student worksheet routes.
type Handler struct {
	log *slog.Logger
	now func() time.Time
}

// NewHandler returns a Handler that uses the wall clock.
func NewHandler(logger *slog.Logger) *Handler {
	return &Handler{log: logger, now: time.Now}
}

// RegisterRoutes mounts the routes on the authenticated /api router.
func (h *Handler) RegisterRoutes(router *mux.Router) {
	r := router.PathPrefix("/worksheets").Subrouter()
	r.HandleFunc("", h.List).Methods("GET", "OPTIONS")
	r.HandleFunc("/{id:[0-9]+}", h.Get).Methods("GET", "OPTIONS")
	r.HandleFunc("/{id:[0-9]+}/responses", h.Save).Methods("PUT", "OPTIONS")
	r.HandleFunc("/{id:[0-9]+}/check", h.Check).Methods("POST", "OPTIONS")
	r.HandleFunc("/{id:[0-9]+}/submit", h.Submit).Methods("POST", "OPTIONS")
}

// List serves GET /api/worksheets?course_id=N: the course's published
// worksheets with this student's status, score and effective dates.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.user(w, r)
	if !ok {
		return
	}
	courseID, err := strconv.Atoi(r.URL.Query().Get("course_id"))
	if err != nil || courseID < 1 {
		h.fail(w, http.StatusBadRequest, "course_id is required")
		return
	}
	list, err := ws.ListForStudent(r.Context(), userID, courseID, h.now())
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, list)
}

// Get serves GET /api/worksheets/{id}: items without answer keys (except
// keys already released), the student's answers, settings, dates and score.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.user(w, r)
	if !ok {
		return
	}
	sheet, err := ws.OpenForStudent(r.Context(), userID, sheetID(r), h.now())
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, sheet)
}

// saveRequest is the body of PUT /api/worksheets/{id}/responses.
type saveRequest struct {
	Answers []ws.Answer `json:"answers"`
}

// Save serves PUT /api/worksheets/{id}/responses: autosave. Answers that
// can no longer change come back in "locked" rather than failing the save.
func (h *Handler) Save(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.user(w, r)
	if !ok {
		return
	}
	var req saveRequest
	if !h.decode(w, r, &req) {
		return
	}
	res, err := ws.AutosaveForStudent(r.Context(), userID, sheetID(r), req.Answers, h.now())
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, res)
}

// checkRequest is the body of POST /api/worksheets/{id}/check. Answers, when
// present, are saved before checking.
type checkRequest struct {
	ItemIDs []int       `json:"itemIds"`
	Answers []ws.Answer `json:"answers"`
}

// Check serves POST /api/worksheets/{id}/check: grade the listed items now.
func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.user(w, r)
	if !ok {
		return
	}
	var req checkRequest
	if !h.decode(w, r, &req) {
		return
	}
	if len(req.ItemIDs) == 0 {
		h.fail(w, http.StatusBadRequest, "itemIds is required")
		return
	}
	out, err := ws.CheckForStudent(r.Context(), userID, sheetID(r), req.ItemIDs, req.Answers, h.now())
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, out)
}

// Submit serves POST /api/worksheets/{id}/submit: grade everything still
// open and hand the worksheet in.
func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.user(w, r)
	if !ok {
		return
	}
	out, err := ws.SubmitForStudent(r.Context(), userID, sheetID(r), h.now())
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, out)
}

// ---- helpers ----

func sheetID(r *http.Request) int {
	id, _ := strconv.Atoi(mux.Vars(r)["id"]) // the route only matches digits
	return id
}

func (h *Handler) user(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := auth.GetUserID(r)
	if userID == "" {
		h.fail(w, http.StatusUnauthorized, "unauthorized")
		return "", false
	}
	return userID, true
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

// writeErr maps model errors to statuses. It returns false for a nil error.
func (h *Handler) writeErr(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	var pay *models.PaymentRequiredError
	switch {
	case errors.As(err, &pay):
		h.paymentRequired(w, pay.PayableCourseIDs)
	case errors.Is(err, models.ErrPaymentRequired):
		h.paymentRequired(w, nil)
	case errors.Is(err, ws.ErrNotFound), errors.Is(err, models.ErrNotFound):
		h.fail(w, http.StatusNotFound, "worksheet not found")
	case errors.Is(err, ws.ErrNotOpen):
		h.fail(w, http.StatusForbidden, "not_open")
	case errors.Is(err, ws.ErrClosed):
		h.fail(w, http.StatusForbidden, "closed")
	case errors.Is(err, ws.ErrAlreadySubmitted):
		h.fail(w, http.StatusConflict, "already_submitted")
	case errors.Is(err, ws.ErrChecksOff):
		h.fail(w, http.StatusConflict, "checks_off")
	case errors.Is(err, ws.ErrInvalid):
		h.fail(w, http.StatusBadRequest, err.Error())
	default:
		h.log.Error("worksheet request failed", "error", err, "path", r.URL.Path, "user", auth.GetUserID(r))
		h.fail(w, http.StatusInternalServerError, "internal server error")
	}
	return true
}

// paymentRequired matches the stories API's 402 body.
func (h *Handler) paymentRequired(w http.ResponseWriter, ids []int) {
	w.WriteHeader(http.StatusPaymentRequired)
	_ = json.NewEncoder(w).Encode(types.APIResponse{
		Success: false,
		Error:   "payment_required",
		Data:    map[string]any{"payable_course_ids": ids},
	})
}

func (h *Handler) fail(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: false, Error: msg})
}

func (h *Handler) ok(w http.ResponseWriter, data any) {
	_ = json.NewEncoder(w).Encode(types.APIResponse{Success: true, Data: data})
}

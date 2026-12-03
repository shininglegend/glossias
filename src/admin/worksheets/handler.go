// Package worksheets serves the admin worksheet routes under /api/admin/worksheets.
package worksheets

import (
	"log/slog"

	"github.com/gorilla/mux"
)

// Handler serves admin worksheet routes.
type Handler struct {
	log *slog.Logger
}

// NewHandler returns a Handler.
func NewHandler(logger *slog.Logger) *Handler {
	return &Handler{log: logger}
}

// RegisterRoutes mounts the worksheet admin routes.
func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/worksheets/import", h.Import).Methods("POST")
}

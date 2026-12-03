package worksheets

import (
	"encoding/json"
	"errors"
	"net/http"

	"glossias/src/apis/types"
	"glossias/src/auth"
	ws "glossias/src/pkg/worksheets"
)

func (h *Handler) reviewQueue(w http.ResponseWriter, r *http.Request) {
	sheet, err := ws.GetWorksheet(r.Context(), pathID(r))
	if h.writeErr(w, r, err) {
		return
	}
	if !h.allow(w, r, sheet.CourseID) {
		return
	}
	queue, err := ws.ListReviewQueue(r.Context(), sheet.ID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, queue)
}

func (h *Handler) applyReview(w http.ResponseWriter, r *http.Request) {
	item, err := ws.GetItem(r.Context(), pathID(r))
	if h.writeErr(w, r, err) {
		return
	}
	sheet, err := ws.GetWorksheet(r.Context(), item.WorksheetID)
	if h.writeErr(w, r, err) {
		return
	}
	if !h.allow(w, r, sheet.CourseID) {
		return
	}
	var body struct {
		ConfirmPointLoss bool               `json:"confirmPointLoss"`
		Verdicts         []ws.ReviewVerdict `json:"verdicts"`
	}
	if !h.decode(w, r, &body) {
		return
	}
	actor, _ := auth.GetUserIDWithOk(r)
	applied, err := ws.ApplyReview(r.Context(), actor, item.ID, body.Verdicts, body.ConfirmPointLoss)
	if h.writeReviewErr(w, r, err) {
		return
	}
	h.ok(w, applied)
}

func (h *Handler) writeReviewErr(w http.ResponseWriter, r *http.Request, err error) bool {
	var loss *ws.PointLossError
	if errors.As(err, &loss) {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(types.APIResponse{
			Success: false,
			Error:   "confirm point loss",
			Data:    loss.Losses,
		})
		return true
	}
	return h.writeErr(w, r, err)
}

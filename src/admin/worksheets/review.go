package worksheets

import (
	"net/http"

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
	queue.Code, queue.Title, queue.LanguageCode = sheet.Code, sheet.Title, sheet.LanguageCode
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
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, applied)
}

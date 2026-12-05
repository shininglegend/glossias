package worksheets

import (
	"encoding/json"
	"net/http"
	"strconv"

	ws "glossias/src/pkg/worksheets"

	"github.com/gorilla/mux"
)

// registerChartRoutes mounts paradigm-chart routes on the /api/admin router.
func (h *Handler) registerChartRoutes(r *mux.Router) {
	r.HandleFunc("/worksheets/chart-shapes", h.shapes).Methods(http.MethodGet, http.MethodOptions)
	charts := r.PathPrefix("/courses/{id:[0-9]+}/charts").Subrouter()
	charts.HandleFunc("/generate", h.generate).Methods(http.MethodPost, http.MethodOptions)
	charts.HandleFunc("", h.list).Methods(http.MethodGet, http.MethodOptions)
	charts.HandleFunc("", h.create).Methods(http.MethodPost, http.MethodOptions)
	charts.HandleFunc("/{chartId:[0-9]+}", h.get).Methods(http.MethodGet, http.MethodOptions)
	charts.HandleFunc("/{chartId:[0-9]+}", h.update).Methods(http.MethodPut, http.MethodOptions)
	charts.HandleFunc("/{chartId:[0-9]+}", h.delete).Methods(http.MethodDelete, http.MethodOptions)
}

func (h *Handler) shapes(w http.ResponseWriter, r *http.Request) {
	h.ok(w, map[string]any{"shapes": ws.Shapes()})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseFromPath(w, r)
	if !ok {
		return
	}
	charts, err := ws.ListCharts(r.Context(), courseID)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, map[string]any{"charts": charts})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseFromPath(w, r)
	if !ok {
		return
	}
	body, ok := h.chartBody(w, r)
	if !ok {
		return
	}
	chart, err := ws.CreateChart(r.Context(), ws.Chart{
		CourseID:   courseID,
		Key:        body.Key,
		Definition: body.Definition,
		AnswerKey:  body.AnswerKey,
	})
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, chart)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	courseID, chartID, ok := h.chart(w, r)
	if !ok {
		return
	}
	chart, err := ws.GetChart(r.Context(), chartID)
	if err == nil && chart.CourseID != courseID {
		err = ws.ErrNotFound
	}
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, chart)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	courseID, chartID, ok := h.chart(w, r)
	if !ok {
		return
	}
	current, err := ws.GetChart(r.Context(), chartID)
	if err == nil && current.CourseID != courseID {
		err = ws.ErrNotFound
	}
	if h.writeErr(w, r, err) {
		return
	}
	body, ok := h.chartBody(w, r)
	if !ok {
		return
	}
	chart, err := ws.UpdateChart(r.Context(), ws.Chart{
		ID:         chartID,
		CourseID:   courseID,
		Key:        body.Key,
		Definition: body.Definition,
		AnswerKey:  body.AnswerKey,
	}, body.ConfirmPointLoss)
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, chart)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	courseID, chartID, ok := h.chart(w, r)
	if !ok {
		return
	}
	current, err := ws.GetChart(r.Context(), chartID)
	if err == nil && current.CourseID != courseID {
		err = ws.ErrNotFound
	}
	if h.writeErr(w, r, err) {
		return
	}
	if h.writeErr(w, r, ws.DeleteChart(r.Context(), chartID)) {
		return
	}
	h.ok(w, map[string]bool{"deleted": true})
}

type generateBody struct {
	Shape string         `json:"shape"`
	Verbs []ws.ChartVerb `json:"verbs"`
	Table string         `json:"table"`
}

func (h *Handler) generate(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.courseFromPath(w, r)
	if !ok {
		return
	}
	var body generateBody
	if !h.decode(w, r, &body) {
		return
	}
	var definition, key json.RawMessage
	var err error
	if body.Table != "" {
		definition, key, err = ws.BuildChartFromTable(body.Shape, body.Table)
	} else {
		definition, key, err = ws.BuildChart(body.Shape, body.Verbs)
	}
	if h.writeErr(w, r, err) {
		return
	}
	h.ok(w, map[string]any{
		"courseId":   courseID,
		"definition": json.RawMessage(definition),
		"answerKey":  json.RawMessage(key),
	})
}

type chartBody struct {
	Key        string          `json:"key"`
	Definition json.RawMessage `json:"definition"`
	AnswerKey  json.RawMessage `json:"answerKey"`
	// ConfirmPointLoss accepts a regrade of chart-backed answers that lowers
	// points already awarded (update only).
	ConfirmPointLoss bool `json:"confirmPointLoss"`
}

func (h *Handler) chartBody(w http.ResponseWriter, r *http.Request) (chartBody, bool) {
	var body chartBody
	if !h.decode(w, r, &body) {
		return chartBody{}, false
	}
	if len(body.AnswerKey) == 0 {
		body.AnswerKey = json.RawMessage(`{"cells":{}}`)
	}
	return body, true
}

func (h *Handler) chart(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	courseID, ok := h.courseFromPath(w, r)
	if !ok {
		return 0, 0, false
	}
	chartID, err := strconv.Atoi(mux.Vars(r)["chartId"])
	if err != nil || chartID < 1 {
		h.fail(w, http.StatusBadRequest, "invalid chart id")
		return 0, 0, false
	}
	return courseID, chartID, true
}

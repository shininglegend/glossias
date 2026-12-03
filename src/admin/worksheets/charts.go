package worksheets

import (
	"encoding/json"
	"errors"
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
	courseID, ok := h.course(w, r)
	if !ok {
		return
	}
	charts, err := ws.ListCharts(r.Context(), courseID)
	if h.writeChartErr(w, r, err) {
		return
	}
	h.ok(w, map[string]any{"charts": charts})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	courseID, ok := h.course(w, r)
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
	if h.writeChartErr(w, r, err) {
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
	if h.writeChartErr(w, r, err) {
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
	if h.writeChartErr(w, r, err) {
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
	})
	if h.writeChartErr(w, r, err) {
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
	if h.writeChartErr(w, r, err) {
		return
	}
	if h.writeChartErr(w, r, ws.DeleteChart(r.Context(), chartID)) {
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
	courseID, ok := h.course(w, r)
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
	if h.writeChartErr(w, r, err) {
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

func (h *Handler) course(w http.ResponseWriter, r *http.Request) (int, bool) {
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

func (h *Handler) chart(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	courseID, ok := h.course(w, r)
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

func (h *Handler) writeChartErr(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	switch {
	case errors.Is(err, ws.ErrNotFound):
		h.fail(w, http.StatusNotFound, "chart not found")
	case errors.Is(err, ws.ErrChartHasCells):
		h.fail(w, http.StatusConflict, "chart has student cells")
	case errors.Is(err, ws.ErrInvalid):
		h.fail(w, http.StatusBadRequest, err.Error())
	default:
		h.log.Error("chart request failed", "error", err, "path", r.URL.Path)
		h.fail(w, http.StatusInternalServerError, "internal server error")
	}
	return true
}

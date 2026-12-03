package worksheets

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/worksheets/grading"
)

// chartIndex is the charts a grade pass needs, loaded in one query.
type chartIndex struct {
	byID  map[int]Chart
	byKey map[string]Chart
}

type gradedChart struct {
	ChartID int
	Blanks  []blankCell
}

type cellPending struct {
	ItemID  int
	ChartID int
	Blanks  []blankCell
	Value   json.RawMessage
	Parts   []grading.PartResult
}

// gradingCharts loads the charts referenced by the items about to be graded.
// Worksheets with no chart_ref do not touch the chart tables.
func gradingCharts(ctx context.Context, courseID int, items map[int]Item, itemIDs []int) (chartIndex, error) {
	keys, ids, err := refsOf(itemIDs, func(id int) (json.RawMessage, bool) {
		item, ok := items[id]
		if !ok {
			return nil, false
		}
		return item.Config, true
	})
	if err != nil || (len(keys) == 0 && len(ids) == 0) {
		return chartIndex{}, err
	}
	rows, err := queries.ListWorksheetChartsForGrading(ctx, db.ListWorksheetChartsForGradingParams{
		CourseID:  int32(courseID),
		ChartKeys: keys,
		ChartIds:  ids,
	})
	if err != nil {
		return chartIndex{}, err
	}
	index := chartIndex{byID: map[int]Chart{}, byKey: map[string]Chart{}}
	for _, row := range rows {
		chart := toChart(row)
		index.byID[chart.ID] = chart
		index.byKey[chart.Key] = chart
	}
	return index, nil
}

func (x chartIndex) lookup(ref chartRef) (Chart, error) {
	if ref.ID > 0 {
		if chart, ok := x.byID[ref.ID]; ok && (ref.Key == "" || chart.Key == ref.Key) {
			return chart, nil
		}
	}
	if ref.Key != "" {
		if chart, ok := x.byKey[ref.Key]; ok {
			return chart, nil
		}
	}
	name := ref.Key
	if name == "" {
		name = fmt.Sprintf("%d", ref.ID)
	}
	return Chart{}, fmt.Errorf("%w: chart %s", ErrInvalid, name)
}

// apply expands a chart-backed grid into the flat cells Grade reads.
// Items without chart_ref are returned as they are.
func (x chartIndex) apply(item Item) (Item, *gradedChart, error) {
	ref, ok, err := parseChartRef(item.Config)
	if err != nil || !ok {
		return item, nil, err
	}
	chart, err := x.lookup(ref)
	if err != nil {
		return Item{}, nil, err
	}
	expanded, err := ExpandChart(chart.Definition, chart.AnswerKey, ref.Rows)
	if err != nil {
		return Item{}, nil, err
	}
	item.Config = expanded.Config
	item.AnswerKey = expanded.Key
	return item, &gradedChart{ChartID: chart.ID, Blanks: expanded.Blanks}, nil
}

// persistGradedCells writes the cells of items whose check was stored.
// One statement covers every chart on the worksheet.
func persistGradedCells(ctx context.Context, userID string, pending []cellPending, written map[int]struct{}) error {
	if len(pending) == 0 || len(written) == 0 {
		return nil
	}
	type cellKey struct {
		chartID int
		row     string
		col     string
	}
	type saved struct {
		cellKey
		value   string
		correct string
	}
	last := map[cellKey]saved{}
	var order []cellKey
	for _, item := range pending {
		if _, ok := written[item.ItemID]; !ok {
			continue
		}
		values, err := responseCells(item.Value)
		if err != nil {
			return err
		}
		graded := map[string]bool{}
		for _, part := range item.Parts {
			graded[part.Key] = part.Correct
		}
		for _, blank := range item.Blanks {
			value, ok := values[blank.ID]
			if !ok {
				continue
			}
			correct := ""
			if flag, ok := graded[blank.ID]; ok {
				if flag {
					correct = "true"
				} else {
					correct = "false"
				}
			}
			key := cellKey{chartID: item.ChartID, row: blank.Row, col: blank.Col}
			if _, seen := last[key]; !seen {
				order = append(order, key)
			}
			last[key] = saved{cellKey: key, value: value, correct: correct}
		}
	}
	if len(order) == 0 {
		return nil
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if a.chartID != b.chartID {
			return a.chartID < b.chartID
		}
		if a.row != b.row {
			return a.row < b.row
		}
		return a.col < b.col
	})
	chartIDs := make([]int32, len(order))
	rowKeys := make([]string, len(order))
	colKeys := make([]string, len(order))
	values := make([]string, len(order))
	corrects := make([]string, len(order))
	for i, key := range order {
		cell := last[key]
		chartIDs[i] = int32(cell.chartID)
		rowKeys[i] = cell.row
		colKeys[i] = cell.col
		values[i] = cell.value
		corrects[i] = cell.correct
	}
	_, err := queries.UpsertWorksheetChartCellsBatch(ctx, db.UpsertWorksheetChartCellsBatchParams{
		UserID:   userID,
		ChartIds: chartIDs,
		RowKeys:  rowKeys,
		ColKeys:  colKeys,
		Values:   values,
		Corrects: corrects,
	})
	return err
}

// studentCharts loads the charts a worksheet's items cite, and this student's
// cells for them. No chart_ref means no extra queries.
func studentCharts(ctx context.Context, courseID int, userID string, items []StudentItem, responses []Response, score *Score, maxChecks int) ([]SheetChart, error) {
	byItem := map[int]StudentItem{}
	ids := make([]int, len(items))
	for i, item := range items {
		byItem[item.ID] = item
		ids[i] = item.ID
	}
	keys, chartIDs, err := refsOf(ids, func(id int) (json.RawMessage, bool) {
		item, ok := byItem[id]
		if !ok {
			return nil, false
		}
		return item.Config, true
	})
	if err != nil || (len(keys) == 0 && len(chartIDs) == 0) {
		return nil, err
	}
	rows, err := queries.ListWorksheetChartsForStudentByRef(ctx, db.ListWorksheetChartsForStudentByRefParams{
		CourseID:  int32(courseID),
		ChartKeys: keys,
		ChartIds:  chartIDs,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	loadedIDs := make([]int32, len(rows))
	byID := map[int]db.ListWorksheetChartsForStudentByRefRow{}
	byKey := map[string]db.ListWorksheetChartsForStudentByRefRow{}
	for i, row := range rows {
		loadedIDs[i] = row.ChartID
		byID[int(row.ChartID)] = row
		byKey[row.ChartKey] = row
	}
	cellRows, err := queries.ListWorksheetChartCellsForCharts(ctx, db.ListWorksheetChartCellsForChartsParams{
		UserID:   userID,
		ChartIds: loadedIDs,
	})
	if err != nil {
		return nil, err
	}
	cellsOf := map[int][]ChartCell{}
	for _, row := range cellRows {
		cellsOf[int(row.ChartID)] = append(cellsOf[int(row.ChartID)], toChartCell(row))
	}
	type use struct {
		covered  map[string]struct{}
		released map[string]struct{}
	}
	uses := map[int]*use{}
	answered := map[int]Response{}
	for _, response := range responses {
		if response.PartKey == "" {
			answered[response.ItemID] = response
		}
	}
	for _, item := range items {
		ref, ok, err := parseChartRef(item.Config)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		row, found := byID[ref.ID]
		if !found {
			row, found = byKey[ref.Key]
		}
		if !found {
			continue
		}
		chartID := int(row.ChartID)
		got := uses[chartID]
		if got == nil {
			got = &use{covered: map[string]struct{}{}, released: map[string]struct{}{}}
			uses[chartID] = got
		}
		released := submitted(score)
		if !released {
			if response, ok := answered[item.ID]; ok {
				released = releasedKey(response, maxChecks)
			}
		}
		for _, rowID := range ref.Rows {
			got.covered[rowID] = struct{}{}
			if released {
				got.released[rowID] = struct{}{}
			}
		}
	}
	out := make([]SheetChart, 0, len(rows))
	for _, row := range rows {
		got := uses[int(row.ChartID)]
		if got == nil {
			continue
		}
		definition, err := DefinitionForStudent(rawMessage(row.Definition), mapKeys(got.covered), mapKeys(got.released))
		if err != nil {
			return nil, err
		}
		cells := cellsOf[int(row.ChartID)]
		out = append(out, SheetChart{
			ID:         int(row.ChartID),
			CourseID:   int(row.CourseID),
			Key:        row.ChartKey,
			Definition: definition,
			Cells:      cells,
		})
	}
	return out, nil
}

func refsOf(itemIDs []int, config func(int) (json.RawMessage, bool)) ([]string, []int32, error) {
	var keys []string
	var ids []int32
	seenKey := map[string]struct{}{}
	seenID := map[int]struct{}{}
	for _, id := range itemIDs {
		raw, ok := config(id)
		if !ok {
			continue
		}
		ref, ok, err := parseChartRef(raw)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			continue
		}
		if ref.Key != "" {
			if _, dup := seenKey[ref.Key]; !dup {
				seenKey[ref.Key] = struct{}{}
				keys = append(keys, ref.Key)
			}
		}
		if ref.ID > 0 {
			if _, dup := seenID[ref.ID]; !dup {
				seenID[ref.ID] = struct{}{}
				ids = append(ids, int32(ref.ID))
			}
		}
	}
	if keys == nil {
		keys = []string{}
	}
	if ids == nil {
		ids = []int32{}
	}
	return keys, ids, nil
}

func mapKeys(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

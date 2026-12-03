//go:build integration

package testdb

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"glossias/src/pkg/testdb/seed"
	"glossias/src/pkg/worksheets"
)

func TestChartCellsAccumulateAcrossACheck(t *testing.T) {
	f := Fresh(t)
	ctx := context.Background()
	var published seed.WorksheetRef
	for _, ref := range f.Data.Worksheets {
		if ref.CourseID == f.Data.PaidCourses[0] && ref.Status == "published" {
			published = ref
			break
		}
	}
	if published.ID == 0 {
		t.Fatal("no published worksheet")
	}
	user := f.Data.Students[seed.KindPaid][0]
	definition, key, err := worksheets.BuildChartFromTable("custom", "lexeme\tani\tatah\nמָצָא\tמָצָאתִי\tמָצָאתָ\n")
	if err != nil {
		t.Fatal(err)
	}
	chart, err := worksheets.CreateChart(ctx, worksheets.Chart{
		CourseID:   published.CourseID,
		Key:        "11-test-qatal",
		Definition: definition,
		AnswerKey:  key,
	})
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := worksheets.GetWorksheet(ctx, published.ID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := worksheets.CreateItem(ctx, worksheets.Item{
		WorksheetID:      published.ID,
		WorksheetVersion: sheet.Version,
		Type:             worksheets.TypeGrid,
		Grading:          worksheets.GradingAuto,
		Points:           1,
		Config:           json.RawMessage(`{"chart_ref":{"chart_key":"11-test-qatal","rows":["r1"]}}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := worksheets.CheckForStudent(ctx, user, published.ID, []int{item.ID}, []worksheets.Answer{{
		ItemID: item.ID,
		Value:  json.RawMessage(`{"cells":{"r1/atah":"מצאת"}}`),
	}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Items) != 1 || out.Items[0].State != "correct" {
		t.Fatalf("check = %+v skipped %+v", out.Items, out.Skipped)
	}
	cells, err := worksheets.ListChartCells(ctx, user, chart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cells) != 1 || cells[0].RowKey != "r1" || cells[0].ColKey != "atah" || cells[0].Value != "מצאת" || cells[0].Correct == nil || !*cells[0].Correct {
		t.Fatalf("cells = %+v", cells)
	}
	view, err := worksheets.LoadForStudent(ctx, published.ID, user)
	if err != nil {
		t.Fatal(err)
	}
	var got *worksheets.SheetChart
	for i := range view.Charts {
		if view.Charts[i].ID == chart.ID {
			got = &view.Charts[i]
		}
	}
	if got == nil || len(got.Cells) != 1 {
		t.Fatalf("student charts = %+v", view.Charts)
	}
	if strings.Contains(string(got.Definition), "מָצָאתָ") {
		t.Fatalf("student chart included the answer key: %s", got.Definition)
	}
	for _, part := range out.Items[0].Parts {
		if part.Key == "r1/atah" && !part.Correct {
			t.Fatalf("part %+v", part)
		}
	}
}

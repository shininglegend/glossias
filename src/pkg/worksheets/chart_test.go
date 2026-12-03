package worksheets

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"glossias/schemas/worksheets"
	"glossias/src/pkg/worksheets/grading"
)

func TestHebrewShapesAndDiagonal(t *testing.T) {
	shapes := Shapes()
	if len(shapes) != 3 {
		t.Fatalf("shapes = %d, want the three Hebrew presets", len(shapes))
	}
	qatal := shapes[0]
	if qatal.ID != ShapeQatal || len(qatal.Columns) != 9 || qatal.Columns[8].ID != "hem-henah" {
		t.Fatalf("qatal columns = %+v", qatal.Columns)
	}
	yiqtol := shapes[1]
	if yiqtol.Columns[7].ID != "aten-henah" || yiqtol.Columns[8].ID != "hem" {
		t.Fatalf("yiqtol columns = %+v", yiqtol.Columns)
	}
	if shapes[2].ID != ShapeQotel || len(shapes[2].Columns) != 4 {
		t.Fatalf("qotel = %+v", shapes[2])
	}

	def, err := GenerateChart(ShapeQatal, []ChartVerb{
		{Lexeme: "מָצָא", Gloss: "find", Root: "מצא"},
		{Lexeme: "שָׁמַע", Gloss: "hear", Root: "שמע"},
		{Lexeme: "קָרַב", Gloss: "approach", Root: "קרב", Asterisk: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if def.Rows[0].GivenCol != "ani" || def.Rows[1].GivenCol != "atah" || def.Rows[2].GivenCol != "at" {
		t.Fatalf("diagonal = %s %s %s", def.Rows[0].GivenCol, def.Rows[1].GivenCol, def.Rows[2].GivenCol)
	}
	if !def.Rows[2].Asterisk {
		t.Fatal("asterisk was dropped")
	}
	qotel, err := GenerateChart(ShapeQotel, []ChartVerb{
		{Lexeme: "a"}, {Lexeme: "b"}, {Lexeme: "c"}, {Lexeme: "d"}, {Lexeme: "e"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ms", "fs", "mp", "fp", "ms"}
	for i, row := range qotel.Rows {
		if row.GivenCol != want[i] {
			t.Fatalf("qotel row %d given %s, want %s", i, row.GivenCol, want[i])
		}
	}
	raw, err := marshalDefinition(def)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.ValidateSchema("chart.definition.schema.json", raw); err != nil {
		t.Fatal(err)
	}
	if _, _, err := BuildChart(ShapeCustom, []ChartVerb{{Lexeme: "a"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("custom generate err = %v", err)
	}
}

func TestExpandChartGradesConsonants(t *testing.T) {
	def, key := keyedQatalRow(t)
	expanded, err := ExpandChart(def, key, []string{"r1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(expanded.Blanks) != 2 {
		t.Fatalf("blanks = %+v", expanded.Blanks)
	}
	var cfg struct {
		Cells map[string]struct {
			State string `json:"state"`
		} `json:"cells"`
	}
	if err := json.Unmarshal(expanded.Config, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Cells["r1/ani"].State != cellGiven || cfg.Cells["r1/atah"].State != cellBlank {
		t.Fatalf("states = %+v", cfg.Cells)
	}
	result, err := grading.Grade(grading.Item{
		Type: TypeGrid, Points: 2, Grading: GradingAuto, Language: LangHebrew,
		Config: expanded.Config, Key: expanded.Key,
	}, json.RawMessage(`{"cells":{"r1/atah":"מצאת","r1/at":"מצאת"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if result.Verdict != grading.VerdictCorrect {
		t.Fatalf("verdict %s parts %+v", result.Verdict, result.Parts)
	}
	if _, err := ExpandChart(def, json.RawMessage(`{"cells":{}}`), []string{"r1"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unkeyed expand err = %v", err)
	}
}

func TestChartFromTable(t *testing.T) {
	table := "lexeme\tאתה\tאת\nמָצָא*\tמָצָאתָ\tמָצָאת\n"
	def, key, err := ChartFromTable(ShapeQatal, table)
	if err != nil {
		t.Fatal(err)
	}
	if !def.Rows[0].Asterisk || def.Rows[0].Lexeme != "מָצָא" || def.Rows[0].GivenCol != "ani" {
		t.Fatalf("row = %+v", def.Rows[0])
	}
	if got := key.Cells["r1/atah"].Accepted[0]; got != "מָצָאתָ" {
		t.Fatalf("atah key = %q", got)
	}
	if _, ok := key.Cells["r1/ani"]; ok {
		t.Fatal("the given column was stored as an answer")
	}
	na := "verb,ani,atah\nקָרַב,—,קָרַבְתָּ\n"
	def, key, err = ChartFromTable(ShapeQatal, na)
	if err != nil {
		t.Fatal(err)
	}
	if def.Cells["r1/ani"].State != cellDisabled {
		t.Fatalf("na cell = %+v", def.Cells["r1/ani"])
	}
	if key.Cells["r1/atah"].Accepted[0] != "קָרַבְתָּ" {
		t.Fatalf("key = %+v", key.Cells)
	}
}

func TestChartBackedGridForbidsItemKey(t *testing.T) {
	item := Item{
		Type: TypeGrid, Grading: GradingAuto, Points: 2,
		Config:    json.RawMessage(`{"chart_ref":{"chart_key":"07-paal-qatal","rows":["r1"]}}`),
		AnswerKey: json.RawMessage(`{"cells":{"r1/atah":{"accepted":["x"]}}}`),
	}
	if err := ValidateItem(item); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "chart") {
		t.Fatalf("keyed chart item err = %v", err)
	}
	item.AnswerKey = nil
	if err := ValidateItem(item); err != nil {
		t.Fatal(err)
	}
}

func TestDefinitionForStudentHidesUngradedHints(t *testing.T) {
	body := richText("Quiescent aleph", "en")
	def := chartDefinition{
		Shape:   ShapeCustom,
		Columns: []chartColumn{{ID: "c", Label: richText("c", "en")}},
		Rows: []chartRow{
			{ID: "r1", State: rowFill, GivenCol: "c"},
			{ID: "r2", State: rowFill, GivenCol: "c", Asterisk: true},
		},
		Hints: []chartHint{
			{ID: "always", Body: body, Show: hintAlways},
			{ID: "later", Rows: []string{"r2"}, Body: body, Show: hintAfterGrading, Link: &chartHintLink{ChartKey: "06-paal-qatal", Label: "last week's chart"}},
		},
	}
	raw, err := marshalDefinition(def)
	if err != nil {
		t.Fatal(err)
	}
	hidden, err := DefinitionForStudent(raw, []string{"r1", "r2"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(hidden), "later") {
		t.Fatalf("ungraded hint leaked: %s", hidden)
	}
	if !strings.Contains(string(hidden), "always") {
		t.Fatalf("standing hint dropped: %s", hidden)
	}
	shown, err := DefinitionForStudent(raw, []string{"r1", "r2"}, []string{"r2"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(shown), "06-paal-qatal") {
		t.Fatalf("released hint missing: %s", shown)
	}
}

func TestChartKeyMustBeASCII(t *testing.T) {
	raw, key, err := BuildChart(ShapeQatal, []ChartVerb{{Lexeme: "מָצָא"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := validateChart(Chart{CourseID: 1, Key: "07-paal-qatal", Definition: raw, AnswerKey: key}); err != nil {
		t.Fatal(err)
	}
	if err := validateChart(Chart{CourseID: 1, Key: "מָצָא", Definition: raw, AnswerKey: key}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("hebrew key err = %v", err)
	}
}

func keyedQatalRow(t *testing.T) (json.RawMessage, json.RawMessage) {
	t.Helper()
	// Three columns so the one given cell and the two consonant-sharing forms
	// are the whole row. אתה and את both normalize to מצאת when vowels are not graded.
	def := chartDefinition{
		Shape: ShapeCustom,
		Columns: []chartColumn{
			{ID: "ani", Label: richText("אני", "target")},
			{ID: "atah", Label: richText("אתה", "target")},
			{ID: "at", Label: richText("את", "target")},
		},
		Rows: []chartRow{{
			ID: "r1", Lexeme: "מָצָא", Gloss: "find", Root: "מצא",
			State: rowFill, GivenCol: "ani",
		}},
		Cells: map[string]cellDef{"r1/ani": {State: cellGiven, Text: "מָצָאתִי"}},
	}
	raw, err := marshalDefinition(def)
	if err != nil {
		t.Fatal(err)
	}
	key, err := marshalKey(chartAnswerKey{Cells: map[string]chartKeyCell{
		"r1/atah": {Accepted: []string{"מָצָאתָ"}},
		"r1/at":   {Accepted: []string{"מָצָאת"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return raw, key
}

package worksheets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"glossias/schemas/worksheets"
)

// Chart definitions, Hebrew shape presets, and the expansion a chart-backed
// grid needs before grading. Grade reads flat config.cells and answer_key.cells
// and does not look at chart_ref. Greek shape presets are W16.

const (
	ShapeQatal  = "qatal"
	ShapeYiqtol = "yiqtol"
	ShapeQotel  = "qotel"
	ShapeCustom = "custom"

	rowFill  = "fill"
	rowGiven = "given"
	rowNA    = "not_applicable"

	cellGiven    = "given"
	cellBlank    = "blank"
	cellDisabled = "disabled"

	hintAlways       = "always"
	hintAfterGrading = "after_grading"
)

var (
	idPattern  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	keyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// ShapeColumn is one header in a Hebrew preset. Lang is "target" or "en",
// the rich-text language of Label.
type ShapeColumn struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Lang  string `json:"lang"`
}

// ShapePreset fills a chart's headers. Custom charts supply their own.
type ShapePreset struct {
	ID      string        `json:"id"`
	Label   string        `json:"label"`
	Columns []ShapeColumn `json:"columns"`
}

// ChartVerb is one row a generator builds from a verb list.
type ChartVerb struct {
	Lexeme   string `json:"lexeme"`
	Gloss    string `json:"gloss"`
	Root     string `json:"root"`
	State    string `json:"state"`
	Asterisk bool   `json:"asterisk"`
}

// Shapes returns the Hebrew column sets. qatal keeps אתן separate and merges
// הם|הנה; yiqtol merges אתן|הנה and leaves הם alone; qotel is the participle
// (ms, fs, mp, fp).
func Shapes() []ShapePreset {
	qatalCols := []ShapeColumn{
		{ID: "ani", Label: "אני", Lang: "target"},
		{ID: "atah", Label: "אתה", Lang: "target"},
		{ID: "at", Label: "את", Lang: "target"},
		{ID: "hu", Label: "הוא", Lang: "target"},
		{ID: "hi", Label: "היא", Lang: "target"},
		{ID: "anachnu", Label: "אנחנו", Lang: "target"},
		{ID: "atem", Label: "אתם", Lang: "target"},
		{ID: "aten", Label: "אתן", Lang: "target"},
		{ID: "hem-henah", Label: "הם|הנה", Lang: "target"},
	}
	yiqtolCols := []ShapeColumn{
		{ID: "ani", Label: "אני", Lang: "target"},
		{ID: "atah", Label: "אתה", Lang: "target"},
		{ID: "at", Label: "את", Lang: "target"},
		{ID: "hu", Label: "הוא", Lang: "target"},
		{ID: "hi", Label: "היא", Lang: "target"},
		{ID: "anachnu", Label: "אנחנו", Lang: "target"},
		{ID: "atem", Label: "אתם", Lang: "target"},
		{ID: "aten-henah", Label: "אתן|הנה", Lang: "target"},
		{ID: "hem", Label: "הם", Lang: "target"},
	}
	qotelCols := []ShapeColumn{
		{ID: "ms", Label: "ms · הוא", Lang: "target"},
		{ID: "fs", Label: "fs · היא", Lang: "target"},
		{ID: "mp", Label: "mp · אתם/הם", Lang: "target"},
		{ID: "fp", Label: "fp · אתן/הנה", Lang: "target"},
	}
	return []ShapePreset{
		{ID: ShapeQatal, Label: "Hebrew qatal", Columns: qatalCols},
		{ID: ShapeYiqtol, Label: "Hebrew yiqtol", Columns: yiqtolCols},
		{ID: ShapeQotel, Label: "Hebrew qotel", Columns: qotelCols},
	}
}

func shapeByID(id string) (ShapePreset, bool) {
	for _, shape := range Shapes() {
		if shape.ID == id {
			return shape, true
		}
	}
	return ShapePreset{}, false
}

type chartColumn struct {
	ID    string          `json:"id"`
	Label json.RawMessage `json:"label"`
}

type chartRow struct {
	ID       string `json:"id"`
	Lexeme   string `json:"lexeme,omitempty"`
	Gloss    string `json:"gloss,omitempty"`
	Root     string `json:"root,omitempty"`
	State    string `json:"state"`
	GivenCol string `json:"given_col,omitempty"`
	Asterisk bool   `json:"asterisk,omitempty"`
}

type cellDef struct {
	State string `json:"state,omitempty"`
	Text  string `json:"text,omitempty"`
}

type chartPanel struct {
	ID   string          `json:"id"`
	Kind string          `json:"kind"`
	Body json.RawMessage `json:"body"`
}

type chartHint struct {
	ID   string          `json:"id"`
	Rows []string        `json:"rows,omitempty"`
	Show string          `json:"show,omitempty"`
	Body json.RawMessage `json:"body"`
	Link *chartHintLink  `json:"link,omitempty"`
}

type chartHintLink struct {
	ChartKey string `json:"chart_key"`
	Label    string `json:"label,omitempty"`
}

type chartDefinition struct {
	Shape   string             `json:"shape"`
	Columns []chartColumn      `json:"columns"`
	Rows    []chartRow         `json:"rows"`
	Cells   map[string]cellDef `json:"cells,omitempty"`
	Panels  []chartPanel       `json:"panels,omitempty"`
	Hints   []chartHint        `json:"hints,omitempty"`
}

type chartKeyCell struct {
	Accepted []string `json:"accepted"`
}

type chartAnswerKey struct {
	Cells map[string]chartKeyCell `json:"cells"`
}

type blankCell struct {
	ID  string
	Row string
	Col string
}

// Expanded is the flat grid Grade can score, plus the blank cells whose
// answers are stored on the chart rather than on one worksheet.
type Expanded struct {
	Config json.RawMessage
	Key    json.RawMessage
	Blanks []blankCell
}

type chartRef struct {
	Key  string
	ID   int
	Rows []string
}

// GenerateChart builds a chart from a Hebrew preset and a verb list. Fill
// rows get one given cell, walking the diagonal (qotel cycles ms→fs→mp→fp,
// which is the same walk). The answer key is empty until a key table is pasted.
func GenerateChart(shape string, verbs []ChartVerb) (chartDefinition, error) {
	preset, ok := shapeByID(shape)
	if !ok {
		return chartDefinition{}, fmt.Errorf("%w: unknown chart shape %q", ErrInvalid, shape)
	}
	if len(verbs) == 0 {
		return chartDefinition{}, fmt.Errorf("%w: a chart needs a verb", ErrInvalid)
	}
	columns := make([]chartColumn, len(preset.Columns))
	for i, col := range preset.Columns {
		columns[i] = chartColumn{ID: col.ID, Label: richText(col.Label, col.Lang)}
	}
	rows := make([]chartRow, len(verbs))
	for i, verb := range verbs {
		state := verb.State
		if state == "" {
			state = rowFill
		}
		if state != rowFill && state != rowGiven && state != rowNA {
			return chartDefinition{}, fmt.Errorf("%w: row state %q", ErrInvalid, state)
		}
		row := chartRow{
			ID:       fmt.Sprintf("r%d", i+1),
			Lexeme:   strings.TrimSpace(verb.Lexeme),
			Gloss:    strings.TrimSpace(verb.Gloss),
			Root:     strings.TrimSpace(verb.Root),
			State:    state,
			Asterisk: verb.Asterisk,
		}
		if state == rowFill {
			row.GivenCol = columns[i%len(columns)].ID
		}
		rows[i] = row
	}
	return chartDefinition{Shape: shape, Columns: columns, Rows: rows}, nil
}

// BuildChart is GenerateChart as the JSON stored on a worksheet chart.
func BuildChart(shape string, verbs []ChartVerb) (json.RawMessage, json.RawMessage, error) {
	def, err := GenerateChart(shape, verbs)
	if err != nil {
		return nil, nil, err
	}
	raw, err := marshalDefinition(def)
	if err != nil {
		return nil, nil, err
	}
	key, err := marshalKey(chartAnswerKey{Cells: map[string]chartKeyCell{}})
	if err != nil {
		return nil, nil, err
	}
	return raw, key, nil
}

// BuildChartFromTable is ChartFromTable as stored JSON.
func BuildChartFromTable(shape, table string) (json.RawMessage, json.RawMessage, error) {
	def, key, err := ChartFromTable(shape, table)
	if err != nil {
		return nil, nil, err
	}
	raw, err := marshalDefinition(def)
	if err != nil {
		return nil, nil, err
	}
	keyJSON, err := marshalKey(key)
	if err != nil {
		return nil, nil, err
	}
	return raw, keyJSON, nil
}

// ChartFromTable builds a chart from a pasted Word or Excel table. The first
// row is headers. A header of lexeme, gloss, or root is that field; other
// headers are form columns, matched to a preset by id or pronoun. An empty
// first header is the lexeme column. "—" and "n/a" mark a cell not applicable.
// A trailing * on a lexeme flags the row for a hint panel.
func ChartFromTable(shape, table string) (chartDefinition, chartAnswerKey, error) {
	grid, err := parseTable(table)
	if err != nil {
		return chartDefinition{}, chartAnswerKey{}, err
	}
	var columns []chartColumn
	if shape == "" || shape == ShapeCustom {
		shape = ShapeCustom
	} else {
		preset, ok := shapeByID(shape)
		if !ok {
			return chartDefinition{}, chartAnswerKey{}, fmt.Errorf("%w: unknown chart shape %q", ErrInvalid, shape)
		}
		columns = make([]chartColumn, len(preset.Columns))
		for i, col := range preset.Columns {
			columns[i] = chartColumn{ID: col.ID, Label: richText(col.Label, col.Lang)}
		}
	}
	headers := grid[0]
	lexemeCol, glossCol, rootCol, formCols := classifyHeaders(headers, columns)
	if shape == ShapeCustom {
		columns = make([]chartColumn, len(formCols))
		for i, idx := range formCols {
			label := strings.TrimSpace(headers[idx])
			id := slugID(label, i+1)
			lang := "en"
			if labelLang(label) == "target" {
				lang = "target"
			}
			if label == "" {
				label = id
			}
			columns[i] = chartColumn{ID: id, Label: richText(label, lang)}
		}
	}
	formIDs, err := matchFormColumns(headers, formCols, columns)
	if err != nil {
		return chartDefinition{}, chartAnswerKey{}, err
	}
	if len(columns) == 0 {
		return chartDefinition{}, chartAnswerKey{}, fmt.Errorf("%w: the paste has no form columns", ErrInvalid)
	}
	seenCol := map[string]struct{}{}
	for _, col := range columns {
		if _, ok := seenCol[col.ID]; ok {
			return chartDefinition{}, chartAnswerKey{}, fmt.Errorf("%w: duplicate column %s", ErrInvalid, col.ID)
		}
		seenCol[col.ID] = struct{}{}
	}
	def := chartDefinition{Shape: shape, Columns: columns, Cells: map[string]cellDef{}}
	key := chartAnswerKey{Cells: map[string]chartKeyCell{}}
	dataRows := grid[1:]
	for i, pasted := range dataRows {
		row := chartRow{ID: fmt.Sprintf("r%d", i+1), State: rowFill, GivenCol: columns[i%len(columns)].ID}
		if lexemeCol >= 0 && lexemeCol < len(pasted) {
			row.Lexeme, row.Asterisk = splitAsterisk(pasted[lexemeCol])
		}
		if glossCol >= 0 && glossCol < len(pasted) {
			row.Gloss = strings.TrimSpace(pasted[glossCol])
		}
		if rootCol >= 0 && rootCol < len(pasted) {
			row.Root = strings.TrimSpace(pasted[rootCol])
		}
		def.Rows = append(def.Rows, row)
		for pasteIdx, colID := range formIDs {
			if pasteIdx >= len(pasted) {
				continue
			}
			value := strings.TrimSpace(pasted[pasteIdx])
			cellID := row.ID + "/" + colID
			switch {
			case value == "":
				continue
			case isNotApplicable(value):
				def.Cells[cellID] = cellDef{State: cellDisabled}
			case colID == row.GivenCol:
				def.Cells[cellID] = cellDef{State: cellGiven, Text: value}
			default:
				key.Cells[cellID] = chartKeyCell{Accepted: []string{value}}
			}
		}
	}
	if len(def.Rows) == 0 {
		return chartDefinition{}, chartAnswerKey{}, fmt.Errorf("%w: the paste has no verbs", ErrInvalid)
	}
	if len(def.Cells) == 0 {
		def.Cells = nil
	}
	return def, key, nil
}

// ExpandChart turns the rows a worksheet item covers into the flat cells and
// answer key Grade expects. Blank cells in those rows must already have an
// accepted form; an unkeyed blank would otherwise earn points for free.
func ExpandChart(definition, answerKey json.RawMessage, rowIDs []string) (Expanded, error) {
	def, key, err := decodeChart(definition, answerKey)
	if err != nil {
		return Expanded{}, err
	}
	if len(rowIDs) == 0 {
		return Expanded{}, fmt.Errorf("%w: chart item covers no rows", ErrInvalid)
	}
	rows := map[string]chartRow{}
	for _, row := range def.Rows {
		rows[row.ID] = row
	}
	seen := map[string]struct{}{}
	var selected []chartRow
	for _, id := range rowIDs {
		if _, ok := seen[id]; ok {
			return Expanded{}, fmt.Errorf("%w: chart row %s is repeated", ErrInvalid, id)
		}
		seen[id] = struct{}{}
		row, ok := rows[id]
		if !ok {
			return Expanded{}, fmt.Errorf("%w: chart row %s", ErrInvalid, id)
		}
		selected = append(selected, row)
	}
	type flatCell struct {
		State    string          `json:"state"`
		Text     json.RawMessage `json:"text,omitempty"`
		Input    string          `json:"input,omitempty"`
		Language string          `json:"language,omitempty"`
	}
	cells := map[string]flatCell{}
	flatKey := chartAnswerKey{Cells: map[string]chartKeyCell{}}
	var blanks []blankCell
	for _, row := range selected {
		for _, col := range def.Columns {
			id := row.ID + "/" + col.ID
			state := cellState(def, row, col.ID)
			switch state {
			case cellDisabled:
				cells[id] = flatCell{State: cellDisabled}
			case cellGiven:
				fc := flatCell{State: cellGiven, Language: "target"}
				if text := def.Cells[id].Text; text != "" {
					fc.Text = richText(text, labelLang(text))
				}
				cells[id] = fc
			default:
				accepted := key.Cells[id].Accepted
				if len(accepted) == 0 {
					return Expanded{}, fmt.Errorf("%w: cell %s has no answer", ErrInvalid, id)
				}
				cells[id] = flatCell{State: cellBlank, Input: "text", Language: "target"}
				flatKey.Cells[id] = chartKeyCell{Accepted: accepted}
				blanks = append(blanks, blankCell{ID: id, Row: row.ID, Col: col.ID})
			}
		}
	}
	headers := make([]chartColumn, len(def.Columns))
	copy(headers, def.Columns)
	rowHeaders := make([]chartColumn, len(selected))
	for i, row := range selected {
		label := row.Lexeme
		if label == "" {
			label = row.Gloss
		}
		if label == "" {
			label = row.ID
		}
		rowHeaders[i] = chartColumn{ID: row.ID, Label: richText(label, labelLang(label))}
	}
	config, err := json.Marshal(struct {
		Language string              `json:"language"`
		Columns  []chartColumn       `json:"columns"`
		Rows     []chartColumn       `json:"rows"`
		Cells    map[string]flatCell `json:"cells"`
	}{Language: "target", Columns: headers, Rows: rowHeaders, Cells: cells})
	if err != nil {
		return Expanded{}, err
	}
	keyJSON, err := marshalKey(flatKey)
	if err != nil {
		return Expanded{}, err
	}
	return Expanded{Config: config, Key: keyJSON, Blanks: blanks}, nil
}

// DefinitionForStudent drops hint panels the student has not earned yet.
// covered is the row ids this worksheet shows; released is the subset whose
// item key is visible. A hint with no rows applies to the whole chart.
func DefinitionForStudent(raw json.RawMessage, covered, released []string) (json.RawMessage, error) {
	var def chartDefinition
	if err := json.Unmarshal(raw, &def); err != nil {
		return nil, fmt.Errorf("%w: chart definition: %v", ErrInvalid, err)
	}
	cover := indexOf(covered)
	done := indexOf(released)
	var hints []chartHint
	for _, hint := range def.Hints {
		if hintVisible(hint, cover, done) {
			hints = append(hints, hint)
		}
	}
	def.Hints = hints
	out, err := json.Marshal(def)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func hintVisible(hint chartHint, covered, released map[string]struct{}) bool {
	applies := len(hint.Rows) == 0
	for _, id := range hint.Rows {
		if _, ok := covered[id]; ok {
			applies = true
			break
		}
	}
	if !applies {
		return false
	}
	if hint.Show != hintAfterGrading {
		return true
	}
	if len(hint.Rows) == 0 {
		return len(released) > 0
	}
	for _, id := range hint.Rows {
		if _, ok := released[id]; ok {
			return true
		}
	}
	return false
}

func indexOf(ids []string) map[string]struct{} {
	out := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out
}

func cellState(def chartDefinition, row chartRow, colID string) string {
	if override := def.Cells[row.ID+"/"+colID].State; override == cellGiven || override == cellBlank || override == cellDisabled {
		return override
	}
	switch row.State {
	case rowNA:
		return cellDisabled
	case rowGiven:
		return cellGiven
	case rowFill:
		if colID == row.GivenCol {
			return cellGiven
		}
	}
	return cellBlank
}

func validateChartDocument(definition, answerKey json.RawMessage) error {
	if err := registry.ValidateSchema("chart.definition.schema.json", definition); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := registry.ValidateSchema("chart.answer_key.schema.json", answerKey); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	def, key, err := decodeChart(definition, answerKey)
	if err != nil {
		return err
	}
	return checkChart(def, key)
}

func checkChart(def chartDefinition, key chartAnswerKey) error {
	cols := map[string]struct{}{}
	for _, col := range def.Columns {
		if _, ok := cols[col.ID]; ok {
			return fmt.Errorf("%w: duplicate column %s", ErrInvalid, col.ID)
		}
		cols[col.ID] = struct{}{}
	}
	rows := map[string]chartRow{}
	for _, row := range def.Rows {
		if _, ok := rows[row.ID]; ok {
			return fmt.Errorf("%w: duplicate row %s", ErrInvalid, row.ID)
		}
		rows[row.ID] = row
		if row.State == rowFill {
			if _, ok := cols[row.GivenCol]; !ok {
				return fmt.Errorf("%w: row %s given column %s", ErrInvalid, row.ID, row.GivenCol)
			}
		}
	}
	for id := range def.Cells {
		rowID, colID, ok := splitCellID(id)
		if !ok {
			return fmt.Errorf("%w: cell %s", ErrInvalid, id)
		}
		if _, ok := rows[rowID]; !ok {
			return fmt.Errorf("%w: cell %s", ErrInvalid, id)
		}
		if _, ok := cols[colID]; !ok {
			return fmt.Errorf("%w: cell %s", ErrInvalid, id)
		}
	}
	for id := range key.Cells {
		rowID, colID, ok := splitCellID(id)
		if !ok {
			return fmt.Errorf("%w: key cell %s", ErrInvalid, id)
		}
		row, ok := rows[rowID]
		if !ok {
			return fmt.Errorf("%w: key cell %s", ErrInvalid, id)
		}
		if _, ok := cols[colID]; !ok {
			return fmt.Errorf("%w: key cell %s", ErrInvalid, id)
		}
		if cellState(def, row, colID) != cellBlank {
			return fmt.Errorf("%w: key cell %s is not a blank", ErrInvalid, id)
		}
	}
	return nil
}

func decodeChart(definition, answerKey json.RawMessage) (chartDefinition, chartAnswerKey, error) {
	var def chartDefinition
	if err := json.Unmarshal(definition, &def); err != nil {
		return chartDefinition{}, chartAnswerKey{}, fmt.Errorf("%w: chart definition: %v", ErrInvalid, err)
	}
	var key chartAnswerKey
	if len(bytes.TrimSpace(answerKey)) == 0 || bytes.Equal(bytes.TrimSpace(answerKey), []byte("null")) {
		key.Cells = map[string]chartKeyCell{}
	} else if err := json.Unmarshal(answerKey, &key); err != nil {
		return chartDefinition{}, chartAnswerKey{}, fmt.Errorf("%w: chart answer key: %v", ErrInvalid, err)
	}
	if key.Cells == nil {
		key.Cells = map[string]chartKeyCell{}
	}
	if def.Cells == nil {
		def.Cells = map[string]cellDef{}
	}
	return def, key, nil
}

func parseChartRef(config json.RawMessage) (chartRef, bool, error) {
	if len(bytes.TrimSpace(config)) == 0 {
		return chartRef{}, false, nil
	}
	var cfg struct {
		ChartRef *struct {
			ChartKey string   `json:"chart_key"`
			ChartID  int      `json:"chart_id"`
			Rows     []string `json:"rows"`
		} `json:"chart_ref"`
	}
	if err := json.Unmarshal(config, &cfg); err != nil {
		return chartRef{}, false, fmt.Errorf("%w: item config: %v", ErrInvalid, err)
	}
	if cfg.ChartRef == nil {
		return chartRef{}, false, nil
	}
	ref := chartRef{Key: cfg.ChartRef.ChartKey, ID: cfg.ChartRef.ChartID, Rows: append([]string(nil), cfg.ChartRef.Rows...)}
	if ref.ID < 1 && ref.Key == "" {
		return chartRef{}, false, fmt.Errorf("%w: chart ref needs a chart", ErrInvalid)
	}
	return ref, true, nil
}

func chartRefPresent(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null"))
}

func marshalKey(key chartAnswerKey) (json.RawMessage, error) {
	if key.Cells == nil {
		key.Cells = map[string]chartKeyCell{}
	}
	return json.Marshal(key)
}

func marshalDefinition(def chartDefinition) (json.RawMessage, error) {
	return json.Marshal(def)
}

func richText(text, lang string) json.RawMessage {
	if lang != "en" && lang != "target" {
		lang = "en"
	}
	raw, _ := json.Marshal(map[string]any{
		"type": "doc",
		"content": []any{map[string]any{
			"type":    "paragraph",
			"content": []any{map[string]any{"type": "text", "text": text, "lang": lang}},
		}},
	})
	return raw
}

func labelLang(text string) string {
	for _, r := range text {
		if r >= 0x0590 && r <= 0x05FF {
			return "target"
		}
	}
	return "en"
}

func splitCellID(id string) (string, string, bool) {
	row, col, ok := strings.Cut(id, "/")
	if !ok || row == "" || col == "" || strings.Contains(col, "/") {
		return "", "", false
	}
	if !idPattern.MatchString(row) || !idPattern.MatchString(col) {
		return "", "", false
	}
	return row, col, true
}

func parseTable(table string) ([][]string, error) {
	table = strings.TrimPrefix(table, "\uFEFF")
	table = strings.ReplaceAll(table, "\r\n", "\n")
	table = strings.ReplaceAll(table, "\r", "\n")
	delim := "\t"
	if !strings.Contains(table, "\t") {
		delim = ","
	}
	var grid [][]string
	for _, line := range strings.Split(table, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, delim)
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		grid = append(grid, parts)
	}
	if len(grid) < 2 {
		return nil, fmt.Errorf("%w: paste a header row and one verb", ErrInvalid)
	}
	return grid, nil
}

func classifyHeaders(headers []string, columns []chartColumn) (lexeme, gloss, root int, forms []int) {
	lexeme, gloss, root = -1, -1, -1
	custom := len(columns) == 0
	for i, header := range headers {
		switch headerKind(header) {
		case "lexeme":
			lexeme = i
		case "gloss":
			gloss = i
		case "root":
			root = i
		default:
			if !custom {
				if _, ok := formID(header, columns); ok {
					forms = append(forms, i)
				}
			}
		}
	}
	if custom {
		if lexeme < 0 && len(headers) > 0 {
			if _, isForm := formID(headers[0], nil); !isForm {
				lexeme = 0
			}
		}
		for i := range headers {
			if i == lexeme || i == gloss || i == root {
				continue
			}
			forms = append(forms, i)
		}
		return lexeme, gloss, root, forms
	}
	if lexeme < 0 && len(headers) > 0 && headerKind(headers[0]) == "" {
		if _, ok := formID(headers[0], columns); !ok {
			lexeme = 0
		}
	}
	if len(forms) == 0 {
		forms = forms[:0]
		for i := range headers {
			if i == lexeme || i == gloss || i == root {
				continue
			}
			forms = append(forms, i)
		}
	}
	return lexeme, gloss, root, forms
}

func headerKind(header string) string {
	switch strings.ToLower(strings.TrimSpace(header)) {
	case "lexeme", "verb", "infinitive":
		return "lexeme"
	case "gloss", "english", "meaning":
		return "gloss"
	case "root":
		return "root"
	default:
		return ""
	}
}

func matchFormColumns(headers []string, formCols []int, columns []chartColumn) (map[int]string, error) {
	if len(formCols) == 0 {
		return nil, fmt.Errorf("%w: the paste has no form columns", ErrInvalid)
	}
	out := map[int]string{}
	matched := 0
	for _, idx := range formCols {
		if id, ok := formID(headers[idx], columns); ok {
			out[idx] = id
			matched++
		}
	}
	if matched == 0 && len(formCols) == len(columns) {
		for i, idx := range formCols {
			out[idx] = columns[i].ID
		}
		return out, nil
	}
	if matched != len(formCols) {
		return nil, fmt.Errorf("%w: a pasted column does not match the chart", ErrInvalid)
	}
	return out, nil
}

func formID(header string, columns []chartColumn) (string, bool) {
	h := strings.TrimSpace(header)
	if h == "" {
		return "", false
	}
	if id, ok := pronounIDs[h]; ok && (len(columns) == 0 || hasColumn(columns, id)) {
		return id, true
	}
	for _, col := range columns {
		if strings.EqualFold(col.ID, h) || labelText(col.Label) == h {
			return col.ID, true
		}
	}
	if len(columns) == 0 && (idPattern.MatchString(h) || pronounIDs[h] != "") {
		if id, ok := pronounIDs[h]; ok {
			return id, true
		}
		return h, true
	}
	return "", false
}

func hasColumn(columns []chartColumn, id string) bool {
	for _, col := range columns {
		if col.ID == id {
			return true
		}
	}
	return false
}

func slugID(label string, n int) string {
	h := strings.TrimSpace(label)
	if id, ok := pronounIDs[h]; ok {
		return id
	}
	if idPattern.MatchString(h) {
		return h
	}
	return fmt.Sprintf("c%d", n)
}

// labelText reads a chart column's rich-text label without inserting spaces between runs.
func labelText(raw json.RawMessage) string {
	var doc struct {
		Content []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ""
	}
	var b strings.Builder
	for _, block := range doc.Content {
		for _, inline := range block.Content {
			b.WriteString(inline.Text)
		}
	}
	return b.String()
}

func splitAsterisk(lexeme string) (string, bool) {
	lexeme = strings.TrimSpace(lexeme)
	if strings.HasSuffix(lexeme, "*") {
		return strings.TrimSpace(strings.TrimSuffix(lexeme, "*")), true
	}
	return lexeme, false
}

func isNotApplicable(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "—", "–", "-", "n/a", "na", "n.a.":
		return true
	default:
		return false
	}
}

var pronounIDs = map[string]string{
	"ani": "ani", "אני": "ani",
	"atah": "atah", "אתה": "atah",
	"at": "at", "את": "at",
	"hu": "hu", "הוא": "hu",
	"hi": "hi", "היא": "hi",
	"anachnu": "anachnu", "אנחנו": "anachnu",
	"atem": "atem", "אתם": "atem",
	"aten": "aten", "אתן": "aten",
	"hem-henah": "hem-henah", "הם|הנה": "hem-henah", "הם/הנה": "hem-henah",
	"aten-henah": "aten-henah", "אתן|הנה": "aten-henah", "אתן/הנה": "aten-henah",
	"hem": "hem", "הם": "hem",
	"ms": "ms", "fs": "fs", "mp": "mp", "fp": "fp",
}

// responseCells reads the grid response shape {"cells": {id: text}}.
func responseCells(raw json.RawMessage) (map[string]string, error) {
	var body struct {
		Cells map[string]string `json:"cells"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, fmt.Errorf("%w: chart response: %v", ErrInvalid, err)
	}
	if body.Cells == nil {
		body.Cells = map[string]string{}
	}
	return body.Cells, nil
}

// asciiKey reports whether a chart's stable key is safe to cite from a worksheet.
func asciiKey(key string) bool {
	return keyPattern.MatchString(key)
}

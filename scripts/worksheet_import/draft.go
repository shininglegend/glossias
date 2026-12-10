package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"glossias/src/pkg/worksheets"

	"golang.org/x/text/unicode/norm"
)

// errHebrewOnly is returned for a workbook with Greek and no Hebrew.
var errHebrewOnly = fmt.Errorf("importer is Hebrew only")

// Output is the drafts and cropped pictures from one or more documents.
type Output struct {
	Drafts []worksheets.ImportRequest
	Files  map[string][]byte
}

// ReadOptions carries optional key documents and rendered page images.
// Page images are named by worksheet code ("7.1.png") and are used when a
// picture line has no embedded drawing. Key documents contribute red runs,
// matched to worksheets by code.
type ReadOptions struct {
	Name  string
	Keys  [][]byte
	Pages map[string][]byte
}

// ReadWorkbook turns a Hebrew worksheet .docx into drafts that validate
// against the item-type schemas. Weeks 1–6 are flagged needs_key and stored
// without answer keys. Red runs are the typed keys for later weeks.
func ReadWorkbook(docx []byte, opt ReadOptions) (Output, error) {
	blocks, err := readDocx(docx)
	if err != nil {
		return Output{}, err
	}
	lines := linesOf(blocks)
	for _, key := range opt.Keys {
		keyBlocks, err := readDocx(key)
		if err != nil {
			return Output{}, fmt.Errorf("key: %w", err)
		}
		lines = overlayByCode(lines, linesOf(keyBlocks))
	}
	if err := rejectGreek(lines); err != nil {
		return Output{}, err
	}
	sheets, charts := splitSections(lines, codeFromName(opt.Name))
	out := Output{Files: map[string][]byte{}}
	for _, sheet := range sheets {
		draft, files := buildSheet(sheet, opt.Name, opt.Pages)
		for k, v := range files {
			out.Files[k] = v
		}
		out.Drafts = append(out.Drafts, draft)
	}
	if len(charts) > 0 {
		out.Drafts = append(out.Drafts, worksheets.ImportRequest{Charts: charts})
	}
	if len(out.Drafts) == 0 {
		return Output{}, fmt.Errorf("docx: no worksheet heading in %s", opt.Name)
	}
	return out, nil
}

type line struct {
	style  string
	runs   []run
	images []docxImage
	table  *docTable
}

func (l line) plain() string {
	var b strings.Builder
	for _, r := range l.runs {
		b.WriteString(r.text)
	}
	return strings.TrimSpace(untab(norm.NFC.String(b.String())))
}

func (l line) black() string {
	var b strings.Builder
	for _, r := range l.runs {
		if !r.red {
			b.WriteString(r.text)
		}
	}
	return strings.TrimSpace(untab(norm.NFC.String(b.String())))
}

var reTabs = regexp.MustCompile(`[ ]*\t[ \t]*`)

// untab turns each stretch of tabs (a column gap in the source) into one
// space. Only clozePieces reads the tabs themselves.
func untab(s string) string { return reTabs.ReplaceAllString(s, " ") }

func (l line) reds() []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		s := strings.TrimSpace(norm.NFC.String(cur.String()))
		if s != "" {
			out = append(out, s)
		}
		cur.Reset()
	}
	for _, r := range l.runs {
		if r.red {
			cur.WriteString(r.text)
			continue
		}
		// A space between two red runs belongs to one answer.
		if cur.Len() > 0 && strings.Trim(r.text, " ") == "" {
			cur.WriteString(r.text)
			continue
		}
		flush()
	}
	flush()
	return out
}

func linesOf(blocks []block) []line {
	out := make([]line, 0, len(blocks))
	for _, b := range blocks {
		if b.para != nil {
			out = append(out, line{style: b.para.style, runs: b.para.runs, images: b.para.images})
		}
		if b.table != nil {
			out = append(out, line{table: b.table})
		}
	}
	return out
}

type section struct {
	code, title string
	week, part  int
	lines       []line
}

func splitSections(lines []line, fallback string) ([]section, []worksheets.ImportChart) {
	var sheets []section
	var charts []worksheets.ImportChart
	var cur *section
	var chart *chartAcc
	flushChart := func() {
		if chart == nil {
			return
		}
		if built, ok := chart.chart(); ok {
			charts = append(charts, built)
		}
		chart = nil
	}
	for _, ln := range lines {
		text := ln.plain()
		if code, title, ok := worksheetHeading(text, ln); ok {
			flushChart()
			week, part := mustCode(code)
			sheets = append(sheets, section{code: code, title: title, week: week, part: part})
			cur = &sheets[len(sheets)-1]
			continue
		}
		if n, title, ok := chartHeading(text); ok {
			flushChart()
			cur = nil
			chart = &chartAcc{number: n, title: title, shape: shapeOf(text), binyan: binyanOf(text)}
			continue
		}
		if chart != nil {
			chart.add(ln)
			continue
		}
		if cur == nil && fallback != "" && len(sheets) == 0 {
			week, part := mustCode(fallback)
			sheets = append(sheets, section{code: fallback, week: week, part: part})
			cur = &sheets[len(sheets)-1]
		}
		if cur != nil {
			cur.lines = append(cur.lines, ln)
		}
	}
	flushChart()
	return sheets, charts
}

// keyWindow is how many neighbouring key sheets, on each side, are searched
// for a line the same-numbered key sheet lacks: the key is from another
// year, and an exercise can sit one sheet earlier or later there (2025's
// 10.2 line is in 2022's 10.3).
const keyWindow = 1

func overlayByCode(blank, key []line) []line {
	bSheets, _ := splitSections(blank, "")
	kSheets, _ := splitSections(key, "")
	at := map[string]int{}
	for i, s := range kSheets {
		at[s.code] = i
	}
	if len(at) == 0 {
		return overlayLines(blank, key)
	}
	var out []line
	for _, s := range bSheets {
		out = append(out, line{runs: []run{{text: "Worksheet " + s.code + " (" + s.title + ")"}}})
		lines := s.lines
		if i, ok := at[s.code]; ok {
			lines = overlayLines(lines, kSheets[i].lines)
			var near []line
			for k := max(0, i-keyWindow); k <= min(len(kSheets)-1, i+keyWindow); k++ {
				if k != i {
					near = append(near, kSheets[k].lines...)
				}
			}
			lines = overlayUnique(lines, near)
		}
		out = append(out, lines...)
	}
	return out
}

// overlayUnique gives a line that has a blank but no answer yet the answers
// of the one key line with the same text. Text that occurs more than once
// ("(Hebrew) ____") is left alone: which occurrence is meant is unknowable.
func overlayUnique(lines, key []line) []line {
	count := map[string]int{}
	byText := map[string]line{}
	for _, k := range key {
		sk := skeleton(k)
		count[sk]++
		byText[sk] = k
	}
	out := make([]line, len(lines))
	copy(out, lines)
	for i, ln := range out {
		if len(ln.reds()) > 0 || !strings.Contains(ln.black(), "_") {
			continue
		}
		sk := skeleton(ln)
		if count[sk] != 1 {
			continue
		}
		if reds := byText[sk].reds(); len(reds) > 0 {
			out[i].runs = insertReds(ln.runs, reds)
		}
	}
	return out
}

// overlayLines copies the key's red answers onto the blank workbook's lines.
// The two documents come from different years and do not have the same
// lines, so lines are paired by their text (marks, blanks and points
// ignored) rather than by position; a blank line with no counterpart in the
// key gets no answer.
func overlayLines(blank, key []line) []line {
	out := make([]line, len(blank))
	copy(out, blank)
	for _, pair := range alignLines(blank, key) {
		i, j := pair[0], pair[1]
		reds := key[j].reds()
		if len(reds) == 0 {
			continue
		}
		out[i].runs = insertReds(out[i].runs, reds)
	}
	return out
}

// alignLines pairs blank and key lines whose skeletons match, keeping both
// orders (a longest common subsequence).
func alignLines(blank, key []line) [][2]int {
	a := make([]string, len(blank))
	for i, ln := range blank {
		a[i] = skeleton(ln)
	}
	b := make([]string, len(key))
	// alt is the key line read with its red text, for answers that are
	// words the blank workbook prints, such as the marked option of
	// "{אֱמֶת\שֶׁקֶר}".
	alt := make([]string, len(key))
	for j, ln := range key {
		b[j] = skeleton(ln)
		if len(ln.reds()) > 0 {
			alt[j] = skeletonText(ln.plain())
		}
	}
	same := func(i, j int) bool { return a[i] == b[j] || (alt[j] != "" && a[i] == alt[j]) }
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if same(i, j) {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var pairs [][2]int
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case same(i, j):
			pairs = append(pairs, [2]int{i, j})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// skeleton is the line's black text without niqqud, underscores, points,
// punctuation or spacing, plus a marker when the line has an answer slot
// (underscores or red text): what stays the same between a blank workbook
// and its key.
func skeleton(ln line) string {
	if ln.table != nil {
		return "#table"
	}
	sk := skeletonText(ln.black())
	if strings.Contains(ln.black(), "_") || len(ln.reds()) > 0 {
		sk += "|_"
	}
	return sk
}

// skeletonText keeps only the letters and digits of text, without niqqud
// or points.
func skeletonText(text string) string {
	text, _, _ = takePoints(stripMarks(text))
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var reUnderscores = regexp.MustCompile(`_+`)

// insertReds drops the line's own red runs and puts each answer right after
// the next run of underscores, where the blank is; answers left over go at
// the end of the line. Underscores are found in the joined text, since Word
// may split one blank across runs.
func insertReds(runs []run, reds []string) []run {
	var black []run
	var joined strings.Builder
	for _, r := range runs {
		if !r.red {
			black = append(black, r)
			joined.WriteString(r.text)
		}
	}
	var at []int
	for _, loc := range reUnderscores.FindAllStringIndex(joined.String(), len(reds)) {
		at = append(at, loc[1])
	}
	out := make([]run, 0, len(black)+len(reds))
	next, pos := 0, 0
	for _, r := range black {
		end := pos + len(r.text)
		cut := 0
		for next < len(at) && at[next] <= end {
			if piece := r.text[cut : at[next]-pos]; piece != "" {
				out = append(out, run{text: piece, bold: r.bold, italic: r.italic})
			}
			out = append(out, run{text: reds[next], red: true})
			cut = at[next] - pos
			next++
		}
		if rest := r.text[cut:]; rest != "" {
			out = append(out, run{text: rest, bold: r.bold, italic: r.italic})
		}
		pos = end
	}
	for _, red := range reds[next:] {
		out = append(out, run{text: red, red: true})
	}
	return out
}

func rejectGreek(lines []line) error {
	var he, gr int
	for _, ln := range lines {
		for _, r := range ln.plain() {
			switch {
			case isHebrew(r):
				he++
			case unicode.Is(unicode.Greek, r):
				gr++
			}
		}
	}
	if gr > 0 && he == 0 {
		return errHebrewOnly
	}
	return nil
}

var (
	reWorksheet = regexp.MustCompile(`(?i)^worksheet\s+(\d+)\.(\d+)\b(?:\s*[\(\[]\s*(.*?)\s*[\)\]])?\s*$`)
	reBareCode  = regexp.MustCompile(`^(\d+)\.(\d+)$`)
	reChart     = regexp.MustCompile(`(?i)^0*(\d+)\s+verb answers\b(.*)$`)
	rePoints    = regexp.MustCompile(`(?i)\s*\((\d*\.?\d+)\s*pts?\)`)
	rePassage   = regexp.MustCompile(`(?i)^passage:?\s*(.*)$`)
	rePair      = regexp.MustCompile(`^(.+?)\s+[-–—=]\s+(.+)$`)
	reQuoted    = regexp.MustCompile(`"([^"]+)"|“([^”]+)”`)
	reStory     = regexp.MustCompile(`(?i)\bstory\s+(\d{2}[a-c])\b`)
	reCue       = regexp.MustCompile(`\b(1cs|1cp|2ms|2fs|2mp|2fp|3ms|3fs|3mp|3fp)\b`)
	reMinutes   = regexp.MustCompile(`(?i)\b(\d+)\s+minutes?\b`)
	reFileCode  = regexp.MustCompile(`(\d+)\.(\d+)`)
)

func worksheetHeading(text string, ln line) (string, string, bool) {
	if len(ln.reds()) > 0 {
		return "", "", false
	}
	if m := reWorksheet.FindStringSubmatch(text); m != nil {
		return m[1] + "." + m[2], strings.TrimSpace(m[3]), true
	}
	if reBareCode.MatchString(text) {
		return text, "", true
	}
	return "", "", false
}

func chartHeading(text string) (int, string, bool) {
	m := reChart.FindStringSubmatch(text)
	if m == nil {
		return 0, "", false
	}
	n, _ := strconv.Atoi(m[1])
	return n, strings.TrimSpace(text), true
}

func codeFromName(name string) string {
	m := reFileCode.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	return m[1] + "." + m[2]
}

func mustCode(code string) (int, int) {
	week, part, err := worksheets.ParseCode(code)
	if err != nil {
		return 0, 0
	}
	return week, part
}

func shapeOf(text string) string {
	low := strings.ToLower(text)
	switch {
	case strings.Contains(low, "yiqtol"):
		return "yiqtol"
	case strings.Contains(low, "qotel"), strings.Contains(low, "participle"):
		return "qotel"
	case strings.Contains(low, "qatal"):
		return "qatal"
	default:
		return ""
	}
}

func binyanOf(text string) string {
	// "Pi’el", "Hif'il": the apostrophe is the transliterated aleph/ayin.
	low := strings.NewReplacer("’", "", "'", "", "ʼ", "", "‘", "").Replace(strings.ToLower(text))
	for _, name := range []string{"hitpael", "hifil", "nifal", "piel", "pual", "hofal", "paal"} {
		if strings.Contains(low, name) {
			return name
		}
	}
	return ""
}

type chartAcc struct {
	number        int
	title         string
	shape, binyan string
	hints         []string
	table         *docTable
}

func (c *chartAcc) add(ln line) {
	if ln.table != nil && c.table == nil {
		c.table = ln.table
		return
	}
	text := ln.plain()
	if text == "" {
		return
	}
	if c.shape == "" {
		c.shape = shapeOf(text)
	}
	if c.binyan == "" {
		c.binyan = binyanOf(text)
	}
	if shapeOf(text) == "" && binyanOf(text) == "" {
		c.hints = append(c.hints, text)
	}
}

// chart turns the verb table into a schema-valid chart through the same
// table reader the chart builder uses (ASCII row and column ids, cells keyed
// rowId/colId). A table that matches no preset is tried as custom columns.
// ok is false when there is no usable table; the chart is then left for the
// professor to build.
func (c *chartAcc) chart() (worksheets.ImportChart, bool) {
	shape, binyan := c.shape, c.binyan
	if shape == "" {
		shape = "qatal"
	}
	if binyan == "" {
		binyan = "paal"
	}
	if c.table == nil || len(c.table.rows) < 2 {
		return worksheets.ImportChart{}, false
	}
	var lines []string
	for i, row := range c.table.rows {
		cells := make([]string, len(row))
		for j, cell := range row {
			text := firstNonEmpty(cell.text, cell.red)
			if i > 0 && j > 0 {
				// Red is the answer; black text in a form cell is a given.
				text = firstNonEmpty(cell.red, cell.text)
			}
			cells[j] = strings.ReplaceAll(text, "\t", " ")
		}
		lines = append(lines, strings.Join(cells, "\t"))
	}
	table := strings.Join(lines, "\n")
	def, key, err := worksheets.BuildChartFromTable(shape, table)
	if err != nil {
		def, key, err = worksheets.BuildChartFromTable(worksheets.ShapeCustom, table)
	}
	if err != nil {
		return worksheets.ImportChart{}, false
	}
	return worksheets.ImportChart{
		Key:        fmt.Sprintf("%02d-%s-%s", c.number, binyan, shape),
		Definition: def,
		AnswerKey:  key,
	}, true
}

func buildSheet(s section, source string, pages map[string][]byte) (worksheets.ImportRequest, map[string][]byte) {
	b := &sheetBuilder{
		code: s.code, title: s.title, week: s.week, part: s.part,
		files: map[string][]byte{}, pages: pages,
	}
	b.consume(s.lines)
	b.closeGroup()
	b.flushPassage()
	if len(b.items) == 0 {
		b.items = append(b.items, fallbackItem("Imported worksheet "+s.code+"."))
	}
	ref := source
	if ref == "" {
		ref = s.code + ".docx"
	}
	req := worksheets.ImportRequest{
		Worksheet: &worksheets.ImportWorksheet{
			Code:           s.code,
			Title:          s.title,
			LanguageCode:   worksheets.LangHebrew,
			ExpectedPoints: expectedPoints(s.week, s.part),
			SourceRef:      ref + "#" + s.code,
			Settings:       json.RawMessage(`{"feedback":"per_item","graded_marks":[]}`),
		},
		Items:    b.items,
		Media:    b.media,
		Passages: b.passages,
	}
	return req, b.files
}

func expectedPoints(week, part int) *float64 {
	switch {
	case week >= 7 && week <= 27:
		return floatPtr(20)
	case week == 28 && part == 1:
		return floatPtr(6)
	default:
		return nil
	}
}

func floatPtr(v float64) *float64 { return &v }

type sheetBuilder struct {
	code, title   string
	week, part    int
	items         []worksheets.ImportItem
	media         []worksheets.ImportMedia
	passages      []worksheets.ImportPassage
	files         map[string][]byte
	pages         map[string][]byte
	seq           int
	groupID       string
	groupOpen     bool
	inPassage     bool
	passageStored bool
	passageName   string
	passageCount  int
	passageLines  []string
	matchText     string
	matchFlags    []string
	matchPts      float64
	matchPairs    [][2]string
	words         []string
	wordPts       float64
	opened        string // client id of the response openAnswer last opened
}

func (b *sheetBuilder) nextID() string {
	b.seq++
	return fmt.Sprintf("%s-%d", strings.ReplaceAll(b.code, ".", "-"), b.seq)
}

func (b *sheetBuilder) consume(lines []line) {
	for i := 0; i < len(lines); i++ {
		ln := lines[i]
		if word, pts, ok := wordCheck(ln); ok {
			b.words = append(b.words, word)
			b.wordPts += pts
			continue
		}
		if ln.table != nil || ln.plain() != "" {
			b.flushWords()
		}
		if ln.table != nil {
			b.closeGroup()
			b.add(fallbackItem(tableText(ln.table)))
			continue
		}
		text := ln.plain()
		if text == "" && len(ln.images) == 0 {
			if b.inPassage {
				b.inPassage = false
				b.flushPassage()
			}
			continue
		}
		if m := rePassage.FindStringSubmatch(text); m != nil && len(ln.reds()) == 0 {
			b.flushPassage()
			b.passageStored = false
			b.passageLines = nil
			b.inPassage = true
			b.passageCount++
			b.passageName = "Passage " + b.code
			if b.passageCount > 1 {
				b.passageName = fmt.Sprintf("Passage %s.%d", b.code, b.passageCount)
			}
			if strings.TrimSpace(m[1]) != "" {
				b.passageLines = append(b.passageLines, strings.TrimSpace(m[1]))
			}
			continue
		}
		if b.inPassage && !looksLikeItem(text) {
			b.passageLines = append(b.passageLines, text)
			continue
		}
		if b.inPassage {
			b.inPassage = false
			b.flushPassage()
		}
		if b.matchText != "" && rePair.MatchString(ln.black()) && len(ln.reds()) == 0 {
			m := rePair.FindStringSubmatch(ln.black())
			b.matchPairs = append(b.matchPairs, [2]string{strings.TrimSpace(m[1]), strings.TrimSpace(m[2])})
			continue
		}
		b.flushMatch()
		if bare, pts, _ := takePoints(ln.black()); len(ln.reds()) == 0 && reWritingSpace.MatchString(bare) {
			// Lines to write on, under the prompt they belong to; the last
			// may carry that prompt's points ("_____ (3 pts)").
			b.openAnswer(pts)
			continue
		}
		if strings.Contains(strings.ToLower(ln.black()), "draw a line") && len(ln.images) == 0 {
			_, pts, _ := takePoints(ln.black())
			fixed, flagged := applyTyposToLine(b.code, ln)
			b.matchText = strings.TrimSpace(stripPointRuns(fixed).black())
			b.matchPts = pts
			b.matchFlags = nil
			if flagged {
				b.matchFlags = []string{"source_typo"}
			}
			continue
		}
		if len(ln.images) > 0 || (len(b.pages) > 0 && pageImage(b.pages, b.code) != nil && pictureLine(text)) {
			b.closeGroup()
			b.openGroup(ln)
			if strings.TrimSpace(ln.black()) != "" && questionText(ln.black()) {
				child := b.itemFrom(ln)
				child.ParentClientID = b.groupID
				b.items = append(b.items, child)
			}
			continue
		}
		item := b.itemFrom(ln)
		if b.groupOpen && (item.Type == worksheets.TypeResponse || item.Type == worksheets.TypeCloze || item.Type == worksheets.TypeChoice) {
			item.ParentClientID = b.groupID
			b.items = append(b.items, item)
			continue
		}
		b.closeGroup()
		b.add(item)
	}
	b.flushMatch()
	b.flushWords()
}

var (
	reWritingSpace = regexp.MustCompile(`^[_\s.]+$`)
	reWordCheck    = regexp.MustCompile(`^([^\s:]+)\s*:\s*□[\s_]*$`)
)

// openAnswer is called for lines to write on under the last item. An
// auto-graded response with no key there is an open question ("In what other
// contexts are they paired?"): it is answered in a paragraph and read by the
// AI, or by the professor when it carries no points.
func (b *sheetBuilder) openAnswer(points float64) {
	if len(b.items) == 0 {
		return
	}
	it := &b.items[len(b.items)-1]
	if it.Type != worksheets.TypeResponse || keyText(*it) != "" {
		return
	}
	it.Points += points
	auto := it.Grading == worksheets.GradingAuto || it.Grading == worksheets.GradingAutoThenAI
	if !auto && b.opened != it.ClientID {
		// Already read by the AI or the professor: only the points move.
		return
	}
	b.opened = it.ClientID
	var cfg map[string]any
	if json.Unmarshal(it.Config, &cfg) != nil {
		return
	}
	cfg["size"] = "paragraph"
	if lang, _ := cfg["language"].(string); lang == "target" && !promptHasHebrew(cfg["prompt"]) {
		cfg["language"] = "en"
	}
	it.Config = mustRaw(cfg)
	it.Grading = worksheets.GradingAI
	if it.Points == 0 {
		it.Grading = worksheets.GradingTeacher
	}
	it.ReviewFlags = slices.DeleteFunc(it.ReviewFlags, func(f string) bool { return f == "needs_key" })
}

// promptHasHebrew is true when the prompt is mostly Hebrew text.
func promptHasHebrew(prompt any) bool {
	raw, _ := json.Marshal(prompt)
	var he, en int
	for _, r := range string(raw) {
		switch {
		case isHebrew(r):
			he++
		case r < 128 && unicode.IsLetter(r):
			en++
		}
	}
	return he > en
}

func keyText(it worksheets.ImportItem) string {
	if len(it.AnswerKey) == 0 || string(it.AnswerKey) == "null" {
		return ""
	}
	return string(it.AnswerKey)
}

// wordCheck reads "בִּקֵּשׁ: □ (.5 pt)": one of the words a story retelling
// must use, ticked off by the student.
func wordCheck(ln line) (string, float64, bool) {
	if ln.table != nil || len(ln.reds()) > 0 {
		return "", 0, false
	}
	text, pts, _ := takePoints(ln.black())
	m := reWordCheck.FindStringSubmatch(text)
	if m == nil || !hasHebrew(m[1]) {
		return "", 0, false
	}
	return m[1], pts, true
}

// flushWords turns the run of word checkboxes just read into one task.
func (b *sheetBuilder) flushWords() {
	if len(b.words) == 0 {
		return
	}
	checks := make([]any, 0, len(b.words))
	for i, word := range b.words {
		checks = append(checks, map[string]any{
			"id": fmt.Sprintf("box%d", i+1),
			"label": map[string]any{"type": "doc", "content": []any{map[string]any{
				"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": word, "lang": "target"}},
			}}},
		})
	}
	b.closeGroup()
	b.add(worksheets.ImportItem{
		Type: worksheets.TypeTask, Points: b.wordPts, Grading: worksheets.GradingCompletion,
		Config: mustRaw(map[string]any{"boxes": len(checks), "checks": checks}),
	})
	b.words, b.wordPts = nil, 0
}

func (b *sheetBuilder) add(it worksheets.ImportItem) {
	if it.ClientID == "" {
		it.ClientID = b.nextID()
	}
	b.items = append(b.items, it)
}

func (b *sheetBuilder) itemFrom(ln line) worksheets.ImportItem {
	raw := ln.plain()
	_, points, _ := takePoints(ln.black())
	ln, flagged := applyTyposToLine(b.code, ln)
	ln = stripPointRuns(ln)
	text := strings.TrimSpace(ln.black())
	if text == "" {
		text = " "
	}
	flags := []string{}
	if flagged {
		flags = append(flags, "source_typo")
	}
	it := classify(b, text, points, flags, ln)
	it.ClientID = b.nextID()
	it = finish(b.week, it, raw)
	b.noteMedia(text, it.Type)
	return it
}

func classify(b *sheetBuilder, text string, points float64, flags []string, ln line) worksheets.ImportItem {
	box := strings.Contains(text, "□")
	if box {
		text = strings.Join(strings.Fields(strings.ReplaceAll(text, "□", " ")), " ")
	}
	low := strings.ToLower(text)
	slot := strings.Contains(text, "__") || strings.Contains(text, "[[") || len(ln.reds()) > 0
	switch {
	case strings.HasPrefix(text, "=") || headingStyle(ln.style):
		return instructionItem(strings.TrimSpace(strings.TrimPrefix(text, "=")), flags)
	case strings.Contains(low, "speed-read") || strings.Contains(low, "speed read") || (strings.Contains(low, "min") && strings.Contains(low, "sec")):
		return durationItem(b, text, points, flags)
	case strings.Contains(low, "trace") || strings.Contains(low, "handwriting") || strings.Contains(low, "alef-bet") || strings.Contains(low, "alef bet"):
		return printItem(b, text, points, flags, ln)
	case braceOf(text) != "":
		return choiceBrace(text, points, flags, ln.reds())
	case isMC(text):
		return choiceMC(text, points, flags, ln.reds())
	case strings.Contains(low, "draw a line"):
		return responseItem(text, points, flags, nil, 0)
	case strings.Contains(low, "fill in the") && (strings.Contains(low, "qatal") || strings.Contains(low, "yiqtol") || strings.Contains(low, "qotel") || strings.Contains(low, "participle") || strings.Contains(low, "chart")):
		return gridItem(text, points, flags)
	case strings.Contains(low, "find the") || strings.Contains(low, "find a "):
		return findItem(b, text, points, flags, ln.reds())
	case isTask(low), box && !slot:
		return taskItem(b, text, points, flags)
	case points == 0 && !slot && strings.Contains(low, "from memory") && strings.Contains(low, "write"):
		// A retelling the professor reads; its points are on the word boxes.
		return worksheets.ImportItem{
			Type: worksheets.TypeResponse, Grading: worksheets.GradingTeacher, ReviewFlags: flags,
			Config: mustRaw(map[string]any{"prompt": richText(text), "language": "target", "size": "paragraph"}),
		}
	case points == 0 && !slot && !strings.Contains(text, "?"):
		// Worth nothing and nothing to fill in: notes and directions.
		return instructionItem(text, flags)
	case strings.Contains(text, "[[") || strings.Contains(text, "____") || strings.Contains(text, "__") || (strings.Contains(text, "|") && strings.Contains(text, "(")):
		return clozeItem(text, points, flags, ln)
	default:
		return responseItem(text, points, flags, ln.reds(), b.week)
	}
}

func finish(week int, it worksheets.ImportItem, raw string) worksheets.ImportItem {
	it = applyWeek(week, it)
	if itemValid(it) {
		return it
	}
	if it.Type != worksheets.TypeResponse {
		retry := applyWeek(week, responseItem(raw, it.Points, it.ReviewFlags, nil, week))
		if itemValid(retry) {
			return retry
		}
	}
	return fallbackItem(raw)
}

func applyWeek(week int, it worksheets.ImportItem) worksheets.ImportItem {
	switch it.Type {
	case worksheets.TypeInstruction, worksheets.TypeTask, worksheets.TypeDuration, worksheets.TypePrint, worksheets.TypeGroup:
		it.AnswerKey = nil
	}
	if it.Type == worksheets.TypeInstruction {
		it.Points = 0
	}
	if week <= 6 && keyed(it.Type) {
		it.AnswerKey = nil
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	}
	return it
}

func keyed(itemType string) bool {
	switch itemType {
	case worksheets.TypeResponse, worksheets.TypeCloze, worksheets.TypeChoice, worksheets.TypeMatch, worksheets.TypeGrid, worksheets.TypeSelect:
		return true
	default:
		return false
	}
}

func itemValid(it worksheets.ImportItem) bool {
	return worksheets.ValidateItem(worksheets.Item{
		Type:          it.Type,
		SchemaVersion: it.SchemaVersion,
		Config:        it.Config,
		AnswerKey:     it.AnswerKey,
		Points:        it.Points,
		Grading:       it.Grading,
		ReviewFlags:   it.ReviewFlags,
	}) == nil
}

func fallbackItem(raw string) worksheets.ImportItem {
	text := strings.TrimSpace(raw)
	if text == "" {
		text = "Unparsed item."
	}
	return worksheets.ImportItem{
		Type:        worksheets.TypeInstruction,
		Grading:     worksheets.GradingNone,
		ReviewFlags: []string{"low_confidence"},
		Config:      mustRaw(map[string]any{"prompt": richText(text)}),
	}
}

func instructionItem(text string, flags []string) worksheets.ImportItem {
	if text == "" {
		text = "Instructions."
	}
	return worksheets.ImportItem{
		Type:        worksheets.TypeInstruction,
		Grading:     worksheets.GradingNone,
		ReviewFlags: flags,
		Config:      mustRaw(map[string]any{"prompt": richText(text)}),
	}
}

func durationItem(b *sheetBuilder, text string, points float64, flags []string) worksheets.ImportItem {
	cfg := map[string]any{"prompt": richText(text)}
	if m := reStory.FindStringSubmatch(text); m != nil {
		cfg["pair_key"] = m[1]
		b.addMedia("Story "+m[1]+" Audio", "audio", "")
	}
	return worksheets.ImportItem{
		Type: worksheets.TypeDuration, Points: points, Grading: worksheets.GradingCompletion,
		ReviewFlags: flags, Config: mustRaw(cfg),
	}
}

func printItem(b *sheetBuilder, text string, points float64, flags []string, ln line) worksheets.ImportItem {
	url := "workbook/" + b.code + "/print.png"
	if len(ln.images) > 0 && len(ln.images[0].data) > 0 {
		url = b.storeImage(ln.images[0], "print")
	}
	return worksheets.ImportItem{
		Type: worksheets.TypePrint, Points: points, Grading: worksheets.GradingCompletion,
		ReviewFlags: flags,
		Config:      mustRaw(map[string]any{"prompt": richText(text), "pages": []any{map[string]any{"url": url}}}),
	}
}

func taskItem(b *sheetBuilder, text string, points float64, flags []string) worksheets.ImportItem {
	names := mediaNames(text)
	kind := mediaKind(text, "")
	checks := make([]any, 0, max(1, len(names)))
	if len(names) == 0 {
		names = []string{shortLabel(text)}
	}
	for i, name := range names {
		b.addMedia(name, mediaKind(text, name), "")
		label := []any{map[string]any{"type": "text", "text": text, "lang": "en"}}
		if name != text {
			label = []any{
				map[string]any{"type": "text", "text": taskVerb(text, i) + " ", "lang": "en"},
				map[string]any{"type": "link", "target": "media", "name": name},
			}
		}
		checks = append(checks, map[string]any{
			"id":    fmt.Sprintf("box%d", i+1),
			"label": map[string]any{"type": "doc", "content": []any{map[string]any{"type": "paragraph", "content": label}}},
		})
	}
	if len(names) > 0 && kind == "video" {
		flags = addFlag(flags, "media_missing")
	}
	flags = addFlag(flags, "media_missing")
	return worksheets.ImportItem{
		Type: worksheets.TypeTask, Points: points, Grading: worksheets.GradingCompletion,
		ReviewFlags: flags,
		Config:      mustRaw(map[string]any{"boxes": len(checks), "checks": checks}),
	}
}

func choiceBrace(text string, points float64, flags []string, reds []string) worksheets.ImportItem {
	brace := braceOf(text)
	start, end, _ := braceSpan(text)
	statement := strings.TrimSpace(text[:start] + " " + text[end+1:])
	if statement == "" {
		statement = "True or false."
	}
	parts := splitOptions(brace)
	options := make([]any, 0, len(parts))
	var correct []string
	for i, part := range parts {
		star := strings.Contains(part, "*")
		label := strings.TrimSpace(strings.ReplaceAll(part, "*", ""))
		id := optionID(label, i)
		options = append(options, map[string]any{"id": id, "content": richText(label)})
		if star || redMatches(label, reds) {
			correct = append(correct, id)
		}
	}
	if len(options) < 2 {
		return responseItem(text, points, flags, reds, 7)
	}
	it := worksheets.ImportItem{
		Type: worksheets.TypeChoice, Points: points, Grading: worksheets.GradingAuto,
		ReviewFlags: flags,
		Config: mustRaw(map[string]any{
			"prompt": richText(statement), "multi": len(correct) > 1, "layout": "toggle", "shuffle": false,
			"options": options,
		}),
	}
	if len(correct) > 0 {
		it.AnswerKey = mustRaw(map[string]any{"correct": correct})
	} else {
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	}
	return it
}

func choiceMC(text string, points float64, flags []string, reds []string) worksheets.ImportItem {
	prompt, optionsText := splitMC(text)
	parts := splitOptions(optionsText)
	options := make([]any, 0, len(parts))
	var correct []string
	for i, part := range parts {
		star := strings.Contains(part, "*")
		label := strings.TrimSpace(strings.ReplaceAll(part, "*", ""))
		id := fmt.Sprintf("o%d", i+1)
		options = append(options, map[string]any{"id": id, "content": richText(label)})
		if star || redMatches(label, reds) {
			correct = append(correct, id)
		}
	}
	it := worksheets.ImportItem{
		Type: worksheets.TypeChoice, Points: points, Grading: worksheets.GradingAuto,
		ReviewFlags: flags,
		Config: mustRaw(map[string]any{
			"prompt": richText(prompt), "multi": len(correct) > 1, "layout": "list", "shuffle": false,
			"options": options,
		}),
	}
	if len(correct) > 0 {
		it.AnswerKey = mustRaw(map[string]any{"correct": correct})
	} else {
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	}
	return it
}

func gridItem(text string, points float64, flags []string) worksheets.ImportItem {
	shape := shapeOf(text)
	if shape == "" {
		shape = "qatal"
	}
	num := 7
	if m := regexp.MustCompile(`(\d{1,2})`).FindStringSubmatch(text); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 1 && n <= 28 {
			num = n
		}
	}
	verbs := hebrewTokens(text)
	if len(verbs) == 0 {
		verbs = []string{"row1"}
	}
	return worksheets.ImportItem{
		Type: worksheets.TypeGrid, Points: points, Grading: worksheets.GradingAuto,
		ReviewFlags: flags,
		Config: mustRaw(map[string]any{
			"prompt": richText(text),
			"chart_ref": map[string]any{
				"chart_key": fmt.Sprintf("%02d-%s-%s", num, firstNonEmpty(binyanOf(text), "paal"), shape),
				"rows":      verbs,
			},
		}),
	}
}

func findItem(b *sheetBuilder, text string, points float64, flags []string, reds []string) worksheets.ImportItem {
	if b.passageName == "" || len(b.passageLines) == 0 {
		return responseItem(text, points, flags, reds, b.week)
	}
	unit := "word"
	if strings.Contains(strings.ToLower(text), "line") {
		unit = "line"
	}
	it := worksheets.ImportItem{
		Type: worksheets.TypeSelect, Points: points, Grading: worksheets.GradingAuto,
		ReviewFlags: flags, PassageName: b.passageName,
		Config: mustRaw(map[string]any{
			"prompt": richText(text), "unit": unit, "max_selections": 1,
			"labels": []any{map[string]any{"id": "form", "name": "form"}},
		}),
	}
	unitIndex := -1
	if len(reds) > 0 {
		unitIndex = tokenIndex(b.passageLines, reds[0])
	}
	switch {
	case unitIndex >= 0:
		it.AnswerKey = mustRaw(map[string]any{
			"credit": "all_or_nothing",
			"targets": []any{map[string]any{
				"label": "form", "units": []int{unitIndex}, "text": reds[0],
			}},
		})
	case len(reds) > 0:
		// The red answer is not a passage token: leave the key for the
		// professor to anchor rather than pointing at the first word.
		it.ReviewFlags = addFlag(addFlag(it.ReviewFlags, "needs_key"), "low_confidence")
	default:
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	}
	return it
}

func clozeItem(text string, points float64, flags []string, ln line) worksheets.ImportItem {
	pieces, answers := clozePieces(ln)
	if len(answers) == 0 {
		return responseItem(text, points, flags, ln.reds(), 7)
	}
	paras := clozeParas(pieces)
	blanks := map[string]any{}
	complete := true
	for i, ans := range answers {
		if ans == "" {
			complete = false
		}
		blanks[fmt.Sprintf("b%d", i+1)] = map[string]any{"accepted": []string{ans}}
	}
	it := worksheets.ImportItem{
		Type: worksheets.TypeCloze, Points: points, Grading: worksheets.GradingAuto,
		ReviewFlags: flags,
		Config:      mustRaw(map[string]any{"prompt": map[string]any{"type": "doc", "content": paras}}),
	}
	if complete {
		it.AnswerKey = mustRaw(map[string]any{"credit": "all_or_nothing", "blanks": blanks})
	} else {
		// Every blank needs an answer; a partial key would grade wrong.
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	}
	if cue := personCue(text); cue != "" {
		var cfg map[string]any
		_ = json.Unmarshal(it.Config, &cfg)
		cfg["person_cue"] = cue
		it.Config = mustRaw(cfg)
	}
	return it
}

func responseItem(text string, points float64, flags []string, reds []string, week int) worksheets.ImportItem {
	text = strings.TrimSpace(text)
	if text == "" {
		return worksheets.ImportItem{Type: worksheets.TypeResponse, Points: points, Grading: worksheets.GradingAuto, ReviewFlags: flags, Config: json.RawMessage(`{}`)}
	}
	lang, size, grading := answerLanguage(text)
	cfg := map[string]any{
		"prompt":   richText(text),
		"language": lang,
		"size":     size,
	}
	if cue := personCue(text); cue != "" {
		cfg["person_cue"] = cue
	}
	if sec := timerSeconds(text); sec > 0 && size == "paragraph" {
		cfg["timer_seconds"] = sec
	}
	it := worksheets.ImportItem{
		Type: worksheets.TypeResponse, Points: points, Grading: grading,
		ReviewFlags: flags, Config: mustRaw(cfg),
	}
	joined := strings.TrimSpace(strings.Join(reds, " "))
	if joined != "" && week > 6 {
		if grading == worksheets.GradingAI || grading == worksheets.GradingTeacher {
			it.AnswerKey = mustRaw(map[string]any{"reference": joined})
		} else {
			it.AnswerKey = mustRaw(map[string]any{"accepted": []string{joined}})
		}
	}
	return it
}

func (b *sheetBuilder) openGroup(ln line) {
	img := docxImage{}
	if len(ln.images) > 0 {
		img = ln.images[0]
	} else if raw := pageImage(b.pages, b.code); raw != nil {
		img.data = raw
		img.descr = "Rendered page"
	}
	n := b.seq + 1
	// The crop is written to -out for the professor to upload; the library
	// row has no file until then, so the editor and the publish checklist
	// show it as missing instead of pointing at an object never uploaded.
	b.storeImage(img, fmt.Sprintf("picture-%d", n))
	facts := pictureFacts(img, ln.black())
	name := fmt.Sprintf("%s picture %d", b.code, n)
	b.addMedia(name, "image", "")
	id := b.nextID()
	b.groupID = id
	b.groupOpen = true
	b.items = append(b.items, worksheets.ImportItem{
		ClientID: id, Type: worksheets.TypeGroup, Grading: worksheets.GradingNone,
		ImageMediaName: name,
		ReviewFlags:    []string{"crop_check", "media_missing"},
		Config: mustRaw(map[string]any{
			"scoring": "sum", "layout": "sticky", "picture_facts": facts,
			"stimulus": map[string]any{"type": "doc", "content": []any{map[string]any{
				"type": "paragraph",
				"content": []any{map[string]any{
					"type": "media", "kind": "image", "alt": facts,
				}},
			}}},
		}),
	})
}

func (b *sheetBuilder) closeGroup() { b.groupOpen = false }

func (b *sheetBuilder) flushPassage() {
	b.inPassage = false
	if b.passageStored || b.passageName == "" || len(b.passageLines) == 0 {
		return
	}
	lines := make([]any, len(b.passageLines))
	for i, text := range b.passageLines {
		lines[i] = map[string]any{"label": strconv.Itoa(i + 1), "text": text, "tokens": strings.Fields(text)}
	}
	b.passages = append(b.passages, worksheets.ImportPassage{Name: b.passageName, Lines: mustRaw(lines)})
	b.passageStored = true
}

func (b *sheetBuilder) flushMatch() {
	if b.matchText == "" {
		return
	}
	text, pts, flags, pairs := b.matchText, b.matchPts, b.matchFlags, b.matchPairs
	b.matchText, b.matchFlags, b.matchPairs = "", nil, nil
	b.matchPts = 0
	if len(pairs) == 0 {
		b.add(finish(b.week, responseItem(text, pts, flags, nil, b.week), text))
		return
	}
	left := make([]any, len(pairs))
	right := make([]any, len(pairs))
	linked := map[string]string{}
	for j, pair := range pairs {
		lid, rid := fmt.Sprintf("l%d", j+1), fmt.Sprintf("r%d", j+1)
		left[j] = map[string]any{"id": lid, "content": richText(pair[0])}
		right[j] = map[string]any{"id": rid, "content": richText(pair[1])}
		linked[lid] = rid
	}
	it := worksheets.ImportItem{
		ClientID: b.nextID(), Type: worksheets.TypeMatch, Points: pts, Grading: worksheets.GradingAuto,
		ReviewFlags: flags,
		Config: mustRaw(map[string]any{
			"prompt":  richText(text),
			"shuffle": []any{"left", "right"},
			"columns": []any{
				column("left", "Letter", left),
				column("right", "Name", right),
			},
		}),
	}
	if b.week > 6 {
		it.AnswerKey = mustRaw(map[string]any{"pairs": linked})
	} else {
		it.ReviewFlags = addFlag(it.ReviewFlags, "needs_key")
	}
	b.add(finish(b.week, it, text))
}

func (b *sheetBuilder) storeImage(img docxImage, label string) string {
	file := fmt.Sprintf("worksheets/%s/%s.png", b.code, label)
	if len(img.data) > 0 {
		b.files[file] = img.data
	}
	return file
}

func (b *sheetBuilder) addMedia(name, kind, filePath string) {
	name = strings.Trim(strings.TrimSpace(name), `"'`)
	if name == "" {
		return
	}
	for _, m := range b.media {
		if m.Name == name {
			return
		}
	}
	b.media = append(b.media, worksheets.ImportMedia{Name: name, Kind: kind, FilePath: filePath})
}

func (b *sheetBuilder) noteMedia(text, itemType string) {
	if itemType == worksheets.TypeTask {
		return
	}
	for _, name := range mediaNames(text) {
		b.addMedia(name, mediaKind(text, name), "")
	}
}

func pictureFacts(img docxImage, nearby string) string {
	var b strings.Builder
	if s := strings.TrimSpace(img.descr); s != "" {
		b.WriteString(s)
		b.WriteString(". ")
	}
	if img.width > 0 {
		fmt.Fprintf(&b, "Cropped picture, %d×%d px. ", img.width, img.height)
	} else {
		b.WriteString("Embedded picture. ")
	}
	if s := strings.TrimSpace(nearby); s != "" {
		if len(s) > 160 {
			s = s[:160]
		}
		fmt.Fprintf(&b, "Nearby text: %s. ", s)
	}
	b.WriteString("Confirm who is shown, what they hold, which objects have arrows, and whether a negation circle is present.")
	return b.String()
}

func pageImage(pages map[string][]byte, code string) []byte {
	if pages == nil {
		return nil
	}
	for _, key := range []string{code + ".png", code + ".jpg", code + "-p1.png"} {
		if raw := pages[key]; len(raw) > 0 {
			return raw
		}
	}
	return nil
}

func pictureLine(text string) bool {
	low := strings.ToLower(text)
	return strings.Contains(low, "[picture]") || strings.Contains(low, "picture:")
}

func questionText(text string) bool {
	if strings.Contains(text, "?") || hasHebrew(text) {
		return true
	}
	_, _, ok := takePoints(text)
	return ok
}

func looksLikeItem(text string) bool {
	low := strings.ToLower(text)
	if rePoints.MatchString(text) || strings.HasPrefix(text, "=") {
		return true
	}
	for _, word := range []string{"watch", "listen", "speed-read", "speed read", "find the", "find a ", "fill in", "trace", "draw a line", "learn "} {
		if strings.Contains(low, word) {
			return true
		}
	}
	return braceOf(text) != "" || isMC(text)
}

func isTask(low string) bool {
	return strings.Contains(low, "watch") || strings.Contains(low, "listen") ||
		strings.Contains(low, "flashcard") || strings.Contains(low, "learn ") ||
		strings.Contains(low, "next lecture")
}

func headingStyle(style string) bool {
	return strings.Contains(strings.ToLower(style), "heading")
}

func takePoints(s string) (string, float64, bool) {
	ms := rePoints.FindAllStringSubmatch(s, -1)
	if len(ms) == 0 {
		return strings.TrimSpace(s), 0, false
	}
	n, _ := strconv.ParseFloat(ms[len(ms)-1][1], 64)
	cleaned := strings.Join(strings.Fields(rePoints.ReplaceAllString(s, " ")), " ")
	return cleaned, n, true
}

func answerLanguage(text string) (string, string, string) {
	low := strings.ToLower(text)
	switch {
	// "(Hebrew) ____" / "(English) ____": a sentence of the student's own.
	case strings.HasPrefix(low, "(english)"):
		return "en", "sentence", worksheets.GradingTeacher
	case strings.HasPrefix(low, "(hebrew)"):
		return "target", "sentence", worksheets.GradingTeacher
	case strings.Contains(low, "in english"), strings.Contains(low, "interpretation"),
		strings.Contains(low, "essay"), strings.Contains(low, "logos"):
		return "en", "paragraph", worksheets.GradingAI
	case strings.Contains(low, "retell"), strings.Contains(low, "composition"),
		strings.Contains(low, "write") && strings.Contains(low, "sentences"):
		return "target", "paragraph", worksheets.GradingAI
	case strings.Contains(low, "sound"), strings.Contains(low, "transliterat"):
		return "translit", "word", worksheets.GradingAuto
	case strings.Contains(low, "how many"), strings.Contains(low, "count"):
		return "number", "word", worksheets.GradingAuto
	default:
		if len(strings.Fields(text)) <= 6 {
			return "target", "word", worksheets.GradingAuto
		}
		return "target", "sentence", worksheets.GradingAutoThenAI
	}
}

func timerSeconds(text string) int {
	m := reMinutes.FindStringSubmatch(text)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	if n < 1 {
		return 0
	}
	return n * 60
}

func personCue(text string) string {
	m := reCue.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return m[1]
}

// braceSpan finds "{…}", or "}…{" as right-to-left text stores it, and
// returns the byte offsets of the opening and closing brace.
func braceSpan(text string) (int, int, bool) {
	open, close := strings.IndexByte(text, '{'), strings.IndexByte(text, '}')
	if open < 0 || close < 0 {
		return 0, 0, false
	}
	return min(open, close), max(open, close), true
}

func braceOf(text string) string {
	start, end, ok := braceSpan(text)
	if !ok {
		return ""
	}
	inner := text[start+1 : end]
	flat := stripMarks(inner)
	if strings.Contains(flat, "אמת") && strings.Contains(flat, "שקר") {
		return inner
	}
	low := strings.ToLower(inner)
	if strings.Contains(low, "emet") && strings.Contains(low, "sheker") {
		return inner
	}
	return ""
}

func isMC(text string) bool {
	if braceOf(text) != "" || !strings.Contains(text, "/") {
		return false
	}
	if !strings.Contains(text, "*") && !strings.Contains(text, "?") {
		return false
	}
	return len(splitOptions(afterPrompt(text))) >= 2
}

func afterPrompt(text string) string {
	if i := strings.Index(text, "?"); i >= 0 {
		return strings.TrimSpace(text[i+1:])
	}
	if i := strings.Index(text, "/"); i >= 0 {
		// include the option before the slash
		head := text[:i]
		if sp := strings.LastIndex(head, " "); sp >= 0 {
			return strings.TrimSpace(text[sp+1:])
		}
	}
	return text
}

func splitMC(text string) (string, string) {
	opts := afterPrompt(text)
	prompt := strings.TrimSpace(strings.TrimSuffix(text, opts))
	prompt = strings.TrimSpace(strings.TrimSuffix(prompt, "?"))
	if !strings.HasSuffix(strings.TrimSpace(text[:max(0, len(text)-len(opts))]), "?") && strings.Contains(text, "?") {
		prompt = strings.TrimSpace(text[:strings.Index(text, "?")+1])
		opts = strings.TrimSpace(text[len(prompt):])
	}
	if strings.Contains(text, "?") {
		prompt = strings.TrimSpace(text[:strings.Index(text, "?")+1])
		opts = strings.TrimSpace(text[len(prompt):])
	}
	if prompt == "" {
		prompt = "Choose one."
	}
	return prompt, opts
}

func splitOptions(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := regexp.MustCompile(`\s*[/\\]\s*`).Split(s, -1)
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func optionID(label string, i int) string {
	flat := stripMarks(label)
	switch {
	case strings.Contains(flat, "אמת"), strings.Contains(strings.ToLower(label), "emet"):
		return "emet"
	case strings.Contains(flat, "שקר"), strings.Contains(strings.ToLower(label), "sheker"):
		return "sheker"
	default:
		return fmt.Sprintf("o%d", i+1)
	}
}

func redMatches(label string, reds []string) bool {
	want := stripMarks(strings.TrimSpace(strings.ReplaceAll(label, "*", "")))
	for _, red := range reds {
		if stripMarks(red) == want {
			return true
		}
	}
	return false
}

type piece struct {
	speaker string
	text    string
	blank   bool
	answer  string
}

var (
	reSpeaker    = regexp.MustCompile(`^\(([^)]+)\)\s*(.*)$`)
	reColumnGap  = regexp.MustCompile(`\t+|\|`)
	reTrailBlank = regexp.MustCompile(`[_\s]+$`)
	reLeadBlank  = regexp.MustCompile(`^[_\s]+`)
)

// clozeSegment is a stretch of the line: black text, or one red answer.
type clozeSegment struct {
	text string
	red  bool
}

// clozeSegments joins the line's runs into black text and red answers. Word
// splits text into runs at arbitrary points ("(", "אֵלִיָּה", ")"), so
// nothing may be read from one run alone. A space between two red runs
// stays inside the answer, and underscores right next to an answer are its
// blank ("__answer__"), not a second one.
func clozeSegments(ln line) []clozeSegment {
	var segs []clozeSegment
	for _, r := range ln.runs {
		text := norm.NFC.String(r.text)
		if n := len(segs); n > 0 && segs[n-1].red == r.red {
			segs[n-1].text += text
			continue
		}
		segs = append(segs, clozeSegment{text: text, red: r.red})
	}
	var merged []clozeSegment
	for i := 0; i < len(segs); i++ {
		seg := segs[i]
		if n := len(merged); n > 0 && merged[n-1].red && !seg.red &&
			strings.TrimSpace(seg.text) == "" && i+1 < len(segs) && segs[i+1].red {
			merged[n-1].text += seg.text + segs[i+1].text
			i++
			continue
		}
		merged = append(merged, seg)
	}
	for i, seg := range merged {
		if !seg.red {
			continue
		}
		if i > 0 {
			merged[i-1].text = reTrailBlank.ReplaceAllString(merged[i-1].text, " ")
		}
		if i+1 < len(merged) && !merged[i+1].red {
			merged[i+1].text = reLeadBlank.ReplaceAllString(merged[i+1].text, " ")
		}
	}
	return merged
}

// clozePieces splits a line into text, speakers and blanks. Columns (a tab
// gap, or "|") start a new piece, and a column opening with "(name)" is that
// speaker's line: a dialogue's question and answer, side by side in the
// source, become two lines with their speakers. The answers are aligned with
// the blanks; an underscore blank with no red answer has "".
func clozePieces(ln line) ([]piece, []string) {
	var pieces []piece
	var answers []string
	speaker := ""
	addText := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if m := reSpeaker.FindStringSubmatch(s); m != nil && (hasHebrew(m[1]) || len(m[1]) < 40) {
			speaker = strings.TrimSpace(m[1])
			s = strings.TrimSpace(m[2])
		}
		for {
			i := strings.Index(s, "[[")
			j := strings.Index(s, "]]")
			u := strings.Index(s, "__")
			switch {
			case i >= 0 && j > i && (u < 0 || i <= u):
				if pre := strings.TrimSpace(s[:i]); pre != "" {
					pieces = append(pieces, piece{speaker: speaker, text: pre})
				}
				answers = append(answers, strings.TrimSpace(s[i+2:j]))
				pieces = append(pieces, piece{speaker: speaker, blank: true, answer: answers[len(answers)-1]})
				s = s[j+2:]
			case u >= 0:
				if pre := strings.TrimSpace(s[:u]); pre != "" {
					pieces = append(pieces, piece{speaker: speaker, text: pre})
				}
				k := u
				for k < len(s) && s[k] == '_' {
					k++
				}
				answers = append(answers, "")
				pieces = append(pieces, piece{speaker: speaker, blank: true})
				s = s[k:]
			default:
				if strings.TrimSpace(s) != "" {
					pieces = append(pieces, piece{speaker: speaker, text: strings.TrimSpace(s)})
				}
				return
			}
		}
	}
	for _, seg := range clozeSegments(ln) {
		if seg.red {
			ans := strings.TrimSpace(seg.text)
			answers = append(answers, ans)
			pieces = append(pieces, piece{speaker: speaker, blank: true, answer: ans})
			continue
		}
		for i, part := range reColumnGap.Split(seg.text, -1) {
			if i > 0 {
				speaker = ""
			}
			addText(part)
		}
	}
	if !slices.ContainsFunc(answers, func(a string) bool { return a != "" }) {
		return nil, nil
	}
	return pieces, answers
}

// clozeParas lays the pieces out as paragraphs: a new speaker starts a new
// paragraph headed by a speaker node. Neighbouring pieces are separated by a
// space, carried in the text next to them.
func clozeParas(pieces []piece) []any {
	var paras []any
	var cur []any
	var curSpeaker string
	flush := func() {
		if len(cur) == 0 {
			return
		}
		paras = append(paras, map[string]any{"type": "paragraph", "content": cur})
		cur = nil
	}
	lastText := func() map[string]any {
		if len(cur) == 0 {
			return nil
		}
		node, _ := cur[len(cur)-1].(map[string]any)
		if node["type"] != "text" {
			return nil
		}
		return node
	}
	blankN := 0
	for _, p := range pieces {
		if p.speaker != curSpeaker {
			flush()
			curSpeaker = p.speaker
			if p.speaker != "" {
				cur = append(cur, map[string]any{"type": "speaker", "name": p.speaker})
			}
		}
		started := len(cur) > 0 && !(len(cur) == 1 && p.speaker != "")
		if p.blank {
			blankN++
			if prev := lastText(); prev != nil {
				prev["text"] = prev["text"].(string) + " "
			}
			cur = append(cur, map[string]any{"type": "blank", "id": fmt.Sprintf("b%d", blankN), "width": "medium"})
			continue
		}
		nodes := textNodes(p.text)
		if len(nodes) == 0 {
			continue
		}
		if first := nodes[0].(map[string]any); started && !closesPhrase(first["text"].(string)) {
			first["text"] = " " + first["text"].(string)
		}
		cur = append(cur, nodes...)
	}
	flush()
	if len(paras) == 0 {
		paras = append(paras, map[string]any{"type": "paragraph", "content": []any{
			map[string]any{"type": "blank", "id": "b1", "width": "medium"},
		}})
	}
	return paras
}

// closesPhrase is true for text that attaches to what comes before it, such
// as the comma after a blank.
func closesPhrase(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return strings.ContainsRune(",.;:!?)]׃", r)
}

func column(id, label string, entries []any) map[string]any {
	if entries == nil {
		entries = []any{}
	}
	return map[string]any{
		"id": id,
		"label": map[string]any{"type": "doc", "content": []any{map[string]any{
			"type": "paragraph", "content": []any{map[string]any{"type": "text", "text": label, "lang": "en"}},
		}}},
		"entries": entries,
	}
}

func mediaNames(text string) []string {
	var out []string
	seen := map[string]struct{}{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	for _, m := range reQuoted.FindAllStringSubmatch(text, -1) {
		if m[1] != "" {
			add(m[1])
		} else {
			add(m[2])
		}
	}
	for _, m := range regexp.MustCompile(`(?i)\b(\d{2}[a-c]?\s+verb answers)\b`).FindAllStringSubmatch(text, -1) {
		add(m[1])
	}
	for _, m := range regexp.MustCompile(`(?i)\b((?:puppet )?story\s+\d{2}[a-c](?:\s+audio)?(?:\s+video)?)\b`).FindAllStringSubmatch(text, -1) {
		add(m[1])
	}
	for _, m := range regexp.MustCompile(`(?i)\b(chapter\s+\d{1,2}(?:\.\d+)?)\b`).FindAllStringSubmatch(text, -1) {
		add(m[1])
	}
	return out
}

func mediaKind(line, name string) string {
	low := strings.ToLower(line + " " + name)
	switch {
	case strings.Contains(low, "audio"), strings.Contains(low, "listen"), strings.Contains(low, "verb answers"):
		return "audio"
	case strings.Contains(low, "flashcard"), strings.Contains(low, "chapter"), strings.Contains(low, "deck"):
		return "flashcards"
	case strings.Contains(low, "reading"):
		return "reading"
	default:
		return "video"
	}
}

func taskVerb(text string, i int) string {
	low := strings.ToLower(text)
	if i == 0 && strings.Contains(low, "watch") {
		return "Watch"
	}
	if strings.Contains(low, "listen") {
		return "Listen to"
	}
	if strings.Contains(low, "learn") || strings.Contains(low, "flashcard") {
		return "Learn"
	}
	return "Open"
}

func shortLabel(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 80 {
		return text[:80]
	}
	return text
}

var reHebrewWord = regexp.MustCompile(`[\x{0590}-\x{05FF}\x{FB1D}-\x{FB4F}]+`)

// hebrewTokens is every Hebrew word in text. A word glued to punctuation or
// English ("Answers”:נִשְׁבַּע") keeps only its Hebrew.
func hebrewTokens(text string) []string {
	return reHebrewWord.FindAllString(text, -1)
}

// tokenIndex is the passage unit (whitespace token, counted across lines)
// holding word, or -1 when no token matches. Punctuation around a token is
// ignored, and a maqaf-joined token matches any of its parts.
func tokenIndex(lines []string, word string) int {
	want := bareToken(word)
	if want == "" {
		return -1
	}
	n := 0
	for _, line := range lines {
		for _, tok := range strings.Fields(line) {
			if bareToken(tok) == want {
				return n
			}
			for part := range strings.SplitSeq(tok, "\u05BE") {
				if bareToken(part) == want {
					return n
				}
			}
			n++
		}
	}
	return -1
}

func bareToken(s string) string {
	return stripMarks(strings.TrimFunc(s, func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSymbol(r)
	}))
}

func tableText(t *docTable) string {
	var parts []string
	for _, row := range t.rows {
		var cells []string
		for _, c := range row {
			cells = append(cells, firstNonEmpty(c.text, c.red))
		}
		parts = append(parts, strings.Join(cells, " | "))
	}
	return strings.Join(parts, "\n")
}

func richText(s string) map[string]any {
	nodes := textNodes(s)
	if len(nodes) == 0 {
		nodes = []any{map[string]any{"type": "text", "text": " ", "lang": "en"}}
	}
	return map[string]any{"type": "doc", "content": []any{map[string]any{"type": "paragraph", "content": nodes}}}
}

func textNodes(s string) []any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var out []any
	var cur strings.Builder
	lang := ""
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		if lang == "" {
			lang = "en"
		}
		out = append(out, map[string]any{"type": "text", "text": cur.String(), "lang": lang})
		cur.Reset()
	}
	for _, r := range s {
		next := scriptOf(r)
		if next == "" {
			if lang == "" {
				lang = peekScript(s[len(cur.String()):])
			}
			cur.WriteRune(r)
			continue
		}
		if lang != "" && next != lang {
			flush()
		}
		lang = next
		cur.WriteRune(r)
	}
	flush()
	return out
}

func scriptOf(r rune) string {
	switch {
	case isHebrew(r):
		return "target"
	case unicode.IsLetter(r):
		return "en"
	default:
		return ""
	}
}

func peekScript(s string) string {
	for _, r := range s {
		if sc := scriptOf(r); sc != "" {
			return sc
		}
	}
	return "en"
}

func isHebrew(r rune) bool {
	return (r >= 0x0590 && r <= 0x05FF) || (r >= 0xFB1D && r <= 0xFB4F)
}

func hasHebrew(s string) bool {
	for _, r := range s {
		if isHebrew(r) {
			return true
		}
	}
	return false
}

func stripMarks(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 0x0591 && r <= 0x05C7 {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func addFlag(flags []string, flag string) []string {
	for _, f := range flags {
		if f == flag {
			return flags
		}
	}
	return append(flags, flag)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func mustRaw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

type typoFix struct {
	from, to string
	codes    []string
}

func typoTable() []typoFix {
	return []typoFix{
		{from: "01 Pictures", to: "01b Pictures", codes: []string{"7.2"}},
		{from: "Chapter 7.3", to: "Chapter 07.3", codes: []string{"7.3"}},
		{from: "126–120", to: "126–130"},
		{from: "126-120", to: "126-130"},
		{from: "11c Verb Answers", to: "11a Verb Answers"},
		{from: "156–260", to: "256–260"},
		{from: "156-260", to: "256-260"},
		{from: "§12.2", to: "§19.2", codes: []string{"19.2"}},
		{from: "Chapter 21.3", to: "Chapter 22.3", codes: []string{"22.3"}},
		{from: "Elipsis", to: "Ellipsis"},
		{from: "repayed", to: "repaid"},
		{from: "onself", to: "oneself"},
		{from: "a a vowel letter", to: "a vowel letter"},
		{from: `Puppet Story 08a"`, to: "Puppet Story 08a"},
		{from: `Listen "08 Student Movie`, to: `Watch "08 Student Movie"`},
	}
}

func applyTyposToLine(code string, ln line) (line, bool) {
	changed := false
	runs := append([]run(nil), ln.runs...)
	for i, r := range runs {
		if r.red {
			continue
		}
		next, ok := applyTypos(code, r.text)
		if ok {
			runs[i].text = next
			changed = true
		}
	}
	ln.runs = runs
	return ln, changed
}

// stripPointRuns removes "(1 pt)" from the line's black text. Word often
// splits it across runs ("(", "1 pt", ")"), so matches are found in the
// joined text and cut from every run they touch.
func stripPointRuns(ln line) line {
	var joined strings.Builder
	starts := make([]int, len(ln.runs))
	for i, r := range ln.runs {
		starts[i] = joined.Len()
		joined.WriteString(r.text)
	}
	matches := rePoints.FindAllStringIndex(joined.String(), -1)
	runs := append([]run(nil), ln.runs...)
	for i := range runs {
		if runs[i].red {
			continue
		}
		start, end := starts[i], starts[i]+len(runs[i].text)
		var kept strings.Builder
		pos := start
		for _, m := range matches {
			lo, hi := max(m[0], start), min(m[1], end)
			if lo >= hi {
				continue
			}
			kept.WriteString(ln.runs[i].text[pos-start : lo-start])
			kept.WriteByte(' ')
			pos = hi
		}
		kept.WriteString(ln.runs[i].text[pos-start:])
		runs[i].text = kept.String()
	}
	ln.runs = runs
	return ln
}

func applyTypos(code, text string) (string, bool) {
	changed := false
	for _, fix := range typoTable() {
		if len(fix.codes) > 0 && !contains(fix.codes, code) {
			continue
		}
		if strings.Contains(text, fix.from) {
			text = strings.ReplaceAll(text, fix.from, fix.to)
			changed = true
		}
	}
	return text, changed
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

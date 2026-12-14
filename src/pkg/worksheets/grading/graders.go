package grading

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// Grading modes, as stored on worksheet_items.grading.
const (
	ModeAuto       = "auto"
	ModeAutoThenAI = "auto_then_ai"
	ModeAI         = "ai"
	ModeTeacher    = "teacher"
	ModeCompletion = "completion"
	ModeNone       = "none"
)

// Verdict is the outcome of auto-grading one item.
type Verdict string

const (
	VerdictCorrect      Verdict = "correct"
	VerdictPartial      Verdict = "partial"
	VerdictIncorrect    Verdict = "incorrect"
	VerdictNeedsAI      Verdict = "needs_ai"      // exact match failed; send to the AI tier
	VerdictNeedsTeacher Verdict = "needs_teacher" // teacher-graded item
	VerdictComplete     Verdict = "complete"      // completion item, done
	VerdictIncomplete   Verdict = "incomplete"    // completion item, not done
	VerdictUnanswered   Verdict = "unanswered"
	VerdictUngraded     Verdict = "ungraded" // instructions and grading "none"
)

// Pending reports verdicts that still need the AI tier or the teacher.
func (v Verdict) Pending() bool { return v == VerdictNeedsAI || v == VerdictNeedsTeacher }

// Item is what the grader needs to know about one worksheet item.
type Item struct {
	Type        string          `json:"type"`
	Points      float64         `json:"points"`
	Grading     string          `json:"grading"`
	Language    string          `json:"language"`     // the worksheet's target language
	GradedMarks []string        `json:"graded_marks"` // already resolved; see EffectiveGradedMarks
	Config      json.RawMessage `json:"config"`
	Key         json.RawMessage `json:"answer_key"`
}

// PartResult is the outcome for one blank, cell, pair, set slot or target.
type PartResult struct {
	Key           string   `json:"key"`
	Correct       bool     `json:"correct"`
	FinalFormSlip bool     `json:"final_form_slip,omitempty"`
	MarkSlips     []string `json:"mark_slips,omitempty"`
	BadFormat     bool     `json:"bad_format,omitempty"` // failed the cell's input pattern
}

// Result is the auto-grader's verdict and points for one item. Points is
// what the student earns now; pending verdicts earn 0 until resolved.
type Result struct {
	Verdict   Verdict      `json:"verdict"`
	Points    float64      `json:"points"`
	MaxPoints float64      `json:"max_points"`
	Parts     []PartResult `json:"parts"`
	// Reason explains a verdict the parts don't: "too_many_selections",
	// "not_a_number".
	Reason string `json:"reason,omitempty"`
}

// Grade auto-grades one item against a student's raw response JSON. An empty
// or null response counts as unanswered.
func Grade(item Item, response json.RawMessage) (Result, error) {
	res := Result{MaxPoints: item.Points, Parts: []PartResult{}}
	switch item.Type {
	case "instruction", "section":
		res.Verdict = VerdictUngraded
		return res, nil
	case "task":
		return gradeTask(item, response, res)
	case "duration":
		return gradeDuration(item, response, res)
	case "print":
		return gradePrint(item, response, res)
	case "group":
		return res, fmt.Errorf("grading: grade a group's children, then call GradeGroup")
	}
	if item.Grading == ModeNone {
		res.Verdict = VerdictUngraded
		return res, nil
	}
	switch item.Type {
	case "response":
		return gradeResponse(item, response, res)
	case "cloze":
		return gradeCloze(item, response, res)
	case "choice":
		return gradeChoice(item, response, res)
	case "match":
		return gradeMatch(item, response, res)
	case "grid":
		return gradeGrid(item, response, res)
	case "select":
		return gradeSelect(item, response, res)
	}
	return res, fmt.Errorf("grading: unknown item type %q", item.Type)
}

// decode reads raw JSON into v, treating empty input and null as zero values.
func decode(raw json.RawMessage, v any) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return json.Unmarshal(raw, v)
}

func decodeAll(item Item, response json.RawMessage, cfg, key, resp any) error {
	if err := decode(item.Config, cfg); err != nil {
		return fmt.Errorf("grading: %s config: %w", item.Type, err)
	}
	if err := decode(item.Key, key); err != nil {
		return fmt.Errorf("grading: %s answer_key: %w", item.Type, err)
	}
	if err := decode(response, resp); err != nil {
		return fmt.Errorf("grading: %s response: %w", item.Type, err)
	}
	return nil
}

// answerLanguage resolves a config language ("target" or empty means the
// worksheet's language).
func answerLanguage(item Item, configured string) string {
	return AnswerLanguage(item.Language, configured)
}

// AnswerLanguage is the language an answer is written in: the configured
// language, where empty or "target" means the worksheet's language. Every
// grading path (auto, AI, try-an-answer, promotion) resolves it here.
func AnswerLanguage(worksheetLang, configured string) string {
	if configured == "" || configured == languageTargetName {
		return worksheetLang
	}
	return configured
}

// scored fills Verdict and Points from a 0..1 fraction of auto-graded credit.
func scored(res Result, fraction float64) Result {
	res.Points = roundPoints(res.MaxPoints * fraction)
	switch {
	case fraction >= 1:
		res.Verdict = VerdictCorrect
	case fraction <= 0:
		res.Verdict = VerdictIncorrect
	default:
		res.Verdict = VerdictPartial
	}
	return res
}

// applyMode turns an exact-match outcome into the item's verdict under its
// grading mode. Exact matches are always accepted; misses go to the AI tier
// or the teacher depending on the mode.
func applyMode(item Item, res Result, fraction float64) Result {
	switch item.Grading {
	case ModeCompletion:
		res.Points = res.MaxPoints
		res.Verdict = VerdictComplete
		return res
	case ModeTeacher:
		res.Points = 0
		res.Verdict = VerdictNeedsTeacher
		return res
	case ModeAutoThenAI, ModeAI:
		if fraction >= 1 {
			return scored(res, 1)
		}
		res.Points = 0
		res.Verdict = VerdictNeedsAI
		return res
	default:
		return scored(res, fraction)
	}
}

// ---- response ----

type responseConfig struct {
	Language    string `json:"language"`
	AnswerShape string `json:"answer_shape"`
}

type responseKey struct {
	Accepted []string     `json:"accepted"`
	Aliases  []string     `json:"aliases"`
	Range    *NumberRange `json:"range"`
	Targets  [][]string   `json:"targets"` // set answers: each target lists its alternatives
	Need     int          `json:"need"`
	Credit   string       `json:"credit"`
}

type responseValue struct {
	Text  string   `json:"text"`
	Items []string `json:"items"`
}

func gradeResponse(item Item, raw json.RawMessage, res Result) (Result, error) {
	var cfg responseConfig
	var key responseKey
	var resp responseValue
	if err := decodeAll(item, raw, &cfg, &key, &resp); err != nil {
		return res, err
	}
	lang := answerLanguage(item, cfg.Language)
	if cfg.AnswerShape == "set" {
		answers := nonEmpty(resp.Items)
		if len(answers) == 0 {
			res.Verdict = VerdictUnanswered
			return res, nil
		}
		matched, targetOf := MatchSet(lang, answers, key.Targets, item.GradedMarks)
		for i := range answers {
			res.Parts = append(res.Parts, PartResult{Key: fmt.Sprintf("item:%d", i), Correct: targetOf[i] >= 0})
		}
		fraction := SetRule{Need: key.Need, Credit: key.Credit}.fraction(matched, len(key.Targets))
		return applyMode(item, res, fraction), nil
	}
	if strings.TrimSpace(resp.Text) == "" {
		res.Verdict = VerdictUnanswered
		return res, nil
	}
	if item.Grading == ModeTeacher || item.Grading == ModeCompletion {
		return applyMode(item, res, 0), nil
	}
	part := PartResult{Key: ""}
	if lang == LanguageNumber {
		var correct, parsed bool
		switch {
		case key.Range != nil:
			correct, parsed = MatchNumber(resp.Text, *key.Range)
		default:
			for _, a := range key.Accepted {
				if v, ok := ParseNumber(a); ok {
					c, p := MatchNumber(resp.Text, NumberRange{Min: v, Max: v})
					correct, parsed = correct || c, p
				}
			}
			if len(key.Accepted) == 0 {
				_, parsed = ParseNumber(resp.Text)
			}
		}
		if !parsed {
			res.Reason = "not_a_number"
		}
		part.Correct = correct
	} else {
		m := MatchText(lang, resp.Text, append(slices.Clone(key.Accepted), key.Aliases...), item.GradedMarks)
		part.Correct = m.Correct
		part.FinalFormSlip = m.FinalFormSlip
		part.MarkSlips = m.MarkSlips
	}
	res.Parts = append(res.Parts, part)
	if part.Correct {
		return applyMode(item, res, 1), nil
	}
	return applyMode(item, res, 0), nil
}

// ---- cloze ----

type blankKey struct {
	Accepted []string `json:"accepted"`
}

type clozeKey struct {
	Blanks map[string]blankKey `json:"blanks"`
	Credit string              `json:"credit"`
}

type clozeConfig struct {
	Language string `json:"language"`
}

type clozeValue struct {
	Blanks map[string]string `json:"blanks"`
}

func gradeCloze(item Item, raw json.RawMessage, res Result) (Result, error) {
	var cfg clozeConfig
	var key clozeKey
	var resp clozeValue
	if err := decodeAll(item, raw, &cfg, &key, &resp); err != nil {
		return res, err
	}
	lang := answerLanguage(item, cfg.Language)
	if !anyFilled(resp.Blanks) {
		res.Verdict = VerdictUnanswered
		return res, nil
	}
	ids := sortedKeys(key.Blanks)
	right := 0
	for _, id := range ids {
		m := MatchPart(lang, resp.Blanks[id], key.Blanks[id].Accepted, item.GradedMarks)
		res.Parts = append(res.Parts, PartResult{Key: id, Correct: m.Correct, FinalFormSlip: m.FinalFormSlip, MarkSlips: m.MarkSlips})
		if m.Correct {
			right++
		}
	}
	return applyMode(item, res, SetRule{Credit: key.Credit}.fraction(right, len(ids))), nil
}

// ---- choice ----

type choiceConfig struct {
	Multi bool `json:"multi"`
}

type choiceKey struct {
	Correct []string `json:"correct"`
	Credit  string   `json:"credit"`
}

type choiceValue struct {
	Selected []string `json:"selected"`
}

// gradeChoice scores single choice as right or wrong. Multi-select earns
// (right picks - wrong picks) / correct options, floored at zero, unless the
// key asks for all-or-nothing.
func gradeChoice(item Item, raw json.RawMessage, res Result) (Result, error) {
	var cfg choiceConfig
	var key choiceKey
	var resp choiceValue
	if err := decodeAll(item, raw, &cfg, &key, &resp); err != nil {
		return res, err
	}
	picked := dedupe(resp.Selected)
	if len(picked) == 0 {
		res.Verdict = VerdictUnanswered
		return res, nil
	}
	hits, wrong := 0, 0
	for _, s := range picked {
		ok := slices.Contains(key.Correct, s)
		res.Parts = append(res.Parts, PartResult{Key: s, Correct: ok})
		if ok {
			hits++
		} else {
			wrong++
		}
	}
	var fraction float64
	switch {
	case !cfg.Multi:
		if len(picked) == 1 && hits == 1 {
			fraction = 1
		}
	case key.Credit == CreditAllOrNothing:
		if wrong == 0 && hits == len(key.Correct) {
			fraction = 1
		}
	case len(key.Correct) > 0:
		fraction = max(0, float64(hits-wrong)/float64(len(key.Correct)))
	}
	return applyMode(item, res, fraction), nil
}

// ---- match ----

type matchKey struct {
	Pairs  map[string]string `json:"pairs"`
	Credit string            `json:"credit"`
}

type matchValue struct {
	Pairs map[string]string `json:"pairs"`
}

func gradeMatch(item Item, raw json.RawMessage, res Result) (Result, error) {
	var key matchKey
	var resp matchValue
	if err := decodeAll(item, raw, &struct{}{}, &key, &resp); err != nil {
		return res, err
	}
	if !anyFilled(resp.Pairs) {
		res.Verdict = VerdictUnanswered
		return res, nil
	}
	right := 0
	for _, from := range sortedKeys(key.Pairs) {
		ok := resp.Pairs[from] == key.Pairs[from]
		res.Parts = append(res.Parts, PartResult{Key: from, Correct: ok})
		if ok {
			right++
		}
	}
	return applyMode(item, res, SetRule{Credit: key.Credit}.fraction(right, len(key.Pairs))), nil
}

// ---- grid ----

type gridCellConfig struct {
	Language string `json:"language"`
	Pattern  string `json:"pattern"`
	Input    string `json:"input"` // "text" (default) or "dropdown"
}

type gridConfig struct {
	Language string                    `json:"language"`
	Cells    map[string]gridCellConfig `json:"cells"`
}

type gridKey struct {
	Cells  map[string]blankKey `json:"cells"`
	Credit string              `json:"credit"`
}

type gridValue struct {
	Cells map[string]string `json:"cells"`
}

func gradeGrid(item Item, raw json.RawMessage, res Result) (Result, error) {
	var cfg gridConfig
	var key gridKey
	var resp gridValue
	if err := decodeAll(item, raw, &cfg, &key, &resp); err != nil {
		return res, err
	}
	if !anyFilled(resp.Cells) {
		res.Verdict = VerdictUnanswered
		return res, nil
	}
	right := 0
	for _, id := range sortedKeys(key.Cells) {
		cell := cfg.Cells[id]
		lang := answerLanguage(item, cell.Language)
		if cell.Language == "" {
			lang = answerLanguage(item, cfg.Language)
		}
		value := resp.Cells[id]
		part := PartResult{Key: id}
		switch {
		case cell.Input == "dropdown":
			// Dropdown answers are option ids, compared exactly: on a sheet
			// that grades no vowels, every vowel option would otherwise
			// normalize to the same text.
			part.Correct = MatchOption(value, key.Cells[id].Accepted)
		case value != "" && !MatchesPattern(cell.Pattern, Normalize(lang, value, nil)):
			// The pattern checks the normalized value, so "3 + 2" passes a "3+2" pattern.
			part.BadFormat = true
		default:
			m := MatchPart(lang, value, key.Cells[id].Accepted, item.GradedMarks)
			part.Correct, part.FinalFormSlip, part.MarkSlips = m.Correct, m.FinalFormSlip, m.MarkSlips
		}
		res.Parts = append(res.Parts, part)
		if part.Correct {
			right++
		}
	}
	return applyMode(item, res, SetRule{Credit: key.Credit}.fraction(right, len(key.Cells))), nil
}

// ---- select ----

type selectConfig struct {
	MaxSelections int `json:"max_selections"`
}

// SelectTarget is one thing to find: a word, phrase or line given as passage
// unit positions, under a label ("" when the item has no labels).
type SelectTarget struct {
	Label string `json:"label"`
	Units []int  `json:"units"`
}

type selectKey struct {
	Targets []SelectTarget `json:"targets"`
	Need    int            `json:"need"`
	Credit  string         `json:"credit"`
}

type selection struct {
	Label string `json:"label"`
	Unit  int    `json:"unit"`
}

type selectValue struct {
	Selections []selection `json:"selections"`
}

// gradeSelect counts a target as found when every one of its units is
// selected under its label. Selecting more units than max_selections scores
// zero, so selecting everything never pays.
func gradeSelect(item Item, raw json.RawMessage, res Result) (Result, error) {
	var cfg selectConfig
	var key selectKey
	var resp selectValue
	if err := decodeAll(item, raw, &cfg, &key, &resp); err != nil {
		return res, err
	}
	chosen := map[string]map[int]bool{}
	count := 0
	for _, s := range resp.Selections {
		if chosen[s.Label] == nil {
			chosen[s.Label] = map[int]bool{}
		}
		if !chosen[s.Label][s.Unit] {
			chosen[s.Label][s.Unit] = true
			count++
		}
	}
	if count == 0 {
		res.Verdict = VerdictUnanswered
		return res, nil
	}
	if cfg.MaxSelections > 0 && count > cfg.MaxSelections {
		res.Reason = "too_many_selections"
		return applyMode(item, res, 0), nil
	}
	found := 0
	for i, t := range key.Targets {
		ok := len(t.Units) > 0
		for _, u := range t.Units {
			if !chosen[t.Label][u] {
				ok = false
				break
			}
		}
		res.Parts = append(res.Parts, PartResult{Key: fmt.Sprintf("target:%d", i), Correct: ok})
		if ok {
			found++
		}
	}
	return applyMode(item, res, SetRule{Need: key.Need, Credit: key.Credit}.fraction(found, len(key.Targets))), nil
}

// ---- completion types ----

type taskConfig struct {
	Boxes int `json:"boxes"`
}

type taskValue struct {
	Checked []bool `json:"checked"`
}

// gradeTask needs every box ticked for the point.
func gradeTask(item Item, raw json.RawMessage, res Result) (Result, error) {
	var cfg taskConfig
	var resp taskValue
	if err := decodeAll(item, raw, &cfg, &struct{}{}, &resp); err != nil {
		return res, err
	}
	boxes := max(cfg.Boxes, 1)
	ticked := 0
	for _, c := range resp.Checked {
		if c {
			ticked++
		}
	}
	if ticked >= boxes {
		res.Verdict, res.Points = VerdictComplete, res.MaxPoints
	} else {
		res.Verdict = VerdictIncomplete
	}
	return res, nil
}

type durationValue struct {
	Minutes *int `json:"minutes"`
	Seconds *int `json:"seconds"`
}

// gradeDuration accepts any real time: whole minutes and seconds, seconds
// under 60, more than zero in total.
func gradeDuration(item Item, raw json.RawMessage, res Result) (Result, error) {
	var resp durationValue
	if err := decodeAll(item, raw, &struct{}{}, &struct{}{}, &resp); err != nil {
		return res, err
	}
	if resp.Minutes == nil && resp.Seconds == nil {
		res.Verdict = VerdictIncomplete
		return res, nil
	}
	m, s := 0, 0
	if resp.Minutes != nil {
		m = *resp.Minutes
	}
	if resp.Seconds != nil {
		s = *resp.Seconds
	}
	if m >= 0 && s >= 0 && s < 60 && m*60+s > 0 {
		res.Verdict, res.Points = VerdictComplete, res.MaxPoints
	} else {
		res.Verdict = VerdictIncomplete
	}
	return res, nil
}

type printValue struct {
	Done bool `json:"done"`
}

func gradePrint(item Item, raw json.RawMessage, res Result) (Result, error) {
	var resp printValue
	if err := decodeAll(item, raw, &struct{}{}, &struct{}{}, &resp); err != nil {
		return res, err
	}
	if resp.Done {
		res.Verdict, res.Points = VerdictComplete, res.MaxPoints
	} else {
		res.Verdict = VerdictIncomplete
	}
	return res, nil
}

// ---- group ----

// Group scoring rules.
const (
	GroupSum          = "sum"
	GroupBestK        = "best_k"
	GroupAllOrNothing = "all_or_nothing"
)

// GradeGroup combines child results.
//   - sum: the children's points added up; points is ignored.
//   - best_k: points × (credit earned across children ÷ k), capped at points.
//     Each child contributes its share of its own max (1 for a fully right
//     child). The 28.1 poetry hunt is best_k with k = 7 over nine features.
//   - all_or_nothing: the children's total if every child is fully right,
//     otherwise 0.
//
// If any child is still pending, the group is pending and earns 0 for now.
func GradeGroup(scoring string, k int, points float64, children []Result) Result {
	res := Result{Parts: []PartResult{}}
	var total, max_ float64
	credit := 0.0
	allRight := true
	pendingAI, pendingTeacher := false, false
	for i, c := range children {
		if c.Verdict == VerdictUngraded {
			continue
		}
		pendingAI = pendingAI || c.Verdict == VerdictNeedsAI
		pendingTeacher = pendingTeacher || c.Verdict == VerdictNeedsTeacher
		total += c.Points
		max_ += c.MaxPoints
		share := 0.0
		switch {
		case c.MaxPoints > 0:
			share = c.Points / c.MaxPoints
		case c.Verdict == VerdictCorrect || c.Verdict == VerdictComplete:
			share = 1
		}
		credit += share
		right := share >= 1
		allRight = allRight && right
		res.Parts = append(res.Parts, PartResult{Key: fmt.Sprintf("child:%d", i), Correct: right})
	}
	switch {
	case pendingTeacher:
		res.Verdict = VerdictNeedsTeacher
	case pendingAI:
		res.Verdict = VerdictNeedsAI
	}
	switch scoring {
	case GroupBestK:
		res.MaxPoints = points
	default:
		res.MaxPoints = max_
	}
	if res.Verdict.Pending() {
		res.Points = 0
		return res
	}
	var fraction float64
	switch scoring {
	case GroupBestK:
		if k <= 0 {
			k = len(children)
		}
		if k > 0 {
			fraction = min(1, credit/float64(k))
		}
	case GroupAllOrNothing:
		if allRight && len(res.Parts) > 0 {
			fraction = 1
		}
	default:
		if max_ > 0 {
			fraction = total / max_
		} else if allRight && len(res.Parts) > 0 {
			fraction = 1
		}
	}
	return scored(res, fraction)
}

// ---- helpers ----

func anyFilled(m map[string]string) bool {
	for _, v := range m {
		if v != "" {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func dedupe(xs []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, x := range xs {
		if x != "" && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

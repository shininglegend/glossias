package worksheets

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// QuickDraft is one pasted line turned into an item the professor can confirm.
type QuickDraft struct {
	Type      string          `json:"type"`
	Points    float64         `json:"points"`
	Grading   string          `json:"grading"`
	Config    json.RawMessage `json:"config"`
	AnswerKey json.RawMessage `json:"answerKey,omitempty"`
	Summary   string          `json:"summary"`
	MediaName string          `json:"mediaName,omitempty"`
	MediaKind string          `json:"mediaKind,omitempty"`
}

// ParseQuickEntry turns pasted lines into items. A blank line followed by
// lines that are not themselves items is an answer block, one answer per
// keyed line, top to bottom. Nothing is stored.
func ParseQuickEntry(text string) ([]QuickDraft, error) {
	itemLines, answers := splitEntry(cleanPaste(text))
	if len(itemLines) == 0 {
		return nil, fmt.Errorf("%w: paste at least one line", ErrInvalid)
	}
	drafts := make([]QuickDraft, 0, len(itemLines))
	for _, line := range itemLines {
		draft, err := parseLine(line)
		if err != nil {
			return nil, err
		}
		drafts = append(drafts, draft)
	}
	applyAnswers(drafts, answers)
	for i := range drafts {
		if err := ValidateItem(Item{
			Type: drafts[i].Type, Config: drafts[i].Config, AnswerKey: drafts[i].AnswerKey,
			Points: drafts[i].Points, Grading: drafts[i].Grading,
		}); err != nil {
			return nil, fmt.Errorf("%w: line %d: %v", ErrInvalid, i+1, err)
		}
	}
	return drafts, nil
}

func splitEntry(text string) (items, answers []string) {
	var block []string
	var blocks [][]string
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			if len(block) > 0 {
				blocks = append(blocks, block)
				block = nil
			}
			continue
		}
		block = append(block, line)
	}
	if len(block) > 0 {
		blocks = append(blocks, block)
	}
	if len(blocks) == 0 {
		return nil, nil
	}
	items = append(items, blocks[0]...)
	for _, next := range blocks[1:] {
		if looksLikeItem(next[0]) {
			items = append(items, next...)
			continue
		}
		answers = append(answers, next...)
	}
	return items, answers
}

func looksLikeItem(line string) bool {
	low := strings.ToLower(line)
	if strings.HasPrefix(line, "=") || strings.Contains(line, "[[") || braceOf(line) != "" {
		return true
	}
	if strings.Contains(low, "speed-read") || strings.Contains(low, "speed read") {
		return true
	}
	if strings.Contains(low, "watch") || strings.Contains(low, "listen") || strings.Contains(line, "[]") {
		return true
	}
	if rePoints.MatchString(line) || (strings.Contains(line, "*") && strings.Contains(line, "/")) {
		return true
	}
	return false
}

func parseLine(line string) (QuickDraft, error) {
	text, points, explicit := takePoints(line)
	low := strings.ToLower(text)
	switch {
	case strings.HasPrefix(text, "="):
		body := strings.TrimSpace(strings.TrimPrefix(text, "="))
		return draftInstruction(body), nil
	case strings.Contains(text, "[["):
		return draftCloze(text, pointsOr(points, explicit, 1))
	case braceOf(text) != "":
		return draftBrace(text, pointsOr(points, explicit, 1))
	case strings.Contains(text, "*") && strings.Contains(text, "/"):
		return draftChoice(text, pointsOr(points, explicit, 1))
	case strings.Contains(low, "speed-read") || strings.Contains(low, "speed read") ||
		(strings.Contains(text, "__") && strings.Contains(low, "min")):
		return draftDuration(text, pointsOr(points, explicit, 1)), nil
	case strings.Contains(low, "watch") || strings.Contains(low, "listen") || strings.Contains(text, "[]"):
		return draftTask(text, pointsOr(points, explicit, 1)), nil
	default:
		return draftResponse(text, pointsOr(points, explicit, 1), nil), nil
	}
}

func pointsOr(points float64, explicit bool, fallback float64) float64 {
	if explicit {
		return points
	}
	return fallback
}

func applyAnswers(drafts []QuickDraft, answers []string) {
	n := 0
	for i := range drafts {
		if n >= len(answers) {
			return
		}
		if drafts[i].AnswerKey != nil || !acceptsPastedAnswer(drafts[i].Type) {
			continue
		}
		answer := strings.TrimSpace(answers[n])
		n++
		if answer == "" {
			continue
		}
		switch drafts[i].Type {
		case TypeResponse:
			drafts[i].AnswerKey = mustJSON(map[string]any{"accepted": []string{answer}})
		case TypeChoice:
			if id := matchOption(drafts[i].Config, answer); id != "" {
				drafts[i].AnswerKey = mustJSON(map[string]any{"correct": []string{id}})
			}
		case TypeCloze:
			drafts[i].AnswerKey = mustJSON(map[string]any{
				"credit": "all_or_nothing",
				"blanks": map[string]any{"b1": map[string]any{"accepted": []string{answer}}},
			})
		}
	}
}

func acceptsPastedAnswer(itemType string) bool {
	return itemType == TypeResponse || itemType == TypeChoice || itemType == TypeCloze
}

func draftInstruction(text string) QuickDraft {
	if text == "" {
		text = "Instructions."
	}
	return QuickDraft{
		Type: TypeInstruction, Grading: GradingNone, Summary: text,
		Config: mustJSON(map[string]any{"prompt": richDoc(text)}),
	}
}

func draftResponse(text string, points float64, accepted []string) QuickDraft {
	lang, size, grading := responseShape(text)
	item := QuickDraft{
		Type: TypeResponse, Points: points, Grading: grading, Summary: text,
		Config: mustJSON(map[string]any{"prompt": richDoc(text), "language": lang, "size": size}),
	}
	if len(accepted) > 0 {
		item.AnswerKey = mustJSON(map[string]any{"accepted": accepted})
	}
	return item
}

func draftCloze(text string, points float64) (QuickDraft, error) {
	parts := strings.Split(text, "|")
	var paras []any
	blanks := map[string]any{}
	n := 0
	for _, part := range parts {
		part = strings.TrimSpace(part)
		var nodes []any
		speaker, rest := speakerOf(part)
		if speaker != "" {
			nodes = append(nodes, map[string]any{"type": "speaker", "name": speaker})
			part = rest
		}
		for {
			start := strings.Index(part, "[[")
			end := strings.Index(part, "]]")
			if start < 0 || end < start {
				if strings.TrimSpace(part) != "" {
					nodes = append(nodes, textNodes(strings.TrimSpace(part))...)
				}
				break
			}
			if pre := strings.TrimSpace(part[:start]); pre != "" {
				nodes = append(nodes, textNodes(pre)...)
			}
			n++
			id := fmt.Sprintf("b%d", n)
			answer := strings.TrimSpace(part[start+2 : end])
			if answer == "" {
				return QuickDraft{}, fmt.Errorf("%w: a blank needs an answer", ErrInvalid)
			}
			blanks[id] = map[string]any{"accepted": []string{answer}}
			nodes = append(nodes, map[string]any{"type": "blank", "id": id, "width": "medium"})
			part = part[end+2:]
		}
		if len(nodes) > 0 {
			paras = append(paras, map[string]any{"type": "paragraph", "content": nodes})
		}
	}
	if len(blanks) == 0 {
		return QuickDraft{}, fmt.Errorf("%w: fill-in-the-blank lines use [[answer]]", ErrInvalid)
	}
	return QuickDraft{
		Type: TypeCloze, Points: points, Grading: GradingAuto, Summary: text,
		Config:    mustJSON(map[string]any{"prompt": map[string]any{"type": "doc", "content": paras}}),
		AnswerKey: mustJSON(map[string]any{"credit": "all_or_nothing", "blanks": blanks}),
	}, nil
}

func draftBrace(text string, points float64) (QuickDraft, error) {
	inner := braceOf(text)
	statement := strings.TrimSpace(strings.Replace(text, "{"+inner+"}", "", 1))
	if statement == "" {
		statement = "True or false."
	}
	options, correct := choiceOptions(splitChoice(inner))
	if len(options) < 2 {
		return draftResponse(text, points, nil), nil
	}
	item := QuickDraft{
		Type: TypeChoice, Points: points, Grading: GradingAuto, Summary: statement,
		Config: mustJSON(map[string]any{
			"prompt": richDoc(statement), "multi": false, "layout": "toggle", "shuffle": false,
			"options": options,
		}),
	}
	if len(correct) > 0 {
		item.AnswerKey = mustJSON(map[string]any{"correct": correct})
	}
	return item, nil
}

func draftChoice(text string, points float64) (QuickDraft, error) {
	prompt, rest := splitMultiple(text)
	options, correct := choiceOptions(splitChoice(rest))
	if len(options) < 2 {
		return QuickDraft{}, fmt.Errorf("%w: a choice needs two options", ErrInvalid)
	}
	item := QuickDraft{
		Type: TypeChoice, Points: points, Grading: GradingAuto, Summary: prompt,
		Config: mustJSON(map[string]any{
			"prompt": richDoc(prompt), "multi": false, "layout": "list", "shuffle": false,
			"options": options,
		}),
	}
	if len(correct) > 0 {
		item.AnswerKey = mustJSON(map[string]any{"correct": correct})
	}
	return item, nil
}

func draftTask(text string, points float64) QuickDraft {
	names := quotedNames(text)
	if len(names) == 0 {
		names = []string{clip(text, 80)}
	}
	checks := make([]any, len(names))
	for i, name := range names {
		checks[i] = map[string]any{
			"id": fmt.Sprintf("box%d", i+1),
			"label": map[string]any{"type": "doc", "content": []any{map[string]any{
				"type": "paragraph",
				"content": []any{
					map[string]any{"type": "text", "text": taskVerb(text) + " ", "lang": "en"},
					map[string]any{"type": "link", "target": "media", "name": name},
				},
			}}},
		}
	}
	kind := "video"
	low := strings.ToLower(text)
	if strings.Contains(low, "listen") || strings.Contains(low, "audio") {
		kind = "audio"
	}
	return QuickDraft{
		Type: TypeTask, Points: points, Grading: GradingCompletion, Summary: text,
		MediaName: names[0], MediaKind: kind,
		Config: mustJSON(map[string]any{"boxes": len(checks), "checks": checks}),
	}
}

func draftDuration(text string, points float64) QuickDraft {
	cfg := map[string]any{"prompt": richDoc(text)}
	if m := reStory.FindStringSubmatch(text); m != nil {
		cfg["pair_key"] = strings.ToLower(m[1])
	}
	return QuickDraft{
		Type: TypeDuration, Points: points, Grading: GradingCompletion, Summary: text,
		Config: mustJSON(cfg),
	}
}

func choiceOptions(parts []string) ([]any, []string) {
	var options []any
	var correct []string
	for i, part := range parts {
		star := strings.Contains(part, "*")
		label := strings.TrimSpace(strings.ReplaceAll(part, "*", ""))
		if label == "" {
			continue
		}
		id := choiceID(label, i)
		options = append(options, map[string]any{"id": id, "content": richDoc(label)})
		if star {
			correct = append(correct, id)
		}
	}
	return options, correct
}

func choiceID(label string, i int) string {
	flat := stripMarks(label)
	switch {
	case strings.Contains(flat, "אמת"), strings.EqualFold(label, "emet"), strings.EqualFold(label, "true"):
		return "emet"
	case strings.Contains(flat, "שקר"), strings.EqualFold(label, "sheker"), strings.EqualFold(label, "false"):
		return "sheker"
	default:
		return fmt.Sprintf("o%d", i+1)
	}
}

func matchOption(config json.RawMessage, answer string) string {
	var cfg struct {
		Options []struct {
			ID      string `json:"id"`
			Content struct {
				Content []struct {
					Content []struct {
						Text string `json:"text"`
					} `json:"content"`
				} `json:"content"`
			} `json:"content"`
		} `json:"options"`
	}
	if json.Unmarshal(config, &cfg) != nil {
		return ""
	}
	want := stripMarks(answer)
	for _, option := range cfg.Options {
		var text string
		for _, para := range option.Content.Content {
			for _, node := range para.Content {
				text += node.Text
			}
		}
		if stripMarks(text) == want {
			return option.ID
		}
	}
	return ""
}

func responseShape(text string) (lang, size, grading string) {
	if hasHebrew(text) {
		if len(strings.Fields(text)) <= 6 {
			return "target", "word", GradingAuto
		}
		return "target", "sentence", GradingAutoThenAI
	}
	return "en", "sentence", GradingAuto
}

func speakerOf(part string) (string, string) {
	if !strings.HasPrefix(part, "(") {
		return "", part
	}
	end := strings.Index(part, ")")
	if end < 2 || end > 80 {
		return "", part
	}
	return part[1:end], strings.TrimSpace(part[end+1:])
}

func splitMultiple(text string) (string, string) {
	if i := strings.Index(text, "*"); i >= 0 {
		return strings.TrimSpace(strings.TrimRight(text[:i], " :")), strings.TrimSpace(text[i:])
	}
	return "Choose one.", text
}

func splitChoice(s string) []string {
	parts := regexp.MustCompile(`\s*[/\\]\s*`).Split(s, -1)
	var out []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func braceOf(text string) string {
	start, end := strings.IndexByte(text, '{'), strings.IndexByte(text, '}')
	if start < 0 || end <= start {
		return ""
	}
	inner := text[start+1 : end]
	flat := strings.ToLower(stripMarks(inner))
	if (strings.Contains(flat, "אמת") && strings.Contains(flat, "שקר")) ||
		(strings.Contains(flat, "emet") && strings.Contains(flat, "sheker")) ||
		(strings.Contains(flat, "true") && strings.Contains(flat, "false")) {
		return inner
	}
	return ""
}

var (
	rePoints = regexp.MustCompile(`(?i)\s*\((\d+(?:\.\d+)?)\s*pts?\)`)
	reStory  = regexp.MustCompile(`(?i)\bstory\s+([0-9]{2}[a-c])\b`)
	reQuoted = regexp.MustCompile(`"([^"]+)"|“([^”]+)”`)
)

func takePoints(line string) (string, float64, bool) {
	found := rePoints.FindAllStringSubmatch(line, -1)
	if len(found) == 0 {
		return strings.TrimSpace(line), 0, false
	}
	n, _ := strconv.ParseFloat(found[len(found)-1][1], 64)
	return strings.Join(strings.Fields(rePoints.ReplaceAllString(line, " ")), " "), n, true
}

func quotedNames(text string) []string {
	var out []string
	for _, match := range reQuoted.FindAllStringSubmatch(text, -1) {
		name := match[1]
		if name == "" {
			name = match[2]
		}
		name = strings.TrimSpace(name)
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

func taskVerb(text string) string {
	low := strings.ToLower(text)
	switch {
	case strings.Contains(low, "listen"):
		return "Listen to"
	case strings.Contains(low, "learn"):
		return "Learn"
	default:
		return "Watch"
	}
}

func cleanPaste(text string) string {
	text = norm.NFC.String(text)
	var b strings.Builder
	for _, r := range text {
		switch r {
		case '\u200e', '\u200f', '\u202a', '\u202b', '\u202c', '\u202d', '\u202e',
			'\u2066', '\u2067', '\u2068', '\u2069':
			continue
		}
		if r >= 0xFB1D && r <= 0xFB4F {
			b.WriteString(norm.NFKC.String(string(r)))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func richDoc(text string) map[string]any {
	nodes := textNodes(text)
	if len(nodes) == 0 {
		nodes = []any{map[string]any{"type": "text", "text": " ", "lang": "en"}}
	}
	return map[string]any{"type": "doc", "content": []any{
		map[string]any{"type": "paragraph", "content": nodes},
	}}
}

func textNodes(text string) []any {
	text = strings.TrimSpace(text)
	if text == "" {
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
	for _, r := range text {
		next := scriptOf(r)
		if next == "" {
			if lang == "" {
				lang = "en"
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
	case r >= 0x0590 && r <= 0x05FF:
		return "target"
	case unicode.IsLetter(r):
		return "en"
	default:
		return ""
	}
}

func hasHebrew(text string) bool {
	for _, r := range text {
		if r >= 0x0590 && r <= 0x05FF {
			return true
		}
	}
	return false
}

func stripMarks(text string) string {
	var b strings.Builder
	for _, r := range text {
		if r >= 0x0591 && r <= 0x05C7 {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

func clip(text string, n int) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= n {
		return text
	}
	return text[:n]
}

func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return raw
}

// Substitute fills {story}, {chapter}, {cards}, and {lecture} in a template.
func Substitute(body string, vars map[string]string) string {
	replacer := strings.NewReplacer(
		"{story}", vars["story"],
		"{chapter}", vars["chapter"],
		"{cards}", vars["cards"],
		"{lecture}", vars["lecture"],
	)
	return replacer.Replace(body)
}

// BuiltinTemplate is a weekly sheet shape that ships with the editor.
type BuiltinTemplate struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Body string `json:"body"`
}

// BuiltinTemplates are the weekly skeletons offered in every course; their
// starter text is Hebrew. A course can save its own beside them.
func BuiltinTemplates() []BuiltinTemplate {
	return []BuiltinTemplate{
		{Name: "weekly-a", Kind: "worksheet", Body: strings.TrimSpace(`
Watch "Puppet Story {story}" [] (3 pts)
Listen to "Story {story} Audio" [] (1 pt)
Speed-read Story {story} out loud: __ min __ sec (1 pt)
Speed-read Story {story} out loud: __ min __ sec (1 pt)
= Learn the flashcards for Chapter {chapter}: {cards}.
Watch "Lecture {lecture}" [] (1 pt)`)},
		{Name: "weekly-b", Kind: "worksheet", Body: strings.TrimSpace(`
Watch "Puppet Story {story}" [] (3 pts)
Speed-read Story {story} out loud: __ min __ sec (1 pt)
= Learn the flashcards for Chapter {chapter}: {cards}.
Watch "Lecture {lecture}" [] (1 pt)`)},
		{Name: "weekly-c", Kind: "worksheet", Body: strings.TrimSpace(`
Watch "Story {story} Student Movie" [] (3 pts)
= Write a sentence using the grammar from Chapter {chapter}.
Watch "Lecture {lecture}" [] (1 pt)`)},
	}
}

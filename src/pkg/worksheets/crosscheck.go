package worksheets

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// crossCheck compares an item's config with its answer key. Each piece is
// already valid on its own; this catches combinations the grader would ignore
// or score wrong.
func crossCheck(in Item) error {
	switch in.Type {
	case TypeResponse:
		return crossResponse(in)
	case TypeCloze:
		return crossCloze(in)
	case TypeChoice:
		return crossChoice(in)
	case TypeMatch:
		return crossMatch(in)
	case TypeGrid:
		return crossGrid(in)
	case TypeSelect:
		return crossSelect(in)
	case TypeTask:
		return crossTask(in)
	case TypeGroup:
		return crossGroup(in)
	case TypeSection:
		if in.ParentID != nil {
			return fmt.Errorf("%w: a section cannot be nested", ErrInvalid)
		}
		return nil
	default:
		return nil
	}
}

func crossResponse(in Item) error {
	if isNullJSON(in.AnswerKey) {
		return nil
	}
	var cfg struct {
		Language    string `json:"language"`
		AnswerShape string `json:"answer_shape"`
	}
	var key struct {
		Accepted []string   `json:"accepted"`
		Targets  [][]string `json:"targets"`
		Range    *struct {
			Min float64 `json:"min"`
			Max float64 `json:"max"`
		} `json:"range"`
	}
	if err := decodePair(in, &cfg, &key); err != nil {
		return err
	}
	if key.Range != nil {
		if key.Range.Min > key.Range.Max {
			return fmt.Errorf("%w: range min is above max", ErrInvalid)
		}
		if cfg.Language != "number" {
			return fmt.Errorf("%w: a range requires language number", ErrInvalid)
		}
	}
	shape := cfg.AnswerShape
	if shape == "" {
		shape = "single"
	}
	if shape == "set" {
		if len(key.Targets) == 0 {
			return fmt.Errorf("%w: a set answer is keyed with targets", ErrInvalid)
		}
		return nil
	}
	if len(key.Targets) > 0 {
		return fmt.Errorf("%w: a single answer is keyed with accepted or range", ErrInvalid)
	}
	return nil
}

func crossCloze(in Item) error {
	if isNullJSON(in.AnswerKey) {
		return nil
	}
	var cfg struct {
		Prompt json.RawMessage `json:"prompt"`
	}
	var key struct {
		Blanks map[string]json.RawMessage `json:"blanks"`
	}
	if err := decodePair(in, &cfg, &key); err != nil {
		return err
	}
	ids, err := blankIDs(cfg.Prompt)
	if err != nil {
		return err
	}
	if len(ids) != len(key.Blanks) {
		return fmt.Errorf("%w: cloze blanks and answer key differ", ErrInvalid)
	}
	for _, id := range ids {
		if _, ok := key.Blanks[id]; !ok {
			return fmt.Errorf("%w: blank %q has no answer", ErrInvalid, id)
		}
	}
	return nil
}

func crossChoice(in Item) error {
	var cfg struct {
		Options []struct {
			ID string `json:"id"`
		} `json:"options"`
	}
	if err := json.Unmarshal(in.Config, &cfg); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	ids := map[string]struct{}{}
	for _, option := range cfg.Options {
		if _, ok := ids[option.ID]; ok {
			return fmt.Errorf("%w: duplicate option id %q", ErrInvalid, option.ID)
		}
		ids[option.ID] = struct{}{}
	}
	if isNullJSON(in.AnswerKey) {
		return nil
	}
	var key struct {
		Correct []string `json:"correct"`
	}
	if err := json.Unmarshal(in.AnswerKey, &key); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	for _, id := range key.Correct {
		if _, ok := ids[id]; !ok {
			return fmt.Errorf("%w: correct id %q is not an option", ErrInvalid, id)
		}
	}
	return nil
}

func crossMatch(in Item) error {
	var cfg struct {
		Columns []struct {
			Entries []struct {
				ID string `json:"id"`
			} `json:"entries"`
		} `json:"columns"`
	}
	if err := json.Unmarshal(in.Config, &cfg); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	ids := map[string]struct{}{}
	for _, column := range cfg.Columns {
		for _, entry := range column.Entries {
			if _, ok := ids[entry.ID]; ok {
				return fmt.Errorf("%w: duplicate match id %q", ErrInvalid, entry.ID)
			}
			ids[entry.ID] = struct{}{}
		}
	}
	if isNullJSON(in.AnswerKey) {
		return nil
	}
	var key struct {
		Pairs map[string]string `json:"pairs"`
	}
	if err := json.Unmarshal(in.AnswerKey, &key); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	for left, right := range key.Pairs {
		if _, ok := ids[left]; !ok {
			return fmt.Errorf("%w: pair id %q is not an entry", ErrInvalid, left)
		}
		if _, ok := ids[right]; !ok {
			return fmt.Errorf("%w: pair id %q is not an entry", ErrInvalid, right)
		}
	}
	return nil
}

func crossGrid(in Item) error {
	var cfg struct {
		Cells map[string]struct {
			State   string `json:"state"`
			Input   string `json:"input"`
			Pattern string `json:"pattern"`
			Options []struct {
				ID string `json:"id"`
			} `json:"options"`
		} `json:"cells"`
		ChartRef json.RawMessage `json:"chart_ref"`
	}
	if err := json.Unmarshal(in.Config, &cfg); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	var key struct {
		Cells map[string]struct {
			Accepted []string `json:"accepted"`
		} `json:"cells"`
	}
	if !isNullJSON(in.AnswerKey) {
		if err := json.Unmarshal(in.AnswerKey, &key); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
	}
	// A chart-backed grid is graded from the chart's key after ExpandChart
	// fills config.cells. An item-level key would disagree with that chart.
	if chartRefPresent(cfg.ChartRef) {
		if len(key.Cells) > 0 {
			return fmt.Errorf("%w: a chart-backed grid keeps its key on the chart", ErrInvalid)
		}
		return nil
	}
	for id, cell := range cfg.Cells {
		if err := sharedPattern(cell.Pattern); err != nil {
			return err
		}
		if cell.Input != "dropdown" {
			continue
		}
		options := map[string]struct{}{}
		for _, option := range cell.Options {
			if _, ok := options[option.ID]; ok {
				return fmt.Errorf("%w: duplicate option id %q", ErrInvalid, option.ID)
			}
			options[option.ID] = struct{}{}
		}
		for _, accepted := range key.Cells[id].Accepted {
			if _, ok := options[accepted]; !ok {
				return fmt.Errorf("%w: cell %s accepted %q is not an option", ErrInvalid, id, accepted)
			}
		}
	}
	if len(cfg.Cells) == 0 || isNullJSON(in.AnswerKey) {
		return nil
	}
	for id, cell := range cfg.Cells {
		if cell.State == "given" || cell.State == "disabled" {
			continue
		}
		if _, ok := key.Cells[id]; !ok {
			return fmt.Errorf("%w: cell %s has no answer", ErrInvalid, id)
		}
	}
	for id := range key.Cells {
		if _, ok := cfg.Cells[id]; !ok {
			return fmt.Errorf("%w: key cell %s is not in the grid", ErrInvalid, id)
		}
	}
	return nil
}

func crossSelect(in Item) error {
	if isNullJSON(in.AnswerKey) {
		return nil
	}
	var cfg struct {
		Labels []struct {
			ID string `json:"id"`
		} `json:"labels"`
	}
	var key struct {
		Targets []struct {
			Label string `json:"label"`
		} `json:"targets"`
	}
	if err := decodePair(in, &cfg, &key); err != nil {
		return err
	}
	labels := map[string]struct{}{}
	for _, label := range cfg.Labels {
		labels[label.ID] = struct{}{}
	}
	for _, target := range key.Targets {
		if len(labels) == 0 {
			if target.Label != "" {
				return fmt.Errorf("%w: select label %q is not in the config", ErrInvalid, target.Label)
			}
			continue
		}
		if _, ok := labels[target.Label]; !ok {
			return fmt.Errorf("%w: select label %q is not in the config", ErrInvalid, target.Label)
		}
	}
	return nil
}

func crossTask(in Item) error {
	var cfg struct {
		Boxes  int               `json:"boxes"`
		Checks []json.RawMessage `json:"checks"`
	}
	if err := json.Unmarshal(in.Config, &cfg); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if cfg.Boxes != len(cfg.Checks) {
		return fmt.Errorf("%w: boxes must equal the number of checks", ErrInvalid)
	}
	return nil
}

func crossGroup(in Item) error {
	if in.ParentID != nil {
		return fmt.Errorf("%w: a group cannot be nested", ErrInvalid)
	}
	var cfg struct {
		Scoring string `json:"scoring"`
	}
	if err := json.Unmarshal(in.Config, &cfg); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if cfg.Scoring == "best_k" && in.Points <= 0 {
		return fmt.Errorf("%w: best_k points", ErrInvalid)
	}
	return nil
}

func decodePair(in Item, cfg, key any) error {
	if err := json.Unmarshal(in.Config, cfg); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if err := json.Unmarshal(in.AnswerKey, key); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return nil
}

func blankIDs(raw json.RawMessage) ([]string, error) {
	var node any
	if err := json.Unmarshal(raw, &node); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	seen := map[string]struct{}{}
	var ids []string
	var walk func(any) error
	walk = func(n any) error {
		switch t := n.(type) {
		case map[string]any:
			if t["type"] == "blank" {
				id, _ := t["id"].(string)
				if _, ok := seen[id]; ok {
					return fmt.Errorf("%w: duplicate blank id %q", ErrInvalid, id)
				}
				seen[id] = struct{}{}
				ids = append(ids, id)
			}
			for _, child := range t {
				if err := walk(child); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range t {
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(node); err != nil {
		return nil, err
	}
	return ids, nil
}

// sharedPattern accepts only patterns that mean the same thing in RE2 and
// JavaScript: no lookaround, flags, named groups, or backreferences.
func sharedPattern(pattern string) error {
	if pattern == "" {
		return nil
	}
	for i := 0; i < len(pattern)-1; i++ {
		if pattern[i] == '\\' {
			i++
			continue
		}
		if pattern[i] == '(' && pattern[i+1] == '?' && !strings.HasPrefix(pattern[i+2:], ":") {
			return fmt.Errorf("%w: pattern %q is not valid in both RE2 and JavaScript", ErrInvalid, pattern)
		}
	}
	if _, err := regexp.Compile(`^(?:` + pattern + `)$`); err != nil {
		return fmt.Errorf("%w: pattern %q: %v", ErrInvalid, pattern, err)
	}
	return nil
}

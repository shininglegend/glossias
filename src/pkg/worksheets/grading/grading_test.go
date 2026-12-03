package grading

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The fixtures in testdata/ are shared with the TypeScript port in
// frontend/app/lib/worksheets/grading. Both must pass every case.

func loadCases[T any](t *testing.T, name string) []T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Cases []T `json:"cases"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if len(file.Cases) == 0 {
		t.Fatalf("%s: no cases", name)
	}
	return file.Cases
}

func TestNormalizeFixtures(t *testing.T) {
	type c struct {
		Name   string   `json:"name"`
		Lang   string   `json:"lang"`
		Graded []string `json:"graded"`
		Input  string   `json:"input"`
		Want   string   `json:"want"`
	}
	for _, tc := range loadCases[c](t, "normalize.json") {
		t.Run(tc.Name, func(t *testing.T) {
			if got := Normalize(tc.Lang, tc.Input, tc.Graded); got != tc.Want {
				t.Errorf("Normalize(%q) = %q (%+q), want %q (%+q)", tc.Input, got, got, tc.Want, tc.Want)
			}
		})
	}
}

func TestMatchFixtures(t *testing.T) {
	type c struct {
		Name     string    `json:"name"`
		Lang     string    `json:"lang"`
		Graded   []string  `json:"graded"`
		Answer   string    `json:"answer"`
		Accepted []string  `json:"accepted"`
		Want     TextMatch `json:"want"`
	}
	for _, tc := range loadCases[c](t, "match.json") {
		t.Run(tc.Name, func(t *testing.T) {
			got := MatchText(tc.Lang, tc.Answer, tc.Accepted, tc.Graded)
			if got.Correct != tc.Want.Correct || got.MatchedIndex != tc.Want.MatchedIndex ||
				got.FinalFormSlip != tc.Want.FinalFormSlip || !slices.Equal(got.MarkSlips, tc.Want.MarkSlips) {
				t.Errorf("got %+v, want %+v", got, tc.Want)
			}
		})
	}
}

type wantPart struct {
	Key           string   `json:"key"`
	Correct       bool     `json:"correct"`
	FinalFormSlip bool     `json:"final_form_slip"`
	MarkSlips     []string `json:"mark_slips"`
	BadFormat     bool     `json:"bad_format"`
}

type wantResult struct {
	Verdict   Verdict    `json:"verdict"`
	Points    float64    `json:"points"`
	MaxPoints *float64   `json:"max_points"`
	Reason    string     `json:"reason"`
	Parts     []wantPart `json:"parts"`
}

func checkResult(t *testing.T, got Result, want wantResult) {
	t.Helper()
	if got.Verdict != want.Verdict || got.Points != want.Points || got.Reason != want.Reason {
		t.Errorf("got verdict=%s points=%v reason=%q, want verdict=%s points=%v reason=%q",
			got.Verdict, got.Points, got.Reason, want.Verdict, want.Points, want.Reason)
	}
	if want.MaxPoints != nil && got.MaxPoints != *want.MaxPoints {
		t.Errorf("got max_points=%v, want %v", got.MaxPoints, *want.MaxPoints)
	}
	if want.Parts == nil {
		return
	}
	if len(got.Parts) != len(want.Parts) {
		t.Fatalf("got %d parts %+v, want %d", len(got.Parts), got.Parts, len(want.Parts))
	}
	for i, w := range want.Parts {
		g := got.Parts[i]
		gotSlips := g.MarkSlips
		if gotSlips == nil {
			gotSlips = []string{}
		}
		wantSlips := w.MarkSlips
		if wantSlips == nil {
			wantSlips = []string{}
		}
		if g.Key != w.Key || g.Correct != w.Correct || g.FinalFormSlip != w.FinalFormSlip ||
			g.BadFormat != w.BadFormat || !slices.Equal(gotSlips, wantSlips) {
			t.Errorf("part %d: got %+v, want %+v", i, g, w)
		}
	}
}

func TestItemFixtures(t *testing.T) {
	type c struct {
		Name     string          `json:"name"`
		Item     Item            `json:"item"`
		Response json.RawMessage `json:"response"`
		Want     wantResult      `json:"want"`
	}
	for _, tc := range loadCases[c](t, "items.json") {
		t.Run(tc.Name, func(t *testing.T) {
			got, err := Grade(tc.Item, tc.Response)
			if err != nil {
				t.Fatal(err)
			}
			checkResult(t, got, tc.Want)
		})
	}
}

func TestGroupFixtures(t *testing.T) {
	type child struct {
		Verdict   Verdict `json:"verdict"`
		Points    float64 `json:"points"`
		MaxPoints float64 `json:"max_points"`
	}
	type c struct {
		Name     string     `json:"name"`
		Scoring  string     `json:"scoring"`
		K        int        `json:"k"`
		Points   float64    `json:"points"`
		Children []child    `json:"children"`
		Want     wantResult `json:"want"`
	}
	for _, tc := range loadCases[c](t, "groups.json") {
		t.Run(tc.Name, func(t *testing.T) {
			children := make([]Result, len(tc.Children))
			for i, ch := range tc.Children {
				children[i] = Result{Verdict: ch.Verdict, Points: ch.Points, MaxPoints: ch.MaxPoints}
			}
			checkResult(t, GradeGroup(tc.Scoring, tc.K, tc.Points, children), tc.Want)
		})
	}
}

func TestGradeRejectsUnknownTypeAndGroup(t *testing.T) {
	if _, err := Grade(Item{Type: "crossword"}, nil); err == nil {
		t.Error("unknown type: want error")
	}
	if _, err := Grade(Item{Type: "group", Grading: ModeAuto}, nil); err == nil {
		t.Error("group: want error pointing at GradeGroup")
	}
	// The registry stores groups with grading "none"; that must not hide the error.
	if _, err := Grade(Item{Type: "group", Grading: ModeNone}, nil); err == nil {
		t.Error("group with grading none: want error pointing at GradeGroup")
	}
}

func TestGradeReportsMalformedJSON(t *testing.T) {
	item := Item{Type: "response", Grading: ModeAuto, Language: LanguageHebrew, Key: json.RawMessage(`{"accepted": 5}`)}
	if _, err := Grade(item, json.RawMessage(`{"text":"x"}`)); err == nil {
		t.Error("malformed key: want error")
	}
}

func TestEffectiveGradedMarks(t *testing.T) {
	sheet := []string{MarkAccents, MarkBreathings}
	if got := EffectiveGradedMarks(sheet, nil); !slices.Equal(got, sheet) {
		t.Errorf("no override: got %v", got)
	}
	if got := EffectiveGradedMarks(sheet, []string{}); len(got) != 0 {
		t.Errorf("empty override must grade nothing: got %v", got)
	}
	if got := EffectiveGradedMarks(sheet, []string{MarkAccents}); !slices.Equal(got, []string{MarkAccents}) {
		t.Errorf("override: got %v", got)
	}
}

func TestMatchesPattern(t *testing.T) {
	for _, tc := range []struct {
		pattern, value string
		want           bool
	}{
		{"", "anything", true},
		{`\d+(\+\d+)*`, "3+2", true},
		{`\d+(\+\d+)*`, "3+2x", false}, // anchored: no partial match
		{`(`, "x", false},              // invalid pattern matches nothing
	} {
		if got := MatchesPattern(tc.pattern, tc.value); got != tc.want {
			t.Errorf("MatchesPattern(%q, %q) = %v, want %v", tc.pattern, tc.value, got, tc.want)
		}
	}
}

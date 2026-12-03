package grading

import (
	"math"
	"regexp"
	"slices"
	"strings"
)

// TextMatch is the result of comparing one answer with a list of accepted
// answers.
type TextMatch struct {
	Correct bool `json:"correct"`
	// MatchedIndex is the accepted answer that matched, or the one the slip
	// was found against; -1 when neither applies.
	MatchedIndex int `json:"matched_index"`
	// FinalFormSlip is set on a wrong Hebrew answer that would be right with
	// final letters written correctly (מ for ם and the like).
	FinalFormSlip bool `json:"final_form_slip"`
	// MarkSlips lists graded mark categories that are wrong on an answer whose
	// letters are right, such as ["accents"].
	MarkSlips []string `json:"mark_slips"`
}

// MatchText compares answer with each accepted answer in lang, keeping only
// the graded mark categories. aliases are extra accepted spellings, used for
// English and transliteration (aleph / alef).
func MatchText(lang, answer string, accepted []string, graded []string) TextMatch {
	got := Normalize(lang, answer, graded)
	res := TextMatch{MatchedIndex: -1, MarkSlips: []string{}}
	if got == "" {
		return res
	}
	for i, a := range accepted {
		if got == Normalize(lang, a, graded) {
			return TextMatch{Correct: true, MatchedIndex: i, MarkSlips: []string{}}
		}
	}
	if lang != LanguageHebrew && lang != LanguageGreek {
		return res
	}
	// Wrong as written. Look for an answer it would match apart from final
	// letters or graded marks, so the feedback can name the slip.
	fold := func(s string) string {
		if lang == LanguageHebrew {
			return foldHebrewFinals(s)
		}
		return s
	}
	gotLetters := Normalize(lang, answer, nil)
	for i, a := range accepted {
		keyLetters := Normalize(lang, a, nil)
		if fold(gotLetters) != fold(keyLetters) {
			continue
		}
		res.MatchedIndex = i
		res.FinalFormSlip = gotLetters != keyLetters
		for _, c := range packs[lang].MarkCategories {
			if !gradedSet(lang, graded)[c] {
				continue
			}
			only := []string{c}
			if fold(Normalize(lang, answer, only)) != fold(Normalize(lang, a, only)) {
				res.MarkSlips = append(res.MarkSlips, c)
			}
		}
		return res
	}
	return res
}

// MatchPart compares one blank, cell or set slot. Numbers compare by value
// against each accepted answer ("3.0" matches "3"); everything else goes
// through MatchText.
func MatchPart(lang, answer string, accepted []string, graded []string) TextMatch {
	if lang != LanguageNumber {
		return MatchText(lang, answer, accepted, graded)
	}
	res := TextMatch{MatchedIndex: -1, MarkSlips: []string{}}
	for i, a := range accepted {
		v, ok := ParseNumber(a)
		if !ok {
			continue
		}
		if c, _ := MatchNumber(answer, NumberRange{Min: v, Max: v}); c {
			res.Correct, res.MatchedIndex = true, i
			return res
		}
	}
	return res
}

// MatchOption compares a dropdown answer with accepted option ids exactly.
// Option ids are not text, so nothing is normalized beyond trimming.
func MatchOption(answer string, accepted []string) bool {
	answer = strings.TrimSpace(answer)
	return answer != "" && slices.Contains(accepted, answer)
}

// NumberRange is an inclusive range of accepted numbers. Min == Max accepts
// exactly one number.
type NumberRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// MatchNumber reports whether answer parses as a number inside r.
func MatchNumber(answer string, r NumberRange) (correct, parsed bool) {
	v, ok := ParseNumber(answer)
	if !ok {
		return false, false
	}
	const eps = 1e-9
	return v >= r.Min-eps && v <= r.Max+eps, true
}

// MatchesPattern reports whether value matches pattern in full. Patterns must
// use syntax that Go's RE2 and JavaScript's RegExp read the same way: no
// lookaround, no backreferences. An empty pattern matches everything; an
// invalid one matches nothing.
func MatchesPattern(pattern, value string) bool {
	if pattern == "" {
		return true
	}
	re, err := regexp.Compile(`^(?:` + pattern + `)$`)
	if err != nil {
		return false
	}
	return re.MatchString(value)
}

// Credit rules for anything with several parts.
const (
	CreditProportional = "proportional"
	CreditAllOrNothing = "all_or_nothing"
)

// SetRule says how many targets must be found and how partial work scores.
// Need 0 means all of them.
type SetRule struct {
	Need   int    `json:"need"`
	Credit string `json:"credit"`
}

// fraction scores found out of total targets under the rule.
func (r SetRule) fraction(found, total int) float64 {
	need := r.Need
	if need <= 0 || need > total {
		need = total
	}
	if need == 0 {
		return 0
	}
	found = min(found, need)
	if r.Credit == CreditAllOrNothing {
		if found == need {
			return 1
		}
		return 0
	}
	return float64(found) / float64(need)
}

// MatchSet pairs order-free answers with targets, each target being a list of
// acceptable alternatives. Every answer and every target is used at most once,
// and the pairing maximizes matches, so the order a student writes things in
// never costs credit. It returns the number of matches and, per answer, the
// target it was paired with or -1.
func MatchSet(lang string, answers []string, targets [][]string, graded []string) (int, []int) {
	ok := make([][]bool, len(answers))
	for i, a := range answers {
		ok[i] = make([]bool, len(targets))
		for j, t := range targets {
			ok[i][j] = MatchPart(lang, a, t, graded).Correct
		}
	}
	targetOf := make([]int, len(answers))
	answerOf := make([]int, len(targets))
	for i := range targetOf {
		targetOf[i] = -1
	}
	for j := range answerOf {
		answerOf[j] = -1
	}
	var try func(i int, seen []bool) bool
	try = func(i int, seen []bool) bool {
		for j := range targets {
			if !ok[i][j] || seen[j] {
				continue
			}
			seen[j] = true
			if answerOf[j] == -1 || try(answerOf[j], seen) {
				answerOf[j] = i
				targetOf[i] = j
				return true
			}
		}
		return false
	}
	matched := 0
	for i := range answers {
		if try(i, make([]bool, len(targets))) {
			matched++
		}
	}
	return matched, targetOf
}

// roundPoints rounds to hundredths so stored scores don't carry float noise.
func roundPoints(v float64) float64 {
	return math.Round(v*100) / 100
}

// nonEmpty drops blank set slots, so an unused input box isn't an answer.
func nonEmpty(xs []string) []string {
	return slices.DeleteFunc(slices.Clone(xs), func(s string) bool { return strings.TrimSpace(s) == "" })
}

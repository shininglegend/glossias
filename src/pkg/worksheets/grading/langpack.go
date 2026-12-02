package grading

import "slices"

// Mark categories a worksheet can choose to grade. Keys are always stored
// fully marked; the grader strips every category that is not graded.
const (
	MarkVowels         = "vowels"        // Hebrew vowel points
	MarkDagesh         = "dagesh"        // Hebrew dagesh / mappiq
	MarkShinSinDots    = "shin_sin_dots" // Hebrew shin and sin dots
	MarkAccents        = "accents"       // Greek acute, grave, circumflex
	MarkBreathings     = "breathings"    // Greek smooth and rough breathing
	MarkIotaSubscript  = "iota_subscript"
	MarkDiaeresis      = "diaeresis"
	LanguageHebrew     = "he"
	LanguageGreek      = "grc"
	LanguageEnglish    = "en"
	LanguageTranslit   = "translit"
	LanguageNotation   = "notation" // "3+2" style answers: whitespace ignored
	LanguageNumber     = "number"
	languageTargetName = "target" // config value meaning "the worksheet's language"
)

// Pack describes what a target language supports.
type Pack struct {
	Code           string
	RightToLeft    bool
	MarkCategories []string
}

var packs = map[string]Pack{
	LanguageHebrew: {Code: LanguageHebrew, RightToLeft: true, MarkCategories: []string{MarkVowels, MarkDagesh, MarkShinSinDots}},
	LanguageGreek:  {Code: LanguageGreek, RightToLeft: false, MarkCategories: []string{MarkAccents, MarkBreathings, MarkIotaSubscript, MarkDiaeresis}},
}

// PackFor returns the language pack for a target language code.
func PackFor(code string) (Pack, bool) {
	p, ok := packs[code]
	return p, ok
}

// EffectiveGradedMarks returns the item's override when it has one (a non-nil
// slice, even if empty), otherwise the worksheet's setting.
func EffectiveGradedMarks(worksheet, itemOverride []string) []string {
	if itemOverride != nil {
		return itemOverride
	}
	return worksheet
}

// gradedSet keeps only categories the language actually has, so a Greek
// category on a Hebrew worksheet is ignored rather than misapplied.
func gradedSet(lang string, graded []string) map[string]bool {
	out := map[string]bool{}
	p, ok := packs[lang]
	if !ok {
		return out
	}
	for _, c := range graded {
		if slices.Contains(p.MarkCategories, c) {
			out[c] = true
		}
	}
	return out
}

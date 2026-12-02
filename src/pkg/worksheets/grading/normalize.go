package grading

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Normalize returns the form of s that answers are compared in. lang is a
// target language ("he", "grc") or one of the answer languages ("en",
// "translit", "notation"). graded lists the mark categories to keep; every
// other mark is removed. Unknown languages fall back to English rules.
func Normalize(lang, s string, graded []string) string {
	switch lang {
	case LanguageHebrew:
		return normalizeHebrew(s, gradedSet(lang, graded))
	case LanguageGreek:
		return normalizeGreek(s, gradedSet(lang, graded))
	case LanguageNotation:
		return normalizeNotation(s)
	default:
		return normalizeLatin(s)
	}
}

// isInvisible reports format characters that never carry meaning in an
// answer: direction marks and embeddings, zero-width joiners, BOM, soft hyphen.
func isInvisible(r rune) bool {
	switch {
	case r == 0x00AD, r == 0x061C, r == 0xFEFF:
		return true
	case r >= 0x200B && r <= 0x200F:
		return true
	case r >= 0x202A && r <= 0x202E:
		return true
	case r >= 0x2066 && r <= 0x2069:
		return true
	}
	return false
}

// isDash reports hyphens, dashes and the Hebrew maqaf, all treated as a space.
func isDash(r rune) bool {
	return r == '-' || r == 0x05BE || (r >= 0x2010 && r <= 0x2015) || r == 0x2212
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// foldHebrewPresentation decomposes Hebrew presentation forms (U+FB1D–U+FB4F),
// such as שׁ written as the single code point U+FB2A, into base letters and
// marks. Some of them only have compatibility decompositions, so NFKD is used
// for this block alone.
func foldHebrewPresentation(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { return r >= 0xFB1D && r <= 0xFB4F }) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if r >= 0xFB1D && r <= 0xFB4F {
			b.WriteString(norm.NFKD.String(string(r)))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isHebrewVowel(r rune) bool { return r >= 0x05B0 && r <= 0x05BB }

func normalizeHebrew(s string, graded map[string]bool) string {
	s = norm.NFD.String(foldHebrewPresentation(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case isInvisible(r):
			continue
		case r >= 0x0591 && r <= 0x05AF: // cantillation, including the charts' oleh stress mark
			continue
		case r == 0x05BD, r == 0x05BF, r == 0x05C4, r == 0x05C5: // meteg, rafe, upper and lower dots
			continue
		}
		switch r {
		case 0x05BA: // holem haser for vav
			r = 0x05B9
		case 0x05C7: // qamats qatan
			r = 0x05B8
		}
		switch {
		case isHebrewVowel(r):
			if !graded[MarkVowels] {
				continue
			}
		case r == 0x05BC:
			if !graded[MarkDagesh] {
				continue
			}
		case r == 0x05C1, r == 0x05C2:
			if !graded[MarkShinSinDots] {
				continue
			}
		case isDash(r), r == 0x05C0: // maqaf, hyphens, paseq
			r = ' '
		case unicode.IsPunct(r): // sof pasuq, nun hafukha, geresh, gershayim, ASCII punctuation
			continue
		}
		b.WriteRune(r)
	}
	return collapseSpaces(norm.NFC.String(b.String()))
}

var hebrewFinals = map[rune]rune{'ך': 'כ', 'ם': 'מ', 'ן': 'נ', 'ף': 'פ', 'ץ': 'צ'}

// foldHebrewFinals maps final letters to their regular forms. It is used only
// to detect a final-letter slip, never to accept an answer.
func foldHebrewFinals(s string) string {
	return strings.Map(func(r rune) rune {
		if f, ok := hebrewFinals[r]; ok {
			return f
		}
		return r
	}, s)
}

// isGreekElision reports apostrophe-like marks that write elision (δι’) or
// crasis. They are folded to one character and kept, since they are spelling.
func isGreekElision(r rune) bool {
	return r == '\'' || r == 0x2019 || r == 0x02BC || r == 0x1FBD || r == 0x1FBF
}

func normalizeGreek(s string, graded map[string]bool) string {
	s = strings.ToLower(norm.NFD.String(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case isInvisible(r):
			continue
		case isGreekElision(r):
			b.WriteRune(0x2019)
			continue
		}
		switch r {
		case 0x0301, 0x0300, 0x0342: // acute (tonos becomes acute under NFD), grave, circumflex
			if graded[MarkAccents] {
				b.WriteRune(r)
			}
			continue
		case 0x0313, 0x0314: // smooth and rough breathing
			if graded[MarkBreathings] {
				b.WriteRune(r)
			}
			continue
		case 0x0345: // iota subscript
			if graded[MarkIotaSubscript] {
				b.WriteRune(r)
			}
			continue
		case 0x0308: // diaeresis
			if graded[MarkDiaeresis] {
				b.WriteRune(r)
			}
			continue
		case 0x03C2, 0x03F2: // final and lunate sigma
			b.WriteRune(0x03C3)
			continue
		}
		switch {
		case unicode.Is(unicode.Mn, r): // macron, breve and any other edition marks
			continue
		case isDash(r):
			b.WriteRune(' ')
		case unicode.IsPunct(r): // Greek question mark and ano teleia decompose to ; and ·
			continue
		default:
			b.WriteRune(r)
		}
	}
	return collapseSpaces(norm.NFC.String(b.String()))
}

// normalizeLatin handles English and transliteration: case and diacritics are
// ignored (ḥet matches het), punctuation is removed and dashes become spaces.
func normalizeLatin(s string) string {
	s = strings.ToLower(norm.NFKD.String(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case isInvisible(r), unicode.Is(unicode.Mn, r):
			continue
		case isDash(r):
			b.WriteRune(' ')
		case unicode.IsPunct(r):
			continue
		default:
			b.WriteRune(r)
		}
	}
	return collapseSpaces(norm.NFC.String(b.String()))
}

// normalizeNotation handles answers like "3+2": case and all whitespace are
// ignored, everything else is kept.
func normalizeNotation(s string) string {
	s = strings.ToLower(norm.NFKC.String(s))
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || isInvisible(r) {
			return -1
		}
		return r
	}, s)
}

// plainNumber is the only number syntax accepted, so Go and the TypeScript
// port agree: no hex, no Infinity, no NaN.
var plainNumber = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

// ParseNumber reads a numeric answer, ignoring surrounding space and
// thousands separators written as commas or spaces.
func ParseNumber(s string) (float64, bool) {
	s = norm.NFKC.String(s)
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == ',' || isInvisible(r) {
			return -1
		}
		return r
	}, s)
	if !plainNumber.MatchString(s) {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

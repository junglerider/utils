package strcase

import (
	"strings"

	"github.com/junglerider/utils/internal/stringsymbol"
)

var latinReplacements = makeLatinReplacements()

// makeLatinReplacements builds the Latin-letter deburring map.
func makeLatinReplacements() map[rune]string {
	groups := []struct{ chars, replacement string }{
		{"ÀÁÂÃÄÅĀĂĄ", "A"}, {"Æ", "Ae"}, {"ÇĆĈĊČ", "C"},
		{"ÐĎĐ", "D"}, {"ÈÉÊËĒĔĖĘĚ", "E"}, {"ĜĞĠĢ", "G"},
		{"ĤĦ", "H"}, {"ÌÍÎÏĨĪĬĮİ", "I"}, {"Ĳ", "IJ"}, {"Ĵ", "J"},
		{"Ķ", "K"}, {"ĹĻĽĿŁ", "L"}, {"ÑŃŅŇŊ", "N"},
		{"ÒÓÔÕÖØŌŎŐ", "O"}, {"Œ", "Oe"}, {"ŔŖŘ", "R"},
		{"ŚŜŞŠ", "S"}, {"ŢŤŦ", "T"}, {"ÙÚÛÜŨŪŬŮŰŲ", "U"},
		{"Ŵ", "W"}, {"ÝŶŸ", "Y"}, {"ŹŻŽ", "Z"}, {"Þ", "Th"},
		{"àáâãäåāăą", "a"}, {"æ", "ae"}, {"çćĉċč", "c"},
		{"ðďđ", "d"}, {"èéêëēĕėęě", "e"}, {"ĝğġģ", "g"},
		{"ĥħ", "h"}, {"ìíîïĩīĭįı", "i"}, {"ĳ", "ij"}, {"ĵ", "j"},
		{"ķĸ", "k"}, {"ĺļľŀł", "l"}, {"ñńņňŋ", "n"},
		{"òóôõöøōŏő", "o"}, {"œ", "oe"}, {"ŕŗř", "r"},
		{"śŝşšſ", "s"}, {"ß", "ss"}, {"ţťŧ", "t"},
		{"ùúûüũūŭůűų", "u"}, {"ŵ", "w"}, {"ýÿŷ", "y"},
		{"źżž", "z"}, {"þ", "th"}, {"ŉ", "'n"},
	}
	replacements := make(map[rune]string)
	for _, group := range groups {
		for _, r := range group.chars {
			replacements[r] = group.replacement
		}
	}
	return replacements
}

// prepare deburrs s and removes apostrophes and supported combining marks.
func prepare(s string) []rune {
	var out strings.Builder
	for _, r := range s {
		if r == '\'' || r == '’' || stringsymbol.IsCombining(r) {
			continue
		}
		if replacement, ok := latinReplacements[r]; ok {
			// Apostrophes introduced by deburring are removed as well.
			out.WriteString(strings.ReplaceAll(replacement, "'", ""))
		} else {
			out.WriteRune(r)
		}
	}
	return []rune(out.String())
}

// isBreak reports whether r is a Lodash word delimiter.
func isBreak(r rune) bool {
	return r <= 0x2f || r >= 0x3a && r <= 0x40 ||
		r >= 0x5b && r <= 0x60 || r >= 0x7b && r <= 0xbf ||
		r == 0xd7 || r == 0xf7 || r >= 0x2000 && r <= 0x206f ||
		r == 0x1680 || r == 0x180e || r == 0x2028 || r == 0x2029 ||
		r == 0x202f || r == 0x205f || r == 0x3000 || r == 0xfeff
}

// isUpper reports whether r is in the uppercase ranges used by the tokenizer.
func isUpper(r rune) bool {
	return r >= 'A' && r <= 'Z' || r >= 0xc0 && r <= 0xd6 || r >= 0xd8 && r <= 0xde
}

// isLower reports whether r is in the lowercase ranges used by the tokenizer.
func isLower(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 0xdf && r <= 0xf6 || r >= 0xf8 && r <= 0xff
}

// isDigit reports whether r is an ASCII digit.
func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// isDingbat reports whether r is in the dingbat range.
func isDingbat(r rune) bool { return r >= 0x2700 && r <= 0x27bf }

// isMisc reports whether r belongs to the tokenizer's uncategorized BMP range.
func isMisc(r rune) bool {
	return r <= 0xffff && !isBreak(r) && !isUpper(r) && !isLower(r) && !isDigit(r) && !isDingbat(r)
}

// Words extracts the words of s using Lodash's default word boundaries.
// Case, accents, and contractions are preserved. For custom patterns, use
// regexp.Regexp.FindAllString instead. If s contains no words, Words returns a
// non-nil empty slice.
func Words(s string) []string {
	return wordsFromRunes([]rune(s))
}

// splitWords prepares s for case conversion and extracts its words.
func splitWords(s string) []string {
	return wordsFromRunes(prepare(s))
}

// wordsFromRunes extracts successive words from runes.
func wordsFromRunes(runes []rune) []string {
	words := []string{}
	for i := 0; i < len(runes); {
		n := wordLength(runes, i)
		if n == 0 {
			i++
			continue
		}
		words = append(words, string(runes[i:i+n]))
		i += n
	}
	return words
}

// wordLength returns the length of the word at i, or zero if none starts there.
func wordLength(r []rune, i int) int {
	end := len(r)
	// Lowercase words ending at an uppercase character or delimiter.
	j := i
	if isUpper(r[j]) {
		j++
	}
	lowerStart := j
	for j < end && isLower(r[j]) {
		j++
	}
	if j > lowerStart {
		k := contractionEnd(r, j, false)
		if k == end || isBreak(r[k]) || isUpper(r[k]) {
			return k - i
		}
		if j == end || isBreak(r[j]) || isUpper(r[j]) {
			return j - i
		}
	}

	// Uppercase or uncased words may end before a new capitalized word.
	j = i
	for j < end && (isUpper(r[j]) || isMisc(r[j])) {
		j++
	}
	for k := j; k > i; k-- {
		after := contractionEnd(r, k, true)
		if upperWordBoundary(r, after) {
			return after - i
		}
		if upperWordBoundary(r, k) {
			return k - i
		}
	}

	j = i
	if isUpper(r[j]) {
		j++
	}
	miscStart := j
	for j < end && (isLower(r[j]) || isMisc(r[j])) {
		j++
	}
	if j > miscStart {
		return contractionEnd(r, j, false) - i
	}

	j = i
	for j < end && isUpper(r[j]) {
		j++
	}
	if j > i {
		return contractionEnd(r, j, true) - i
	}

	if isDigit(r[i]) {
		j = i
		for j < end && isDigit(r[j]) {
			j++
		}
		if j+1 < end && ordinalSuffix(r[j-1], r[j], r[j+1]) &&
			(j+2 == end || !isASCIIWord(r[j+2]) ||
				r[j] >= 'a' && r[j] <= 'z' && (isASCIIUpper(r[j+2]) || r[j+2] == '_') ||
				r[j] >= 'A' && r[j] <= 'Z' && (isASCIILower(r[j+2]) || r[j+2] == '_')) {
			return j + 2 - i
		}
		return j - i
	}

	if isDingbat(r[i]) || r[i] > 0xffff {
		return stringsymbol.SequenceLen(r, i)
	}
	return 0
}

// upperWordBoundary reports whether i ends an uppercase or uncased word.
func upperWordBoundary(r []rune, i int) bool {
	return i == len(r) || isBreak(r[i]) ||
		isUpper(r[i]) && i+1 < len(r) && (isLower(r[i+1]) || isMisc(r[i+1]))
}

// contractionEnd returns the end of a recognized contraction starting at i.
func contractionEnd(r []rune, i int, upper bool) int {
	if i >= len(r) || r[i] != '\'' && r[i] != '’' {
		return i
	}
	suffixes := [...]string{"d", "ll", "m", "re", "s", "t", "ve"}
	if upper {
		suffixes = [...]string{"D", "LL", "M", "RE", "S", "T", "VE"}
	}
	for _, suffix := range suffixes {
		j := i + 1
		for _, c := range suffix {
			if j == len(r) || r[j] != c {
				break
			}
			j++
		}
		if j == i+1+len(suffix) {
			return j
		}
	}
	return i
}

// isASCIIUpper reports whether r is an uppercase ASCII letter.
func isASCIIUpper(r rune) bool { return r >= 'A' && r <= 'Z' }

// isASCIILower reports whether r is a lowercase ASCII letter.
func isASCIILower(r rune) bool { return r >= 'a' && r <= 'z' }

// isASCIIWord reports whether r is an ASCII letter, digit, or underscore.
func isASCIIWord(r rune) bool {
	return isASCIIUpper(r) || isASCIILower(r) || isDigit(r) || r == '_'
}

// ordinalSuffix reports whether a and b are the ordinal suffix for digit.
func ordinalSuffix(digit, a, b rune) bool {
	switch digit {
	case '1':
		return a == 's' && b == 't' || a == 'S' && b == 'T'
	case '2':
		return a == 'n' && b == 'd' || a == 'N' && b == 'D'
	case '3':
		return a == 'r' && b == 'd' || a == 'R' && b == 'D'
	default:
		return a == 't' && b == 'h' || a == 'T' && b == 'H'
	}
}

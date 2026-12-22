// Package strcase splits strings into words and converts them between common
// word-based casing styles.
//
// The conversions use Lodash-style word boundaries, replace certain accented
// Latin letters with their base forms, and remove apostrophes and combining
// marks. Words splits the original string without these transformations.
// Invalid UTF-8 bytes are replaced with the Unicode replacement character.
package strcase

import (
	"strings"

	"github.com/junglerider/utils/internal/stringsymbol"
)

// CamelCase joins the words of s without separators. The first word is
// lowercase; each subsequent word begins with an uppercase symbol and has
// a lowercase remainder.
func CamelCase(s string) string { return convert(s, "", camelWord) }

// SnakeCase joins the lowercase words of s with underscores.
func SnakeCase(s string) string { return convert(s, "_", lowerWord) }

// KebabCase joins the lowercase words of s with hyphens.
func KebabCase(s string) string { return convert(s, "-", lowerWord) }

// LowerCase joins the lowercase words of s with spaces.
func LowerCase(s string) string { return convert(s, " ", lowerWord) }

// StartCase joins the words of s with spaces, uppercasing the first symbol of
// each word while preserving the case of its remaining symbols.
func StartCase(s string) string { return convert(s, " ", startWord) }

// UpperCase joins the uppercase words of s with spaces.
func UpperCase(s string) string { return convert(s, " ", upperWord) }

// convert prepares, formats, and joins the words in s.
func convert(s, separator string, format func(string, bool) string) string {
	words := splitWords(s)
	var out strings.Builder
	for i, word := range words {
		if i > 0 {
			out.WriteString(separator)
		}
		out.WriteString(format(word, i == 0))
	}
	return out.String()
}

// camelWord formats a word according to its position in camel case.
func camelWord(word string, first bool) string {
	word = lower(word)
	if first {
		return word
	}
	return upperFirst(word)
}

// lowerWord returns a lowercase word.
func lowerWord(word string, _ bool) string { return lower(word) }

// startWord uppercases the first symbol of a word.
func startWord(word string, _ bool) string { return upperFirst(word) }

// upperWord returns an uppercase word.
func upperWord(word string, _ bool) string { return upper(word) }

// upperFirst uppercases the first Unicode symbol of s.
func upperFirst(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	size := stringsymbol.SequenceLen(runes, 0)
	if len(runes) > 1 && stringsymbol.IsSkinTone(runes[0]) && stringsymbol.IsSkinTone(runes[1]) {
		size = 1
	}
	return upper(string(runes[:size])) + string(runes[size:])
}

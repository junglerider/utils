// Package unicodecase provides locale-independent Unicode casing helpers.
package unicodecase

import (
	"strings"
	"unicode"
)

// Lower applies Unicode lowercase mappings, including contextual final sigma
// and mappings that expand to multiple code points.
func Lower(s string) string {
	runes := []rune(s)
	var out strings.Builder
	for i, r := range runes {
		switch {
		case r == 'Σ' && finalSigma(runes, i):
			out.WriteRune('ς')
		case r == 'İ':
			out.WriteString("i\u0307")
		default:
			out.WriteRune(unicode.ToLower(r))
		}
	}
	return out.String()
}

// finalSigma reports whether the sigma at i should use its word-final form.
func finalSigma(runes []rune, i int) bool {
	before := false
	for j := i - 1; j >= 0; j-- {
		if caseIgnorable(runes[j]) {
			continue
		}
		before = cased(runes[j])
		break
	}
	if !before {
		return false
	}
	for j := i + 1; j < len(runes); j++ {
		if caseIgnorable(runes[j]) {
			continue
		}
		return !cased(runes[j])
	}
	return true
}

// cased reports whether r has a Unicode case property.
func cased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r) ||
		unicode.Is(unicode.Properties["Other_Uppercase"], r) ||
		unicode.Is(unicode.Properties["Other_Lowercase"], r)
}

// caseIgnorable reports whether r is ignored when determining case context.
func caseIgnorable(r rune) bool {
	return unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) ||
		unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Lm, r) ||
		unicode.Is(unicode.Sk, r) || r == '\'' || r == 0x2019
}

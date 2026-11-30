// Package slugify transliterates text into slugs using the character and locale
// mappings of the npm package slugify.
package slugify

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"sync"
)

// Options controls slug creation. Start with DefaultOptions to use the
// upstream defaults; Replacement and Trim are used exactly as supplied.
type Options struct {
	Replacement  string
	Remove       *regexp.Regexp
	RemoveString string
	Lower        bool
	Strict       bool
	Locale       string
	Trim         bool
}

// DefaultOptions returns the npm package's default options.
func DefaultOptions() Options {
	return Options{Replacement: "-", Trim: true}
}

//go:embed charmap.json
var charMapJSON []byte

//go:embed locales.json
var localesJSON []byte

var (
	charMapMu sync.RWMutex
	charMap   = mustDecode[map[string]string](charMapJSON)
	locales   = mustDecode[map[string]map[string]string](localesJSON)
)

func mustDecode[T any](data []byte) T {
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		panic(err)
	}
	return value
}

// Slugify converts s using the default options.
func Slugify(s string) string {
	return WithOptions(s, DefaultOptions())
}

// WithReplacement converts s with a custom separator and otherwise default
// options. An empty separator joins words.
func WithReplacement(s, replacement string) string {
	options := DefaultOptions()
	options.Replacement = replacement
	return WithOptions(s, options)
}

// WithOptions converts s using the supplied options. Remove, when non-nil,
// takes precedence over RemoveString and uses Go regular-expression syntax.
// Locale overrides take precedence over mappings installed by Extend.
func WithOptions(s string, options Options) string {
	charMapMu.RLock()
	defer charMapMu.RUnlock()

	var result strings.Builder
	locale := locales[options.Locale]
	for _, character := range s {
		key := string(character)
		mapped, ok := locale[key]
		if !ok {
			mapped, ok = charMap[key]
		}
		if !ok {
			mapped = key
		}
		if mapped == options.Replacement {
			mapped = " "
		}
		switch {
		case options.Remove != nil:
			mapped = options.Remove.ReplaceAllLiteralString(mapped, "")
		case options.RemoveString != "":
			mapped = strings.Replace(mapped, options.RemoveString, "", 1)
		default:
			mapped = strings.Map(func(r rune) rune {
				if allowed(r) {
					return r
				}
				return -1
			}, mapped)
		}
		result.WriteString(mapped)
	}

	slug := result.String()
	if options.Strict {
		slug = strings.Map(func(r rune) rune {
			if isASCIIAlphanumeric(r) || isWhitespace(r) {
				return r
			}
			return -1
		}, slug)
	}
	if options.Trim {
		slug = strings.TrimFunc(slug, isWhitespace)
	}
	slug = replaceWhitespace(slug, options.Replacement)
	if options.Lower {
		slug = strings.ToLower(slug)
	}
	return slug
}

// Extend adds or overrides mappings in the process-wide default character map.
// Keys are Unicode code points; an empty mapped value removes the character.
// Calls are safe to use concurrently with slug conversion.
func Extend(mappings map[rune]string) {
	charMapMu.Lock()
	defer charMapMu.Unlock()
	for character, replacement := range mappings {
		charMap[string(character)] = replacement
	}
}

func isASCIIAlphanumeric(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

func isWhitespace(r rune) bool {
	return r >= '\t' && r <= '\r' || r == ' ' || r == '\u00a0' ||
		r == '\u1680' || r >= '\u2000' && r <= '\u200a' ||
		r == '\u2028' || r == '\u2029' || r == '\u202f' ||
		r == '\u205f' || r == '\u3000' || r == '\ufeff'
}

func allowed(r rune) bool {
	return isASCIIAlphanumeric(r) || isWhitespace(r) || strings.ContainsRune("$*_+~.()'\"!-:@", r)
}

func replaceWhitespace(s, replacement string) string {
	var result strings.Builder
	start := -1
	for index, r := range s {
		if isWhitespace(r) {
			if start < 0 {
				start = index
			}
			continue
		}
		if start >= 0 {
			writeReplacement(&result, replacement, s, start, index)
			start = -1
		}
		result.WriteRune(r)
	}
	if start >= 0 {
		writeReplacement(&result, replacement, s, start, len(s))
	}
	return result.String()
}

// JavaScript's String.replace interprets these sequences in replacement text.
func writeReplacement(result *strings.Builder, replacement, input string, start, end int) {
	for i := 0; i < len(replacement); i++ {
		if replacement[i] == '$' && i+1 < len(replacement) {
			switch replacement[i+1] {
			case '$':
				result.WriteByte('$')
			case '&':
				result.WriteString(input[start:end])
			case '`':
				result.WriteString(input[:start])
			case '\'':
				result.WriteString(input[end:])
			default:
				result.WriteByte('$')
				continue
			}
			i++
			continue
		}
		result.WriteByte(replacement[i])
	}
}

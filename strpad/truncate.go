package strpad

import (
	"regexp"
	"strings"

	"github.com/junglerider/utils/internal/stringsymbol"
)

// TruncateOptions controls Truncate. Length and Omission are used as supplied,
// including zero and empty values. Use DefaultTruncateOptions for Lodash's
// defaults. A non-nil SeparatorRegexp takes precedence over Separator.
type TruncateOptions struct {
	// Length is the maximum number of symbols, including the omission.
	Length int
	// Omission replaces the removed text when truncation occurs.
	Omission string
	// Separator is an optional literal boundary for truncation.
	Separator string
	// SeparatorRegexp is an optional Go regular expression boundary.
	SeparatorRegexp *regexp.Regexp
}

// DefaultTruncateOptions returns Lodash's defaults: a length of 30 symbols,
// an omission of "...", and no separator.
func DefaultTruncateOptions() TruncateOptions {
	return TruncateOptions{Length: 30, Omission: "..."}
}

// Truncate shortens s when it exceeds options.Length Lodash-style symbols,
// replacing removed text with options.Omission. If a separator is supplied
// and does not start at the limit, the retained text is cut at the last
// preceding separator, if one exists. SeparatorRegexp uses Go regexp syntax.
//
// As in Lodash, if Omission is at least as long as Length, it is returned
// whole, even if it exceeds Length. Strings that already fit are unchanged.
func Truncate(s string, options TruncateOptions) string {
	s = validUTF8(s)
	symbols := stringsymbol.Split(s)
	if options.Length >= len(symbols) {
		return s
	}
	omission := validUTF8(options.Omission)
	omissionSize := len(stringsymbol.Split(omission))
	if options.Length <= omissionSize {
		return omission
	}
	end := options.Length - omissionSize
	result := strings.Join(symbols[:end], "")
	if options.SeparatorRegexp != nil {
		match := options.SeparatorRegexp.FindStringIndex(s[len(result):])
		if match == nil || match[0] != 0 {
			matches := options.SeparatorRegexp.FindAllStringIndex(result, -1)
			if len(matches) > 0 {
				result = result[:matches[len(matches)-1][0]]
			}
		}
	} else if options.Separator != "" {
		separator := validUTF8(options.Separator)
		if !strings.HasPrefix(s[len(result):], separator) {
			if index := strings.LastIndex(result, separator); index >= 0 {
				result = result[:index]
			}
		}
	}
	return result + omission
}

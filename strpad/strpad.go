// Package strpad pads and truncates UTF-8 strings using Lodash-style Unicode
// symbol boundaries. Invalid UTF-8 bytes are replaced with U+FFFD.
package strpad

import (
	"strings"
	"unicode/utf8"

	"github.com/junglerider/utils/internal/stringsymbol"
)

// Pad pads both sides of s to the requested length in symbols. It repeats
// chars as needed and truncates the padding to fit. An odd padding count puts
// the extra symbol on the right. If chars is empty or s is already at least
// length symbols long, no padding is added.
func Pad(s string, length int, chars string) string {
	s = validUTF8(s)
	size := len(stringsymbol.Split(s))
	if length <= size || chars == "" {
		return s
	}
	missing := length - size
	chars = validUTF8(chars)
	return padding(chars, missing/2) + s + padding(chars, missing-missing/2)
}

// PadStart pads the left side of s to the requested length in symbols. It
// repeats chars as needed and truncates the padding to fit. If chars is empty
// or s is already at least length symbols long, no padding is added.
func PadStart(s string, length int, chars string) string {
	s = validUTF8(s)
	size := len(stringsymbol.Split(s))
	if length <= size || chars == "" {
		return s
	}
	missing := length - size
	return padding(validUTF8(chars), missing) + s
}

// PadEnd pads the right side of s to the requested length in symbols. It
// repeats chars as needed and truncates the padding to fit. If chars is empty
// or s is already at least length symbols long, no padding is added.
func PadEnd(s string, length int, chars string) string {
	s = validUTF8(s)
	size := len(stringsymbol.Split(s))
	if length <= size || chars == "" {
		return s
	}
	missing := length - size
	return s + padding(validUTF8(chars), missing)
}

// padding repeats chars and returns up to length Unicode symbols.
func padding(chars string, length int) string {
	if length == 0 {
		return ""
	}
	count := len(stringsymbol.Split(chars))
	if count == 0 {
		return ""
	}
	repeated := strings.Repeat(chars, (length-1)/count+1)
	symbols := stringsymbol.Split(repeated)
	if len(symbols) > length {
		symbols = symbols[:length]
	}
	return strings.Join(symbols, "")
}

// validUTF8 replaces invalid UTF-8 bytes with the Unicode replacement character.
func validUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return string([]rune(s))
}

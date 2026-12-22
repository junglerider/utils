package strcase

import (
	"strings"
	"unicode"

	"github.com/junglerider/utils/internal/unicodecase"
)

// lower lowercases s using locale-independent Unicode mappings.
func lower(s string) string { return unicodecase.Lower(s) }

// upper uppercases s, including characters whose uppercase form expands.
func upper(s string) string {
	var out strings.Builder
	for _, r := range s {
		out.WriteString(upperRune(r))
	}
	return out.String()
}

// upperRune returns the full uppercase mapping for r.
func upperRune(r rune) string {
	// Greek letters with a prosgegrammeni uppercase to two characters.
	if r >= 0x1f80 && r <= 0x1faf {
		bases := [...]rune{0x1f08, 0x1f28, 0x1f68}
		return string(bases[(r-0x1f80)/16]+(r-0x1f80)%8) + "Ι"
	}
	if expansion, ok := upperExpansions[r]; ok {
		return expansion
	}
	return string(unicode.ToUpper(r))
}

var upperExpansions = map[rune]string{
	'ß': "SS", 'ŉ': "ʼN", 'ǰ': "J̌", 'ΐ': "Ϊ́", 'ΰ': "Ϋ́",
	'և': "ԵՒ", 'ẖ': "H̱", 'ẗ': "T̈", 'ẘ': "W̊", 'ẙ': "Y̊",
	'ẚ': "Aʾ", 'ὐ': "Υ̓", 'ὒ': "Υ̓̀", 'ὔ': "Υ̓́", 'ὖ': "Υ̓͂",
	'ᾲ': "ᾺΙ", 'ᾳ': "ΑΙ", 'ᾴ': "ΆΙ", 'ᾶ': "Α͂", 'ᾷ': "Α͂Ι", 'ᾼ': "ΑΙ",
	'ῂ': "ῊΙ", 'ῃ': "ΗΙ", 'ῄ': "ΉΙ", 'ῆ': "Η͂", 'ῇ': "Η͂Ι", 'ῌ': "ΗΙ",
	'ῒ': "Ϊ̀", 'ΐ': "Ϊ́", 'ῖ': "Ι͂", 'ῗ': "Ϊ͂",
	'ῢ': "Ϋ̀", 'ΰ': "Ϋ́", 'ῤ': "Ρ̓", 'ῦ': "Υ͂", 'ῧ': "Ϋ͂",
	'ῲ': "ῺΙ", 'ῳ': "ΩΙ", 'ῴ': "ΏΙ", 'ῶ': "Ω͂", 'ῷ': "Ω͂Ι", 'ῼ': "ΩΙ",
	'ﬀ': "FF", 'ﬁ': "FI", 'ﬂ': "FL", 'ﬃ': "FFI", 'ﬄ': "FFL",
	'ﬅ': "ST", 'ﬆ': "ST", 'ﬓ': "ՄՆ", 'ﬔ': "ՄԵ", 'ﬕ': "ՄԻ",
	'ﬖ': "ՎՆ", 'ﬗ': "ՄԽ",
}

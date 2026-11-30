// Package stringsymbol provides the symbol boundaries used by Lodash strings.
package stringsymbol

// IsCombining reports whether r is in one of Lodash's combining-mark ranges.
func IsCombining(r rune) bool {
	return r >= 0x300 && r <= 0x36f || r >= 0xfe20 && r <= 0xfe2f || r >= 0x20d0 && r <= 0x20ff
}

// IsSkinTone reports whether r is an emoji skin-tone modifier.
func IsSkinTone(r rune) bool { return r >= 0x1f3fb && r <= 0x1f3ff }

// SequenceLen returns the number of runes in the sequence starting at i.
// The caller must provide a valid index.
func SequenceLen(r []rune, i int) int {
	j := i + 1
	if isRegional(r[i]) && j < len(r) && isRegional(r[j]) {
		j++
	}
	return sequenceEnd(r, j) - i
}

// Split divides a string into Lodash-style Unicode symbols.
// Invalid UTF-8 bytes are replaced with the Unicode replacement character.
func Split(s string) []string {
	r := []rune(s)
	symbols := make([]string, 0, len(r))
	for i := 0; i < len(r); {
		j := i + 1
		switch {
		case IsSkinTone(r[i]) && j < len(r) && IsSkinTone(r[j]):
			// Adjacent skin-tone modifiers are separate symbols.
		case isRegional(r[i]) && j < len(r) && isRegional(r[j]):
			j = sequenceEnd(r, j+1)
		default:
			if r[i] <= 0xffff && j < len(r) && IsCombining(r[j]) {
				j++
			}
			j = sequenceEnd(r, j)
		}
		symbols = append(symbols, string(r[i:j]))
		i = j
	}
	return symbols
}

// sequenceEnd advances past modifiers and joined symbols starting at i.
func sequenceEnd(r []rune, i int) int {
	i = modifiersEnd(r, i)
	for i+1 < len(r) && r[i] == 0x200d {
		i += 2
		if isRegional(r[i-1]) && i < len(r) && isRegional(r[i]) {
			i++
		}
		i = modifiersEnd(r, i)
	}
	return i
}

// modifiersEnd advances past an optional variation selector and modifier.
func modifiersEnd(r []rune, i int) int {
	if i < len(r) && (r[i] == 0xfe0e || r[i] == 0xfe0f) {
		i++
	}
	if i < len(r) && (IsCombining(r[i]) || IsSkinTone(r[i])) {
		i++
	}
	return i
}

// isRegional reports whether r is a regional-indicator symbol.
func isRegional(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

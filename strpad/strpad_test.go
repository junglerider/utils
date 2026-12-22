package strpad_test

import (
	"fmt"
	"math"
	"regexp"
	"testing"

	"github.com/junglerider/utils/strpad"
)

// TestPadding checks all padding directions and Unicode symbol handling.
func TestPadding(t *testing.T) {
	tests := []struct {
		name, input, chars string
		length             int
		pad, start, end    string
	}{
		{"spaces", "abc", " ", 8, "  abc   ", "     abc", "abc     "},
		{"repeating pattern", "abc", "_-", 8, "_-abc_-_", "_-_-_abc", "abc_-_-_"},
		{"already long enough", "abc", "_", 3, "abc", "abc", "abc"},
		{"empty padding", "abc", "", 8, "abc", "abc", "abc"},
		{"negative length", "abc", "_", -1, "abc", "abc", "abc"},
		{"minimum integer", "abc", "_", math.MinInt, "abc", "abc", "abc"},
		{"empty input", "", "ab", 3, "aab", "aba", "aba"},
		{"astral symbol", "😀", "_", 5, "__😀__", "____😀", "😀____"},
		{"combining mark", "e\u0301", "ab", 3, "ae\u0301a", "abe\u0301", "e\u0301ab"},
		{"emoji pattern", "abc", "👩‍👩‍👧‍👦x", 8, "👩‍👩‍👧‍👦xabc👩‍👩‍👧‍👦x👩‍👩‍👧‍👦", "👩‍👩‍👧‍👦x👩‍👩‍👧‍👦x👩‍👩‍👧‍👦abc", "abc👩‍👩‍👧‍👦x👩‍👩‍👧‍👦x👩‍👩‍👧‍👦"},
		{"regional pair", "x", "🇺🇸", 4, "🇺🇸x🇺🇸🇺🇸", "🇺🇸🇺🇸🇺🇸x", "x🇺🇸🇺🇸🇺🇸"},
		{"dangling joiner", "x", "👩‍", 4, "👩x👩‍", "👩‍👩‍x", "x👩‍👩‍"},
		{"invalid input", "a\xff", "_", 3, "a�_", "_a�", "a�_"},
		{"invalid input without padding", "a\xff", "_", 2, "a�", "a�", "a�"},
		{"invalid padding", "a", "\xff", 2, "a�", "�a", "a�"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, test := range []struct {
				name string
				fn   func(string, int, string) string
				want string
			}{
				{"Pad", strpad.Pad, tt.pad},
				{"PadStart", strpad.PadStart, tt.start},
				{"PadEnd", strpad.PadEnd, tt.end},
			} {
				if got := test.fn(tt.input, tt.length, tt.chars); got != test.want {
					t.Errorf("%s(%q, %d, %q) = %q; want %q", test.name, tt.input, tt.length, tt.chars, got, test.want)
				}
			}
		})
	}
}

// TestTruncate checks omission, separators, and Unicode symbol handling.
func TestTruncate(t *testing.T) {
	tests := []struct {
		name, input string
		options     strpad.TruncateOptions
		want        string
	}{
		{"defaults", "hi-diddly-ho there, neighborino", strpad.DefaultTruncateOptions(), "hi-diddly-ho there, neighbo..."},
		{"already fits", "short", strpad.DefaultTruncateOptions(), "short"},
		{"equal length", "abc", strpad.TruncateOptions{Length: 3, Omission: "..."}, "abc"},
		{"short omission", "abcdef", strpad.TruncateOptions{Length: 4, Omission: "…"}, "abc…"},
		{"empty omission", "abcdef", strpad.TruncateOptions{Length: 3}, "abc"},
		{"omission longer than length", "abcdef", strpad.TruncateOptions{Length: 2, Omission: "[...]"}, "[...]"},
		{"minimum integer", "abc", strpad.TruncateOptions{Length: math.MinInt, Omission: "..."}, "..."},
		{"literal separator", "hello world again", strpad.TruncateOptions{Length: 11, Omission: "...", Separator: " "}, "hello..."},
		{"literal at limit", "hello world again", strpad.TruncateOptions{Length: 8, Omission: "...", Separator: " "}, "hello..."},
		{"literal not found", "hello world again", strpad.TruncateOptions{Length: 11, Omission: "...", Separator: "z"}, "hello wo..."},
		{"regexp separator", "hi-diddly-ho there, neighborino", strpad.TruncateOptions{Length: 24, Omission: "...", SeparatorRegexp: regexp.MustCompile(`,? +`)}, "hi-diddly-ho there..."},
		{"regexp at limit", "hello world again", strpad.TruncateOptions{Length: 8, Omission: "...", SeparatorRegexp: regexp.MustCompile(` +`)}, "hello..."},
		{"regexp not found", "hello world again", strpad.TruncateOptions{Length: 11, Omission: "...", SeparatorRegexp: regexp.MustCompile(`z+`)}, "hello wo..."},
		{"regexp precedence", "hello world again", strpad.TruncateOptions{Length: 11, Omission: "...", Separator: "z", SeparatorRegexp: regexp.MustCompile(` +`)}, "hello..."},
		{"unicode regex boundary", "👩‍👩‍👧‍👦 hello world", strpad.TruncateOptions{Length: 10, Omission: "...", SeparatorRegexp: regexp.MustCompile(` +`)}, "👩‍👩‍👧‍👦 hello..."},
		{"unicode symbols", "👩‍👩‍👧‍👦abcdef", strpad.TruncateOptions{Length: 5, Omission: "…"}, "👩‍👩‍👧‍👦abc…"},
		{"invalid input", "a\xffbc", strpad.TruncateOptions{Length: 3, Omission: "."}, "a�."},
		{"invalid omission", "abcdef", strpad.TruncateOptions{Length: 3, Omission: "\xff"}, "ab�"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strpad.Truncate(tt.input, tt.options); got != tt.want {
				t.Errorf("Truncate(%q, %+v) = %q; want %q", tt.input, tt.options, got, tt.want)
			}
		})
	}
}

// ExampleTruncate demonstrates truncating at a literal separator.
func ExampleTruncate() {
	options := strpad.DefaultTruncateOptions()
	options.Length = 12
	options.Separator = " "
	fmt.Println(strpad.Truncate("hello world again", options))
	// Output: hello...
}

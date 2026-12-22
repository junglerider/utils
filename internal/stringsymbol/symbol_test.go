package stringsymbol_test

import (
	"reflect"
	"testing"

	"github.com/junglerider/utils/internal/stringsymbol"
)

// TestSplit checks Unicode symbol boundaries and invalid UTF-8 handling.
func TestSplit(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"", []string{}},
		{"abc", []string{"a", "b", "c"}},
		{"e\u0301\u0300x", []string{"e\u0301\u0300", "x"}},
		{"👩‍👩‍👧‍👦🇺🇸x", []string{"👩‍👩‍👧‍👦", "🇺🇸", "x"}},
		{"👍🏽👍🏻", []string{"👍🏽", "👍🏻"}},
		{"🏻🏻‍x", []string{"🏻", "🏻‍x"}},
		{"👩‍🇺🇸", []string{"👩‍🇺🇸"}},
		{"a\xffb", []string{"a", "�", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := stringsymbol.Split(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Split(%q) = %#v; want %#v", tt.input, got, tt.want)
			}
		})
	}
}

// TestSequenceLen checks the lengths of joined and modified symbols.
func TestSequenceLen(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  int
	}{
		{"🇺🇸x", 2},
		{"👩‍🇺🇸x", 4},
		{"✌️🏽x", 3},
		{"abc", 1},
	} {
		if got := stringsymbol.SequenceLen([]rune(tt.input), 0); got != tt.want {
			t.Errorf("SequenceLen(%q) = %d; want %d", tt.input, got, tt.want)
		}
	}
}

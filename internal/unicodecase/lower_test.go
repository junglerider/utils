package unicodecase_test

import (
	"testing"

	"github.com/junglerider/utils/internal/unicodecase"
)

// TestLower checks Unicode expansions and contextual Greek sigma.
func TestLower(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"Hello", "hello"},
		{"İ", "i\u0307"},
		{"ΟΣ", "ος"},
		{"ΟΣΑ Σ", "οσα σ"},
		{"A️Σ️B A️Σ️", "a️σ️b a️ς️"},
	} {
		if got := unicodecase.Lower(tt.input); got != tt.want {
			t.Errorf("Lower(%q) = %q; want %q", tt.input, got, tt.want)
		}
	}
}

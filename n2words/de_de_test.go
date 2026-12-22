package n2words_test

import (
	"errors"
	"testing"

	"github.com/junglerider/utils/n2words"
	_ "github.com/junglerider/utils/n2words/locales/de"
)

func TestGermanBackend(t *testing.T) {
	tests := []struct {
		name string
		call func() (string, error)
		want string
	}{
		{"default cardinal", func() (string, error) { return n2words.Cardinal("42", "de-DE") }, "zweiundvierzig"},
		{"thousand grammar", func() (string, error) { return n2words.Cardinal("1000", "de-DE") }, "eintausend"},
		{"million grammar", func() (string, error) { return n2words.Cardinal("1000000", "de-DE") }, "eine Million"},
		{"negative decimal", func() (string, error) { return n2words.Cardinal("-17.42", "de-DE") }, "minus siebzehn komma zweiundvierzig"},
		{"default ordinal", func() (string, error) { return n2words.Ordinal("21", "de-DE") }, "einundzwanzigste"},
		{"default currency", func() (string, error) { return n2words.Currency("42.50", "de-DE") }, "zweiundvierzig Euro und fünfzig Cent"},
		{"currency one", func() (string, error) { return n2words.Currency("1", "de-DE") }, "ein Euro"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.call()
			if err != nil {
				t.Fatalf("conversion error = %v", err)
			}
			if got != tt.want {
				t.Errorf("conversion = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestGermanOptionsAndRanges(t *testing.T) {
	got, err := n2words.CurrencyWithOptions("42.50", "de-DE", n2words.Options{"and": "false", "currency": "eur"})
	if err != nil || got != "zweiundvierzig Euro fünfzig Cent" {
		t.Errorf("currency options = %q, %v; want no-and EUR", got, err)
	}
	if _, err := n2words.CardinalWithOptions("42", "de-DE", n2words.Options{"and": "true"}); !errors.Is(err, n2words.ErrInvalidOption) {
		t.Errorf("cardinal option error = %v; want ErrInvalidOption", err)
	}
	if _, err := n2words.CurrencyWithOptions("1", "de-DE", n2words.Options{"currency": "USD"}); !errors.Is(err, n2words.ErrUnsupportedCurrency) {
		t.Errorf("currency code error = %v; want ErrUnsupportedCurrency", err)
	}
	if _, err := n2words.Cardinal("1e30", "de-DE"); !errors.Is(err, n2words.ErrOutOfRange) {
		t.Errorf("range error = %v; want ErrOutOfRange", err)
	}
}

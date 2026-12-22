package n2words

import (
	"errors"
	"strings"
	"testing"

	_ "github.com/junglerider/utils/n2words/locales/it"
)

func TestItalianITCardinal(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  string
	}{
		{"0", "zero"},
		{"21", "ventuno"},
		{"28", "ventotto"},
		{"103", "centotré"},
		{"180", "centottanta"},
		{"1003", "milletré"},
		{"23000", "ventitremila"},
		{"21747", "ventunomilasettecentoquarantasette"},
		{"1000001", "un milione e uno"},
		{"1002003", "un milione duemila e tre"},
		{"23", "ventitré"},
		{"-17.42", "meno diciassette virgola quarantadue"},
		{"0.007", "zero virgola zero zero sette"},
	} {
		got, err := Cardinal(tt.value, "it")
		if err != nil {
			t.Fatalf("Cardinal(%q, it) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("Cardinal(%q, it) = %q; want %q", tt.value, got, tt.want)
		}
	}
	if got, err := Cardinal("42", "IT_it"); err != nil || got != "quarantadue" {
		t.Errorf("Cardinal(42, IT_it) = %q, %v; want quarantadue", got, err)
	}
}

func TestItalianITOrdinal(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  string
	}{
		{"1", "primo"},
		{"10", "decimo"},
		{"11", "undicesimo"},
		{"18", "diciottesimo"},
		{"21", "ventunesimo"},
		{"23", "ventitreesimo"},
		{"100", "centesimo"},
		{"1000", "millesimo"},
		{"2000", "duemillesimo"},
		{"1000000", "milionesimo"},
		{"2000000", "duemilionesimo"},
		{"1000001", "un milione e unesimo"},
		{"1001000000", "un miliardo milionesimo"},
	} {
		got, err := Ordinal(tt.value, "it-IT")
		if err != nil {
			t.Fatalf("Ordinal(%q, it-IT) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("Ordinal(%q, it-IT) = %q; want %q", tt.value, got, tt.want)
		}
	}
}

func TestItalianITCurrency(t *testing.T) {
	for _, tt := range []struct {
		value   string
		options Options
		want    string
	}{
		{"0", nil, "zero euro"},
		{"1", nil, "un euro"},
		{"0.01", nil, "un centesimo"},
		{"42.5", nil, "quarantadue euro e cinquanta centesimi"},
		{"1000000", nil, "un milione di euro"},
		{"1.01", Options{"and": "false"}, "un euro un centesimo"},
		{"-0.5", nil, "meno cinquanta centesimi"},
	} {
		got, err := CurrencyWithOptions(tt.value, "it", tt.options)
		if err != nil {
			t.Fatalf("CurrencyWithOptions(%q, it) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("CurrencyWithOptions(%q, it) = %q; want %q", tt.value, got, tt.want)
		}
	}
	if _, err := CurrencyWithOptions("1", "it", Options{"currency": "USD"}); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Errorf("unsupported currency error = %v; want ErrUnsupportedCurrency", err)
	}
	if _, err := Cardinal("1"+strings.Repeat("0", 66), "it"); !errors.Is(err, ErrOutOfRange) {
		t.Errorf("Italian cardinal at range limit error = %v; want ErrOutOfRange", err)
	}
}

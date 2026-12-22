package n2words

import (
	"errors"
	"strings"
	"testing"

	_ "github.com/junglerider/utils/n2words/locales/es"
	_ "github.com/junglerider/utils/n2words/locales/fr"
)

func TestSpanishESCardinal(t *testing.T) {
	tests := []struct {
		value   string
		options Options
		want    string
	}{
		{"21", nil, "veintiuno"},
		{"31", nil, "treinta y uno"},
		{"100", nil, "cien"},
		{"101", nil, "ciento uno"},
		{"500", nil, "quinientos"},
		{"1000000", nil, "un millón"},
		{"1000000000", nil, "mil millones"},
		{"-17.42", nil, "menos diecisiete punto cuarenta y dos"},
		{"0.007", nil, "cero punto cero cero siete"},
		{"21", Options{"gender": "feminine"}, "veintiuna"},
		{"200", Options{"gender": "feminine"}, "doscientas"},
	}
	for _, tt := range tests {
		got, err := CardinalWithOptions(tt.value, "es-ES", tt.options)
		if err != nil {
			t.Fatalf("CardinalWithOptions(%q) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("CardinalWithOptions(%q) = %q; want %q", tt.value, got, tt.want)
		}
	}
}

func TestSpanishESOrdinal(t *testing.T) {
	for _, tt := range []struct {
		value   string
		options Options
		want    string
	}{
		{"1", nil, "primero"},
		{"21", nil, "vigesimoprimero"},
		{"31", Options{"gender": "feminine"}, "trigésima primera"},
		{"1000", nil, "milésimo"},
		{"2000", nil, "dosmilésimo"},
		{"1000000", nil, "millonésimo"},
		{"2500000", nil, "dosmillonésimo quinientosmilésimo"},
	} {
		got, err := OrdinalWithOptions(tt.value, "es-ES", tt.options)
		if err != nil {
			t.Fatalf("OrdinalWithOptions(%q) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("OrdinalWithOptions(%q) = %q; want %q", tt.value, got, tt.want)
		}
	}
}

func TestSpanishESCurrencyAndOptions(t *testing.T) {
	for _, tt := range []struct {
		value   string
		options Options
		want    string
	}{
		{"1", nil, "un euro"},
		{"0", nil, "cero euros"},
		{"42.5", nil, "cuarenta y dos euros con cincuenta céntimos"},
		{"-0.01", nil, "menos un céntimo"},
		{"1000000", nil, "un millón de euros"},
		{"1.500", Options{"currency": "USD"}, "un dólar con cincuenta centavos"},
		{"42.5", Options{"and": "false"}, "cuarenta y dos euros cincuenta céntimos"},
	} {
		got, err := CurrencyWithOptions(tt.value, "es-ES", tt.options)
		if err != nil {
			t.Fatalf("CurrencyWithOptions(%q) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("CurrencyWithOptions(%q) = %q; want %q", tt.value, got, tt.want)
		}
	}
	if _, err := CardinalWithOptions("1", "es-ES", Options{"gender": "other"}); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("invalid gender error = %v; want ErrInvalidOption", err)
	}
	if _, err := CardinalWithOptions("1", "es-ES", Options{"gender": ""}); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("empty gender error = %v; want ErrInvalidOption", err)
	}
	if _, err := Currency("1", "es-ES", CurrencyOptions{Currency: "JPY"}); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Errorf("unsupported currency error = %v; want ErrUnsupportedCurrency", err)
	}
}

func TestFrenchFRCardinal(t *testing.T) {
	for _, tt := range []struct {
		value   string
		options Options
		want    string
	}{
		{"21", nil, "vingt et un"},
		{"71", nil, "soixante et onze"},
		{"80", nil, "quatre-vingts"},
		{"81", nil, "quatre-vingt-un"},
		{"200", nil, "deux cents"},
		{"201", nil, "deux cent un"},
		{"1000000000", nil, "un milliard"},
		{"-17.42", nil, "moins dix-sept virgule quarante-deux"},
		{"0.007", nil, "zéro virgule zéro zéro sept"},
		{"21", Options{"with_hyphen_separator": "true"}, "vingt-et-un"},
		{"1900", Options{"hundred_pairing": "true"}, "dix-neuf cents"},
	} {
		got, err := CardinalWithOptions(tt.value, "fr-FR", tt.options)
		if err != nil {
			t.Fatalf("CardinalWithOptions(%q) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("CardinalWithOptions(%q) = %q; want %q", tt.value, got, tt.want)
		}
	}
}

func TestFrenchFROrdinal(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  string
	}{
		{"1", "premier"},
		{"2", "deuxième"},
		{"5", "cinquième"},
		{"9", "neuvième"},
		{"21", "vingt et unième"},
		{"80", "quatre-vingtième"},
		{"1000", "millième"},
		{"2000", "deux millième"},
		{"1000000", "millionième"},
	} {
		got, err := Ordinal(tt.value, "fr-FR")
		if err != nil {
			t.Fatalf("Ordinal(%q) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("Ordinal(%q) = %q; want %q", tt.value, got, tt.want)
		}
	}
}

func TestFrenchFRCurrencyAndOptions(t *testing.T) {
	for _, tt := range []struct {
		value   string
		options Options
		want    string
	}{
		{"0", nil, "zéro euro"},
		{"1", nil, "un euro"},
		{"42.5", nil, "quarante-deux euros et cinquante centimes"},
		{"-0.01", nil, "moins un centime"},
		{"1000000", nil, "un million d'euros"},
		{"1.500", Options{"currency": "TND"}, "un dinar et cinq cents millimes"},
		{"42.5", Options{"and": "false"}, "quarante-deux euros cinquante centimes"},
	} {
		got, err := CurrencyWithOptions(tt.value, "fr-FR", tt.options)
		if err != nil {
			t.Fatalf("CurrencyWithOptions(%q) error = %v", tt.value, err)
		}
		if got != tt.want {
			t.Errorf("CurrencyWithOptions(%q) = %q; want %q", tt.value, got, tt.want)
		}
	}
	if _, err := CurrencyWithOptions("1", "fr-FR", Options{"currency": "USD"}); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Errorf("unsupported currency error = %v; want ErrUnsupportedCurrency", err)
	}
}

func TestEuropeanLocaleLimits(t *testing.T) {
	maxSpanish := strings.Repeat("9", 30)
	if _, err := Cardinal(maxSpanish, "es-ES"); err != nil {
		t.Errorf("Spanish cardinal below limit error = %v", err)
	}
	if _, err := Cardinal("1"+strings.Repeat("0", 30), "es-ES"); !errors.Is(err, ErrOutOfRange) {
		t.Errorf("Spanish cardinal at limit error = %v; want ErrOutOfRange", err)
	}
	if _, err := Ordinal("1000000000", "es-ES"); !errors.Is(err, ErrOutOfRange) {
		t.Errorf("Spanish ordinal at limit error = %v; want ErrOutOfRange", err)
	}
	if _, err := Cardinal("1"+strings.Repeat("0", 30), "fr-FR"); !errors.Is(err, ErrOutOfRange) {
		t.Errorf("French cardinal at limit error = %v; want ErrOutOfRange", err)
	}
	for _, test := range []struct {
		value    string
		language string
		form     Form
	}{
		{"1" + strings.Repeat("0", 30), "es-ES", CurrencyForm},
		{"1" + strings.Repeat("0", 30), "fr-FR", OrdinalForm},
		{"1" + strings.Repeat("0", 30), "fr-FR", CurrencyForm},
	} {
		if _, err := Convert(test.value, test.language, test.form, nil); !errors.Is(err, ErrOutOfRange) {
			t.Errorf("%s %s at limit error = %v; want ErrOutOfRange", test.language, test.form, err)
		}
	}
}

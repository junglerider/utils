package n2words_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/junglerider/utils/n2words"
	_ "github.com/junglerider/utils/n2words/locales/de"
	_ "github.com/junglerider/utils/n2words/locales/es"
	_ "github.com/junglerider/utils/n2words/locales/fr"
	_ "github.com/junglerider/utils/n2words/locales/it"
	_ "github.com/junglerider/utils/n2words/locales/ja"
	_ "github.com/junglerider/utils/n2words/locales/ptbr"
	_ "github.com/junglerider/utils/n2words/locales/ptpt"
	_ "github.com/junglerider/utils/n2words/locales/ru"
	_ "github.com/junglerider/utils/n2words/locales/zhhanscn"
	_ "github.com/junglerider/utils/n2words/locales/zhhanttw"
)

func TestCardinal(t *testing.T) {
	tests := []struct {
		input   string
		options []n2words.CardinalOptions
		want    string
	}{
		{"0", nil, "zero"},
		{"-0", nil, "minus zero"},
		{"42", nil, "forty-two"},
		{"101", nil, "one hundred one"},
		{"1e3", nil, "one thousand"},
		{"0.007", nil, "zero point zero zero seven"},
		{"1.5e3", nil, "one thousand five hundred"},
		{"1500", []n2words.CardinalOptions{{HundredPairing: true}}, "fifteen hundred"},
		{"101", []n2words.CardinalOptions{{And: true}}, "one hundred and one"},
		{"1000001", []n2words.CardinalOptions{{And: true}}, "one million and one"},
		{
			"12345678901234567890",
			nil,
			"twelve quintillion three hundred forty-five quadrillion six hundred seventy-eight trillion nine hundred one billion two hundred thirty-four million five hundred sixty-seven thousand eight hundred ninety",
		},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := n2words.Cardinal(tt.input, "en-US", tt.options...)
			if err != nil {
				t.Fatalf("Cardinal(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Cardinal(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestOrdinal(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"1", "first"},
		{"21", "twenty-first"},
		{"100", "one hundredth"},
		{"101", "one hundred first"},
		{"1000", "one thousandth"},
		{"1001", "one thousand first"},
		{"1000000", "one millionth"},
		{"1e3", "one thousandth"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := n2words.Ordinal(tt.input, "en-US")
			if err != nil {
				t.Fatalf("Ordinal(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Ordinal(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}

	for _, input := range []string{"", "0", "-1", "1.5", "1.0", "1e-1", "1e66"} {
		t.Run("invalid_"+input, func(t *testing.T) {
			_, err := n2words.Ordinal(input, "en-US")
			if err == nil {
				t.Fatalf("Ordinal(%q) unexpectedly succeeded", input)
			}
			if input != "1e66" && !errors.Is(err, n2words.ErrInvalidOrdinal) {
				t.Errorf("Ordinal(%q) error = %v; want ErrInvalidOrdinal", input, err)
			}
			if input == "1e66" && !errors.Is(err, n2words.ErrOutOfRange) {
				t.Errorf("Ordinal(%q) error = %v; want ErrOutOfRange", input, err)
			}
		})
	}
}

func TestCurrency(t *testing.T) {
	noAnd := false
	tests := []struct {
		input   string
		options []n2words.CurrencyOptions
		want    string
	}{
		{"0", nil, "zero dollars"},
		{"1", nil, "one dollar"},
		{"0.99", nil, "ninety-nine cents"},
		{"42.50", nil, "forty-two dollars and fifty cents"},
		{"1.004", nil, "one dollar"},
		{"1.500", []n2words.CurrencyOptions{{Currency: "USD"}}, "one dollar and fifty cents"},
		{"1.500", []n2words.CurrencyOptions{{Currency: "TND"}}, "one dinar and five hundred millimes"},
		{"0.001", []n2words.CurrencyOptions{{Currency: "TND"}}, "one millime"},
		{"42.50", []n2words.CurrencyOptions{{And: &noAnd}}, "forty-two dollars fifty cents"},
		{"1", []n2words.CurrencyOptions{{Currency: "EUR"}}, "one euro"},
		{"2", []n2words.CurrencyOptions{{Currency: "GBP"}}, "two pounds"},
	}
	for _, tt := range tests {
		t.Run(tt.input+"/"+tt.want, func(t *testing.T) {
			got, err := n2words.Currency(tt.input, "en-US", tt.options...)
			if err != nil {
				t.Fatalf("Currency(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Currency(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	if _, err := n2words.Cardinal("not a number", "en-US"); !errors.Is(err, n2words.ErrInvalidNumber) {
		t.Errorf("Cardinal invalid input error = %v; want ErrInvalidNumber", err)
	}
	if _, err := n2words.Cardinal("1e66", "en-US"); !errors.Is(err, n2words.ErrOutOfRange) {
		t.Errorf("Cardinal range error = %v; want ErrOutOfRange", err)
	}
	if _, err := n2words.Cardinal("42", "xx-XX"); !errors.Is(err, n2words.ErrUnsupportedLanguage) {
		t.Errorf("Cardinal locale error = %v; want ErrUnsupportedLanguage", err)
	}
	if _, err := n2words.Cardinal("42", "id"); !errors.Is(err, n2words.ErrUnsupportedLanguage) {
		t.Errorf("Removed locale error = %v; want ErrUnsupportedLanguage", err)
	}
	if _, err := n2words.Cardinal("42", "id-ID"); !errors.Is(err, n2words.ErrUnsupportedLanguage) {
		t.Errorf("Removed locale variant error = %v; want ErrUnsupportedLanguage", err)
	}
	if _, err := n2words.Currency("1", "en-US", n2words.CurrencyOptions{Currency: "JPY"}); !errors.Is(err, n2words.ErrUnsupportedCurrency) {
		t.Errorf("Currency code error = %v; want ErrUnsupportedCurrency", err)
	}
	if _, err := n2words.Cardinal("42", "en-US", n2words.CardinalOptions{}, n2words.CardinalOptions{}); !errors.Is(err, n2words.ErrInvalidOptions) {
		t.Errorf("Cardinal options error = %v; want ErrInvalidOptions", err)
	}
}

func TestCardinalFractionRange(t *testing.T) {
	value := "0." + strings.Repeat("0", 66) + "1" + strings.Repeat("0", 66)
	if _, err := n2words.Cardinal(value, "en-US"); !errors.Is(err, n2words.ErrOutOfRange) {
		t.Errorf("Cardinal(%q) error = %v; want ErrOutOfRange", value, err)
	}
}

func TestLargestSupportedMagnitude(t *testing.T) {
	belowLimit := strings.Repeat("9", 66)
	for _, convert := range []struct {
		name string
		fn   func(string) (string, error)
	}{
		{"Cardinal", func(value string) (string, error) { return n2words.Cardinal(value, "en-US") }},
		{"Ordinal", func(value string) (string, error) { return n2words.Ordinal(value, "en-US") }},
	} {
		t.Run(convert.name, func(t *testing.T) {
			got, err := convert.fn(belowLimit)
			if err != nil {
				t.Fatalf("conversion below range limit error = %v", err)
			}
			if got == "" {
				t.Fatal("conversion below range limit returned an empty string")
			}
		})
	}
}

func TestDynamicAPIAndLanguageAlias(t *testing.T) {
	got, err := n2words.Convert("42", "EN", n2words.CardinalForm, nil)
	if err != nil || got != "forty-two" {
		t.Errorf("Convert with bare English tag = %q, %v; want %q", got, err, "forty-two")
	}
	if _, err := n2words.Convert("42.50", "en", n2words.CurrencyForm, nil); !errors.Is(err, n2words.ErrInvalidOption) {
		t.Errorf("bare English currency error = %v; want ErrInvalidOption", err)
	}
	got, err = n2words.Convert("42.50", "en", n2words.CurrencyForm, n2words.Options{"currency": "USD"})
	if err != nil || got != "forty-two dollars and fifty cents" {
		t.Errorf("Convert English currency = %q, %v; want default English amount", got, err)
	}
	if _, err := n2words.Convert("42", "en-US", n2words.Form("unknown"), nil); !errors.Is(err, n2words.ErrUnsupportedForm) {
		t.Errorf("unknown form error = %v; want ErrUnsupportedForm", err)
	}
}

func TestLocaleCardinalRouting(t *testing.T) {
	tests := []struct {
		language string
		want     string
	}{
		{"de", "zweiundvierzig"},
		{"en", "forty-two"},
		{"es", "cuarenta y dos"},
		{"fr", "quarante-deux"},
		{"it", "quarantadue"},
		{"ja", "四十二"},
		{"ru", "сорок два"},
		{"pt-BR", "quarenta e dois"},
		{"pt-PT", "quarenta e dois"},
		{"zh-Hans-CN", "肆拾贰"},
		{"zh-Hant-TW", "肆拾貳"},
	}
	for _, tt := range tests {
		t.Run(tt.language, func(t *testing.T) {
			got, err := n2words.Cardinal("42", tt.language)
			if err != nil {
				t.Fatalf("Cardinal(42, %q) error = %v", tt.language, err)
			}
			if got != tt.want {
				t.Errorf("Cardinal(42, %q) = %q; want %q", tt.language, got, tt.want)
			}
		})
	}
}

func TestAmbiguousLanguageTagsRequireVariants(t *testing.T) {
	for _, language := range []string{"pt", "zh"} {
		t.Run(language, func(t *testing.T) {
			if _, err := n2words.Cardinal("42", language); !errors.Is(err, n2words.ErrUnsupportedLanguage) {
				t.Errorf("Cardinal(42, %q) error = %v; want ErrUnsupportedLanguage", language, err)
			}
		})
	}
}

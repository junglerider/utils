package n2words_test

import (
	"errors"
	"testing"

	"github.com/junglerider/utils/n2words"
	_ "github.com/junglerider/utils/n2words/locales/ptbr"
	_ "github.com/junglerider/utils/n2words/locales/ptpt"
	_ "github.com/junglerider/utils/n2words/locales/ru"
)

func TestRussianLocaleForms(t *testing.T) {
	tests := []struct {
		form  n2words.Form
		input string
		opts  n2words.Options
		want  string
	}{
		{n2words.CardinalForm, "21", nil, "двадцать один"},
		{n2words.CardinalForm, "1000", nil, "одна тысяча"},
		{n2words.CardinalForm, "2000", nil, "две тысячи"},
		{n2words.CardinalForm, "1000000", nil, "один миллион"},
		{n2words.CardinalForm, "21", n2words.Options{"gender": "feminine"}, "двадцать одна"},
		{n2words.CardinalForm, "-1.07", nil, "минус один запятая ноль семь"},
		{n2words.OrdinalForm, "42", nil, "сорок второй"},
		{n2words.OrdinalForm, "2000", nil, "двухтысячный"},
		{n2words.CurrencyForm, "42.50", nil, "сорок два рубля и пятьдесят копеек"},
		{n2words.CurrencyForm, "1.01", nil, "один рубль и одна копейка"},
		{n2words.CurrencyForm, "5.02", n2words.Options{"and": "false"}, "пять рублей две копейки"},
		{n2words.CurrencyForm, "-0.01", nil, "минус одна копейка"},
	}
	for _, tt := range tests {
		t.Run(string(tt.form)+"/"+tt.input, func(t *testing.T) {
			got, err := n2words.Convert(tt.input, "ru-RU", tt.form, tt.opts)
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Convert() = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestBrazilianPortugueseLocaleForms(t *testing.T) {
	tests := []struct {
		form  n2words.Form
		input string
		opts  n2words.Options
		want  string
	}{
		{n2words.CardinalForm, "21", nil, "vinte e um"},
		{n2words.CardinalForm, "100", nil, "cem"},
		{n2words.CardinalForm, "101", nil, "cento e um"},
		{n2words.CardinalForm, "1100", nil, "mil e cem"},
		{n2words.CardinalForm, "1000001", nil, "um milhão e um"},
		{n2words.CardinalForm, "-17.42", nil, "menos dezessete vírgula quarenta e dois"},
		{n2words.OrdinalForm, "21", nil, "vigésimo primeiro"},
		{n2words.OrdinalForm, "2000", nil, "segundo milésimo"},
		{n2words.CurrencyForm, "42.50", nil, "quarenta e dois reais e cinquenta centavos"},
		{n2words.CurrencyForm, "42.50", n2words.Options{"currency": "USD"}, "quarenta e dois dólares e cinquenta centavos"},
		{n2words.CurrencyForm, "1.999", nil, "um real e noventa e nove centavos"},
		{n2words.CurrencyForm, "1", n2words.Options{"currency": "JPY"}, "um iene"},
	}
	for _, tt := range tests {
		t.Run(string(tt.form)+"/"+tt.input, func(t *testing.T) {
			got, err := n2words.Convert(tt.input, "pt-BR", tt.form, tt.opts)
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Convert() = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestEuropeanPortugueseLocaleForms(t *testing.T) {
	tests := []struct {
		form  n2words.Form
		input string
		opts  n2words.Options
		want  string
	}{
		{n2words.CardinalForm, "21", nil, "vinte e um"},
		{n2words.CardinalForm, "100", nil, "cem"},
		{n2words.CardinalForm, "1800", nil, "mil e oitocentos"},
		{n2words.CardinalForm, "1801", nil, "mil oitocentos e um"},
		{n2words.CardinalForm, "1000000000", nil, "mil milhões"},
		{n2words.CardinalForm, "1500000000", nil, "mil e quinhentos milhões"},
		{n2words.OrdinalForm, "21", nil, "vigésimo primeiro"},
		{n2words.OrdinalForm, "1000000000", nil, "mil milionésimo"},
		{n2words.CurrencyForm, "42.50", nil, "quarenta e dois euros e cinquenta cêntimos"},
		{n2words.CurrencyForm, "0.01", nil, "um cêntimo"},
		{n2words.CurrencyForm, "1000000", nil, "um milhão de euros"},
	}
	for _, tt := range tests {
		t.Run(string(tt.form)+"/"+tt.input, func(t *testing.T) {
			got, err := n2words.Convert(tt.input, "pt-PT", tt.form, tt.opts)
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Convert() = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestRussianAndPortugueseLocaleLimitsAndOptions(t *testing.T) {
	for _, tc := range []struct {
		locale string
		form   n2words.Form
		input  string
	}{
		{"ru-RU", n2words.CardinalForm, "1e33"},
		{"ru-RU", n2words.OrdinalForm, "1e33"},
		{"ru-RU", n2words.CurrencyForm, "1e33"},
		{"pt-BR", n2words.CardinalForm, "1e27"},
		{"pt-BR", n2words.OrdinalForm, "1e24"},
		{"pt-BR", n2words.CurrencyForm, "1e27"},
		{"pt-PT", n2words.CardinalForm, "1e30"},
		{"pt-PT", n2words.OrdinalForm, "1e21"},
		{"pt-PT", n2words.CurrencyForm, "1e30"},
	} {
		t.Run(tc.locale+"/"+string(tc.form), func(t *testing.T) {
			_, err := n2words.Convert(tc.input, tc.locale, tc.form, nil)
			if !errors.Is(err, n2words.ErrOutOfRange) {
				t.Errorf("Convert() error = %v; want ErrOutOfRange", err)
			}
		})
	}

	for _, tc := range []struct {
		locale string
		form   n2words.Form
		opts   n2words.Options
	}{
		{"ru-RU", n2words.CardinalForm, n2words.Options{"gender": "neutral"}},
		{"pt-BR", n2words.CurrencyForm, n2words.Options{"currency": "JPY", "and": "sometimes"}},
		{"pt-PT", n2words.CurrencyForm, n2words.Options{"currency": "USD"}},
	} {
		_, err := n2words.Convert("1", tc.locale, tc.form, tc.opts)
		if err == nil {
			t.Errorf("%s %s options unexpectedly succeeded", tc.locale, tc.form)
		}
	}
	if _, err := n2words.Convert("0.01", "pt-BR", n2words.CurrencyForm, n2words.Options{"currency": "JPY"}); err == nil {
		t.Error("fractional JPY unexpectedly succeeded")
	}
}

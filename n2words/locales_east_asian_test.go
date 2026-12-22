package n2words

import (
	"errors"
	"strings"
	"testing"

	_ "github.com/junglerider/utils/n2words/locales/ja"
	_ "github.com/junglerider/utils/n2words/locales/zhhanscn"
	_ "github.com/junglerider/utils/n2words/locales/zhhanttw"
)

func TestJapaneseBackend(t *testing.T) {
	tests := []struct {
		form  Form
		input string
		want  string
	}{
		{CardinalForm, "42", "四十二"},
		{CardinalForm, "-17.042", "マイナス十七点零四二"},
		{CardinalForm, "100000001", "一億一"},
		{OrdinalForm, "42", "第四十二"},
		{OrdinalForm, "10000", "第一万"},
		{CurrencyForm, "0", "零円"},
		{CurrencyForm, "-10000", "マイナス一万円"},
		{CurrencyForm, "1.009", "一円"},
	}
	for _, tt := range tests {
		t.Run(string(tt.form)+"/"+tt.input, func(t *testing.T) {
			got, err := Convert(tt.input, "ja-JP", tt.form, nil)
			if err != nil {
				t.Fatalf("Convert(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Convert(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}

	if _, err := Currency("1.01", "ja-JP"); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("fractional JPY error = %v; want ErrInvalidOption", err)
	}
	if _, err := Currency("1", "ja-JP", CurrencyOptions{Currency: "CNY"}); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Errorf("unsupported JPY currency error = %v; want ErrUnsupportedCurrency", err)
	}
	if _, err := CardinalWithOptions("1", "ja-JP", Options{"formal": "false"}); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("unknown Japanese option error = %v; want ErrInvalidOption", err)
	}

	maximum := strings.Repeat("9", 72)
	if _, err := Cardinal(maximum, "ja-JP"); err != nil {
		t.Errorf("largest supported Japanese magnitude error = %v", err)
	}
	if _, err := Cardinal("1e72", "ja-JP"); !errors.Is(err, ErrOutOfRange) {
		t.Errorf("Japanese limit error = %v; want ErrOutOfRange", err)
	}
}

func TestSimplifiedChineseBackend(t *testing.T) {
	tests := []struct {
		form  Form
		input string
		want  string
		opts  Options
	}{
		{CardinalForm, "17.42", "壹拾柒点肆贰", nil},
		{CardinalForm, "-1001000", "负壹佰万零壹仟", nil},
		{CardinalForm, "17", "一十七", Options{"formal": "false"}},
		{OrdinalForm, "21", "第贰拾壹", nil},
		{OrdinalForm, "101", "第一百零一", Options{"formal": "false"}},
		{CurrencyForm, "42.5", "肆拾贰圆伍角整", nil},
		{CurrencyForm, "0.05", "伍分", nil},
		{CurrencyForm, "1.01", "壹圆零壹分", nil},
		{CurrencyForm, "0", "零元整", Options{"formal": "false"}},
		{CurrencyForm, "1.009", "壹圆整", nil},
	}
	for _, tt := range tests {
		t.Run(string(tt.form)+"/"+tt.input, func(t *testing.T) {
			got, err := Convert(tt.input, "zh-Hans-CN", tt.form, tt.opts)
			if err != nil {
				t.Fatalf("Convert(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Convert(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
	if _, err := CardinalWithOptions("1", "zh-Hans-CN", Options{"formal": "yes"}); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("invalid formal option error = %v; want ErrInvalidOption", err)
	}
	if _, err := Currency("1", "zh-Hans-CN", CurrencyOptions{Currency: "TWD"}); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Errorf("unsupported CNY currency error = %v; want ErrUnsupportedCurrency", err)
	}
	assertChineseRange(t, "zh-Hans-CN")
}

func TestTraditionalChineseBackend(t *testing.T) {
	tests := []struct {
		form  Form
		input string
		want  string
		opts  Options
	}{
		{CardinalForm, "17.42", "壹拾柒點肆貳", nil},
		{CardinalForm, "-1001000", "負壹佰萬零壹仟", nil},
		{CardinalForm, "101000000", "一億零一百萬", Options{"formal": "false"}},
		{OrdinalForm, "21", "第貳拾壹", nil},
		{OrdinalForm, "10000", "第一萬", Options{"formal": "false"}},
		{CurrencyForm, "42.5", "肆拾貳圓伍角整", nil},
		{CurrencyForm, "0.05", "伍分", nil},
		{CurrencyForm, "1.01", "壹圓零壹分", nil},
		{CurrencyForm, "0", "零元整", Options{"formal": "false"}},
		{CurrencyForm, "1.009", "壹圓整", nil},
	}
	for _, tt := range tests {
		t.Run(string(tt.form)+"/"+tt.input, func(t *testing.T) {
			got, err := Convert(tt.input, "zh-Hant-TW", tt.form, tt.opts)
			if err != nil {
				t.Fatalf("Convert(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Convert(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
	if _, err := Currency("1", "zh-Hant-TW", CurrencyOptions{Currency: "CNY"}); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Errorf("unsupported TWD currency error = %v; want ErrUnsupportedCurrency", err)
	}
	assertChineseRange(t, "zh-Hant-TW")
}

func assertChineseRange(t *testing.T, language string) {
	t.Helper()
	if _, err := Cardinal("9999999999999999", language); err != nil {
		t.Errorf("largest supported %s magnitude error = %v", language, err)
	}
	if _, err := Cardinal("1e16", language); !errors.Is(err, ErrOutOfRange) {
		t.Errorf("%s limit error = %v; want ErrOutOfRange", language, err)
	}
}

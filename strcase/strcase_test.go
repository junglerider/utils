package strcase_test

import (
	"reflect"
	"testing"

	"github.com/junglerider/utils/strcase"
)

// TestConversions checks all case styles across representative inputs.
func TestConversions(t *testing.T) {
	tests := []struct {
		input, camel, snake, kebab, lower, start, upper string
	}{
		{"", "", "", "", "", "", ""},
		{"--Foo-Bar__", "fooBar", "foo_bar", "foo-bar", "foo bar", "Foo Bar", "FOO BAR"},
		{"XMLHttpRequest", "xmlHttpRequest", "xml_http_request", "xml-http-request", "xml http request", "XML Http Request", "XML HTTP REQUEST"},
		{"fooBAR99baz", "fooBar99Baz", "foo_bar_99_baz", "foo-bar-99-baz", "foo bar 99 baz", "Foo BAR 99 Baz", "FOO BAR 99 BAZ"},
		{"21st 22nd 3rd 4th 11th", "21st22nd3rd4th11Th", "21st_22nd_3rd_4th_11_th", "21st-22nd-3rd-4th-11-th", "21st 22nd 3rd 4th 11 th", "21st 22nd 3rd 4th 11 Th", "21ST 22ND 3RD 4TH 11 TH"},
		{"déjà Straße Æther Œuvre", "dejaStrasseAetherOeuvre", "deja_strasse_aether_oeuvre", "deja-strasse-aether-oeuvre", "deja strasse aether oeuvre", "Deja Strasse Aether Oeuvre", "DEJA STRASSE AETHER OEUVRE"},
		{"Ĳ ĳ", "ijIj", "ij_ij", "ij-ij", "ij ij", "IJ Ij", "IJ IJ"},
		{"rock’n’roll cafe\u0301", "rocknrollCafe", "rocknroll_cafe", "rocknroll-cafe", "rocknroll cafe", "Rocknroll Cafe", "ROCKNROLL CAFE"},
		{"foo ŉand", "fooNand", "foo_nand", "foo-nand", "foo nand", "Foo Nand", "FOO NAND"},
		{"ПриветМир ΟΣ", "приветмирΟς", "приветмир_ος", "приветмир-ος", "приветмир ος", "ПриветМир ΟΣ", "ПРИВЕТМИР ΟΣ"},
		{"ΟΣΑ Σ", "οσαΣ", "οσα_σ", "οσα-σ", "οσα σ", "ΟΣΑ Σ", "ΟΣΑ Σ"},
		{"A️Σ️B A️Σ️", "a️σ️bA️ς️", "a️σ️b_a️ς️", "a️σ️b-a️ς️", "a️σ️b a️ς️", "A️Σ️B A️Σ️", "A️Σ️B A️Σ️"},
		{"😃👨‍👩‍👧‍👦 flag🇺🇸", "😃👨‍👩‍👧‍👦Flag🇺🇸", "😃_👨‍👩‍👧‍👦_flag_🇺🇸", "😃-👨‍👩‍👧‍👦-flag-🇺🇸", "😃 👨‍👩‍👧‍👦 flag 🇺🇸", "😃 👨‍👩‍👧‍👦 Flag 🇺🇸", "😃 👨‍👩‍👧‍👦 FLAG 🇺🇸"},
		{"👩‍🇺🇸 ok", "👩‍🇺🇸Ok", "👩‍🇺🇸_ok", "👩‍🇺🇸-ok", "👩‍🇺🇸 ok", "👩‍🇺🇸 Ok", "👩‍🇺🇸 OK"},
		{"foo ✌️‍b", "foo✌️‍B", "foo_✌️‍b", "foo-✌️‍b", "foo ✌️‍b", "Foo ✌️‍B", "FOO ✌️‍B"},
		{"™🏻🏻‍st", "™🏻🏻‍sT", "™_🏻🏻‍s_t", "™-🏻🏻‍s-t", "™ 🏻🏻‍s t", "™ 🏻🏻‍s T", "™ 🏻🏻‍S T"},
		{"ﬃ and ᾀ", "ﬃAndἈΙ", "ﬃ_and_ᾀ", "ﬃ-and-ᾀ", "ﬃ and ᾀ", "FFI And ἈΙ", "FFI AND ἈΙ"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			for _, conversion := range []struct {
				name string
				fn   func(string) string
				want string
			}{
				{"CamelCase", strcase.CamelCase, tt.camel},
				{"SnakeCase", strcase.SnakeCase, tt.snake},
				{"KebabCase", strcase.KebabCase, tt.kebab},
				{"LowerCase", strcase.LowerCase, tt.lower},
				{"StartCase", strcase.StartCase, tt.start},
				{"UpperCase", strcase.UpperCase, tt.upper},
			} {
				if got := conversion.fn(tt.input); got != conversion.want {
					t.Errorf("%s(%q) = %q; want %q", conversion.name, tt.input, got, conversion.want)
				}
			}
		})
	}
}

// TestWords checks word boundaries without case-conversion preprocessing.
func TestWords(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{"", []string{}},
		{"-- & --", []string{}},
		{"fred, barney, & pebbles", []string{"fred", "barney", "pebbles"}},
		{"déjà Straße Æther", []string{"déjà", "Straße", "Æther"}},
		{"don't they're she's WE'RE I'M", []string{"don't", "they're", "she's", "WE'RE", "I'M"}},
		{"she’s élève’sDéjà rock’n’roll", []string{"she’s", "élève’s", "Déjà", "rock", "n", "roll"}},
		{"he'sThere FOO'SBar", []string{"he's", "There", "FOO'S", "Bar"}},
		{"don'tStop foo'S WHATEVER's", []string{"don't", "Stop", "foo", "S", "WHATEVER", "s"}},
		{"he'sx FOO'Sx", []string{"he", "sx", "FOO", "Sx"}},
		{"a\u0301b élèveDéjà", []string{"a\u0301b", "élève", "Déjà"}},
		{"21st 11th 99TH", []string{"21st", "11", "th", "99TH"}},
		{"zero 0th 13th 24TH", []string{"zero", "0th", "13", "th", "24TH"}},
		{"👨‍👩‍👧‍👦 flag🇺🇸", []string{"👨‍👩‍👧‍👦", "flag", "🇺🇸"}},
		{"👩‍🇺🇸 ok", []string{"👩‍🇺🇸", "ok"}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := strcase.Words(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Words(%q) = %#v; want %#v", tt.input, got, tt.want)
			}
		})
	}
}

// TestInvalidUTF8 checks replacement of invalid UTF-8 bytes.
func TestInvalidUTF8(t *testing.T) {
	if got := strcase.SnakeCase("a\xffb"); got != "a�b" {
		t.Errorf("SnakeCase(invalid UTF-8) = %q", got)
	}
	if got := strcase.Words("a\xffb"); !reflect.DeepEqual(got, []string{"a�b"}) {
		t.Errorf("Words(invalid UTF-8) = %#v", got)
	}
}

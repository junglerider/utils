package duration_test

import (
	"errors"
	"fmt"
	"log"
	"math"
	"testing"
	"time"

	"junglerider/utils/duration"
)

// TestParse covers the default locale, compound inputs, and permissive syntax.
func TestParse(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{"100ms", 100},
		{"1µs", 0.001},
		{"1ns", 0.000001},
		{"2 HOURS 30 mins", 9000000},
		{"1d 2h", 93600000},
		{"2w", 1209600000},
		{"1mo", 2629800000},
		{"1y", 31557600000},
		{"1h30", 5400000},
		{"3d 1h 15", 263700000},
		{"1:30", 90000},
		{"1:02:03.004", 3723004},
		{"1:30 h", 5400000},
		{"27,681 ns", 0.027681},
		{"1_2_3s", 123000},
		{"duration: 1h:20min", 4800000},
		{"2h -30m", 9000000},
		{" -1hr 40mins", -6000000},
		{"2e3s", 2000000},
		{".5s", 500},
		{"5. seconds", 5000},
		{"20", 20},
		{"00:00", 0},
		{"1unknown 5s", 5000},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := duration.Parse(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if diff := math.Abs(got.Milliseconds() - tt.want); diff > math.Max(1, math.Abs(tt.want))*1e-14 {
				t.Errorf("Parse(%q) = %.15g ms; want %.15g ms", tt.input, got.Milliseconds(), tt.want)
			}
		})
	}
}

// TestInvalid checks inputs without recognizable numeric duration components.
func TestInvalid(t *testing.T) {
	for _, input := range []string{"", "abc", "1mango", "1constructor", "1μs"} {
		if _, err := duration.Parse(input); !errors.Is(err, duration.ErrInvalid) {
			t.Errorf("Parse(%q) error = %v; want ErrInvalid", input, err)
		}
	}
}

// TestValues checks unit formatting, unitless interpretation, and errors.
func TestValues(t *testing.T) {
	locale, err := duration.LocaleFor("en")
	if err != nil {
		t.Fatal(err)
	}
	p, err := duration.NewParser(locale)
	if err != nil {
		t.Fatal(err)
	}
	value, err := p.ParseWithUnit("2", "hours")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := value.In("MINS"); err != nil || got != 120 {
		t.Errorf("In(MINS) = %v, %v; want 120", got, err)
	}
	if _, err := value.In("unknown"); !errors.Is(err, duration.ErrUnit) {
		t.Errorf("In(unknown) error = %v; want ErrUnit", err)
	}
	if _, err := p.ParseWithUnit("2h", "unknown"); !errors.Is(err, duration.ErrUnit) {
		t.Errorf("ParseWithUnit(unknown) error = %v; want ErrUnit", err)
	}
}

// TestAsDuration checks nanosecond rounding and representable-range checks.
func TestAsDuration(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  time.Duration
	}{
		{"1h30", 90 * time.Minute},
		{"0.49ns", 0},
		{"0.5ns", time.Nanosecond},
		{"-0.5ns", -time.Nanosecond},
		{"-1.6ns", -2 * time.Nanosecond},
	} {
		value, err := duration.Parse(tt.input)
		if err != nil {
			t.Fatal(err)
		}
		got, err := value.AsDuration()
		if err != nil || got != tt.want {
			t.Errorf("Parse(%q).AsDuration() = %v, %v; want %v", tt.input, got, err, tt.want)
		}
	}
	for _, input := range []string{"293y", "-293y", "1e309ms"} {
		value, err := duration.Parse(input)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := value.AsDuration(); !errors.Is(err, duration.ErrOverflow) {
			t.Errorf("Parse(%q).AsDuration() error = %v; want ErrOverflow", input, err)
		}
	}
}

// TestLocales checks every bundled locale and its numeric conventions.
func TestLocales(t *testing.T) {
	tests := []struct {
		locale, input string
		want          float64
	}{
		{"en", "1 hour 20 minutes", 4800000},
		{"de", "1,5 stunde", 5400000},
		{"es", "1 hora 20 minutos", 4800000},
		{"fr", "1,5 heure", 5400000},
		{"it", "1,5 ora 2 minuti", 5520000},
		{"ja", "1時間30分", 5400000},
		{"pt", "2 meses", 5259600000},
		{"ru", "1 час 30 мин", 5400000},
		{"zh", "2小时30分钟", 9000000},
	}
	for _, tt := range tests {
		t.Run(tt.locale, func(t *testing.T) {
			locale, err := duration.LocaleFor(tt.locale)
			if err != nil {
				t.Fatal(err)
			}
			p, err := duration.NewParser(locale)
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.Parse(tt.input)
			if err != nil || got.Milliseconds() != tt.want {
				t.Errorf("Parse(%q) = %v ms, %v; want %v", tt.input, got.Milliseconds(), err, tt.want)
			}
		})
	}
}

// TestCustomLocale checks custom unit inference and configuration isolation.
func TestCustomLocale(t *testing.T) {
	locale := duration.Locale{
		Decimal: '.',
		Units: []duration.Unit{
			{Names: []string{"s"}, Milliseconds: 1000},
			{Names: []string{"tick"}, Milliseconds: 500},
		},
	}
	p, err := duration.NewParser(locale)
	if err != nil {
		t.Fatal(err)
	}
	locale.Units[0].Names[0] = "changed"
	locale.Units[0].Milliseconds = 1
	value, err := p.Parse("1s2")
	if err != nil || value.Milliseconds() != 2000 {
		t.Errorf("Parse(1s2) = %v ms, %v; want 2000", value.Milliseconds(), err)
	}
	if got, err := value.In("s"); err != nil || got != 2 {
		t.Errorf("In(s) = %v, %v; want 2", got, err)
	}
	if _, err := p.Parse("2"); !errors.Is(err, duration.ErrInvalid) {
		t.Errorf("Parse(2) error = %v; want ErrInvalid", err)
	}
}

// TestCustomUnicodeUnits checks full Unicode case mapping for unit names.
func TestCustomUnicodeUnits(t *testing.T) {
	locale := duration.Locale{
		Decimal: '.',
		Units: []duration.Unit{
			{Names: []string{"ος"}, Milliseconds: 1000},
			{Names: []string{"i\u0307"}, Milliseconds: 500},
		},
	}
	p, err := duration.NewParser(locale)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		input string
		want  float64
	}{
		{"2ΟΣ", 2000},
		{"2İ", 1000},
	} {
		value, err := p.Parse(tt.input)
		if err != nil || value.Milliseconds() != tt.want {
			t.Errorf("Parse(%q) = %v ms, %v; want %v", tt.input, value.Milliseconds(), err, tt.want)
		}
	}
}

// TestInvalidConfiguration checks locale and unit validation.
func TestInvalidConfiguration(t *testing.T) {
	if _, err := duration.LocaleFor("xx"); err == nil {
		t.Error("LocaleFor(xx) unexpectedly succeeded")
	}
	if _, err := duration.LocaleFor("id"); err == nil {
		t.Error("LocaleFor(id) unexpectedly succeeded")
	}
	for _, locale := range []duration.Locale{
		{},
		{Decimal: '.'},
		{Decimal: '.', Units: []duration.Unit{{Names: []string{"s"}, Milliseconds: 0}}},
		{Decimal: '.', Units: []duration.Unit{{Names: []string{"s"}, Milliseconds: math.Inf(1)}}},
		{Decimal: '.', Units: []duration.Unit{{Names: []string{"s"}, Milliseconds: math.NaN()}}},
		{Decimal: '.', Units: []duration.Unit{{Names: []string{""}, Milliseconds: 1}}},
		{Decimal: '.', Units: []duration.Unit{{Names: []string{"s", "S"}, Milliseconds: 1}}},
	} {
		if _, err := duration.NewParser(locale); err == nil {
			t.Errorf("NewParser(%+v) unexpectedly succeeded", locale)
		}
	}
}

// ExampleParse demonstrates parsing and checked conversion to time.Duration.
func ExampleParse() {
	value, err := duration.Parse("1h30")
	if err != nil {
		log.Fatal(err)
	}
	result, err := value.AsDuration()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
	// Output: 1h30m0s
}

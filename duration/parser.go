package duration

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/junglerider/utils/internal/unicodecase"
)

var numberPattern = regexp.MustCompile(`[0-9]+(:[0-9]+){1,2}(\.[0-9]*)?|([0-9]+(\.[0-9]*)?|\.[0-9]+)([eE][-+]?[0-9]+)?`)

// Parser parses durations using a fixed locale and ordered set of units.
// Its configuration is copied on construction and is safe for concurrent use.
type Parser struct {
	units       map[string]float64
	order       []float64
	decimal     rune
	group       string
	placeholder string
}

// NewParser creates a parser from locale. Unit names must be distinct and
// their millisecond values must be finite and positive. The decimal separator
// must be nonzero. Unit order determines inference of missing units.
func NewParser(locale Locale) (*Parser, error) {
	if locale.Decimal == 0 {
		return nil, errors.New("duration: decimal separator is required")
	}
	if len(locale.Units) == 0 {
		return nil, errors.New("duration: at least one unit is required")
	}
	p := &Parser{
		units:       make(map[string]float64),
		decimal:     locale.Decimal,
		group:       locale.Group,
		placeholder: locale.Placeholder,
	}
	for _, unit := range locale.Units {
		if len(unit.Names) == 0 || unit.Milliseconds <= 0 ||
			math.IsInf(unit.Milliseconds, 0) || math.IsNaN(unit.Milliseconds) {
			return nil, errors.New("duration: units must have names and finite positive values")
		}
		for _, name := range unit.Names {
			name = unicodecase.Lower(name)
			if name == "" {
				return nil, errors.New("duration: unit name must not be empty")
			}
			if _, exists := p.units[name]; exists {
				return nil, fmt.Errorf("duration: duplicate unit %q", name)
			}
			p.units[name] = unit.Milliseconds
			p.order = append(p.order, unit.Milliseconds)
		}
	}
	return p, nil
}

// Parse parses s using the default English locale and milliseconds for
// numbers without units. Unrecognized text is skipped; ErrInvalid is returned
// if no duration component is recognized.
func Parse(s string) (Value, error) {
	locale, err := LocaleFor("en")
	if err != nil {
		return Value{}, err
	}
	p, err := NewParser(locale)
	if err != nil {
		return Value{}, err
	}
	return p.Parse(s)
}

// Parse parses s with p's locale and uses milliseconds for bare numbers.
func (p *Parser) Parse(s string) (Value, error) {
	defaultUnit, _ := lookup(p.units, "ms")
	return p.parse(s, defaultUnit)
}

// ParseWithUnit parses s using unit as the default for a bare number without
// a preceding component. It returns ErrUnit if unit is not in the locale.
// Use Value.In to obtain the result in that unit.
func (p *Parser) ParseWithUnit(s, unit string) (Value, error) {
	defaultUnit, ok := lookup(p.units, unit)
	if !ok {
		return Value{}, fmt.Errorf("%w: %q", ErrUnit, unit)
	}
	return p.parse(s, defaultUnit)
}

// parse scans s using defaultUnit for the first unqualified component.
func (p *Parser) parse(s string, defaultUnit float64) (Value, error) {
	text := p.normalize(s)
	var total, previous float64
	found := false
	for pos := 0; pos < len(text); {
		match := numberPattern.FindStringIndex(text[pos:])
		if match == nil {
			break
		}
		start, end := pos+match[0], pos+match[1]
		number := text[start:end]
		end = skipSpace(text, end)
		nameEnd := end
		for count := 0; nameEnd < len(text) && count < 14; count++ {
			r, size := utf8.DecodeRuneInString(text[nameEnd:])
			if !unicode.IsLetter(r) {
				break
			}
			nameEnd += size
		}
		name := text[end:nameEnd]
		pos = nameEnd
		segments := strings.Split(number, ":")
		var scale float64
		switch {
		case name != "":
			scale, _ = lookup(p.units, name)
		case len(segments) > 1:
			scale = 1000 * math.Pow(60, float64(len(segments)-1))
		case previous != 0:
			scale = p.smaller(previous)
		default:
			scale = defaultUnit
		}
		for _, segment := range segments {
			if scale != 0 {
				n, err := strconv.ParseFloat(segment, 64)
				if err != nil && !errors.Is(err, strconv.ErrRange) {
					return Value{}, fmt.Errorf("duration: parse number %q: %w", segment, err)
				}
				total += n * scale
				found = true
			}
			previous = scale
			scale = p.smaller(scale)
		}
	}
	if !found {
		return Value{}, ErrInvalid
	}
	if total != 0 && strings.HasPrefix(strings.TrimLeftFunc(s, jsSpace), "-") {
		total = -total
	}
	return Value{milliseconds: total, units: p.units}, nil
}

// smaller returns the first configured unit smaller than scale.
func (p *Parser) smaller(scale float64) float64 {
	for _, value := range p.order {
		if value < scale {
			return value
		}
	}
	return 0
}

// normalize removes digit grouping characters and standardizes decimal marks.
func (p *Parser) normalize(s string) string {
	runes := []rune(s)
	var out strings.Builder
	for i := 0; i < len(runes); i++ {
		out.WriteRune(runes[i])
		if asciiDigit(runes[i]) && i+2 < len(runes) && asciiDigit(runes[i+2]) &&
			strings.ContainsRune(p.group+p.placeholder, runes[i+1]) {
			i++
		}
	}
	text := out.String()
	if p.decimal != '.' {
		text = strings.ReplaceAll(text, string(p.decimal), ".")
	}
	return text
}

// asciiDigit reports whether r is an ASCII digit.
func asciiDigit(r rune) bool { return r >= '0' && r <= '9' }

// skipSpace advances over ECMAScript whitespace after a number.
func skipSpace(s string, i int) int {
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !jsSpace(r) {
			break
		}
		i += size
	}
	return i
}

// jsSpace reports whether r is ECMAScript whitespace or a line terminator.
func jsSpace(r rune) bool { return r == 0xfeff || r != 0x85 && unicode.IsSpace(r) }

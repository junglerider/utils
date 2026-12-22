// Package duration parses human-readable durations using the conventions of
// parse-duration npm version 2.1.11. Parsed values retain floating-point
// milliseconds; conversion to time.Duration is explicit and checked.
package duration

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/junglerider/utils/internal/unicodecase"
)

var (
	// ErrInvalid indicates that no recognizable duration was found.
	ErrInvalid = errors.New("duration: no recognizable duration")
	// ErrUnit indicates an unknown output unit.
	ErrUnit = errors.New("duration: unknown unit")
	// ErrOverflow indicates that a value cannot fit in time.Duration.
	ErrOverflow = errors.New("duration: value overflows time.Duration")
	// ErrFormat indicates that a non-finite value cannot be formatted.
	ErrFormat = errors.New("duration: cannot format non-finite value")
	// ErrFormatOptions indicates invalid formatting options.
	ErrFormatOptions = errors.New("duration: invalid format options")
)

// Value is a parsed duration represented as floating-point milliseconds.
// Values are returned by Parse and Parser methods. As in the npm parser, an
// extremely large component can produce an infinite value.
type Value struct {
	milliseconds float64
	units        map[string]float64
}

// Milliseconds returns the parsed duration in milliseconds, including any
// fractional milliseconds.
func (v Value) Milliseconds() float64 { return v.milliseconds }

// In returns the duration in the named unit of the locale used to parse it.
// Unit names are matched case-insensitively, including a trailing plural s.
func (v Value) In(unit string) (float64, error) {
	scale, ok := lookup(v.units, unit)
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnit, unit)
	}
	return v.milliseconds / scale, nil
}

// AsDuration converts v to nanoseconds, rounding to the nearest nanosecond
// with halfway values rounded away from zero. It reports ErrOverflow if the
// rounded value is non-finite or outside the range of time.Duration.
func (v Value) AsDuration() (time.Duration, error) {
	ns := math.Round(v.milliseconds * float64(time.Millisecond))
	const limit = float64(uint64(1) << 63)
	if math.IsNaN(ns) || math.IsInf(ns, 0) || ns >= limit || ns < -limit {
		return 0, ErrOverflow
	}
	return time.Duration(ns), nil
}

// lookup finds a unit by its case-insensitive name or singular form.
func lookup(units map[string]float64, name string) (float64, bool) {
	name = unicodecase.Lower(name)
	if value, ok := units[name]; ok {
		return value, true
	}
	if strings.HasSuffix(name, "s") {
		value, ok := units[strings.TrimSuffix(name, "s")]
		return value, ok
	}
	return 0, false
}

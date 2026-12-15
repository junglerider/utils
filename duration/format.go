package duration

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// FormatOptions controls how a duration is formatted.
type FormatOptions struct {
	// Long uses full unit names instead of short suffixes.
	Long bool
	// Breakdown emits all nonzero units instead of rounding to one unit.
	Breakdown bool
	// DecPlaces rounds the displayed unit to this many decimal places.
	// Zero preserves the default rounding behavior. Breakdown output remains
	// exact regardless of DecPlaces.
	DecPlaces int
}

type formatUnit struct {
	milliseconds float64
	nanoseconds  uint64
	short        string
	long         string
}

const (
	yearNanoseconds   uint64 = uint64(36525 * 24 * time.Hour / 100)
	monthNanoseconds         = yearNanoseconds / 12
	weekNanoseconds   uint64 = uint64(7 * 24 * time.Hour)
	dayNanoseconds    uint64 = uint64(24 * time.Hour)
	hourNanoseconds   uint64 = uint64(time.Hour)
	minuteNanoseconds uint64 = uint64(time.Minute)
	secondNanoseconds uint64 = uint64(time.Second)
	milliNanoseconds  uint64 = uint64(time.Millisecond)
)

var formatUnits = [...]formatUnit{
	{year, yearNanoseconds, "y", "year"},
	{month, monthNanoseconds, "mo", "month"},
	{week, weekNanoseconds, "w", "week"},
	{day, dayNanoseconds, "d", "day"},
	{hour, hourNanoseconds, "h", "hour"},
	{minute, minuteNanoseconds, "m", "minute"},
	{second, secondNanoseconds, "s", "second"},
	{millisecond, milliNanoseconds, "ms", "millisecond"},
}

// FormatMs formats milliseconds as a human-readable duration. By default it
// rounds to the largest applicable unit; Breakdown emits each nonzero unit.
// Non-finite values return ErrFormat.
func FormatMs(milliseconds float64, options FormatOptions) (string, error) {
	if err := validateFormatOptions(options); err != nil {
		return "", err
	}
	if math.IsNaN(milliseconds) || math.IsInf(milliseconds, 0) {
		return "", ErrFormat
	}
	if options.Breakdown {
		return formatBreakdown(milliseconds, options.Long), nil
	}
	return formatSingle(milliseconds, options), nil
}

// Format formats a time.Duration as a human-readable duration.
func Format(value time.Duration, options FormatOptions) (string, error) {
	if err := validateFormatOptions(options); err != nil {
		return "", err
	}
	magnitude, negative := durationMagnitude(value)
	if options.Breakdown {
		return formatDurationBreakdown(magnitude, negative, options.Long), nil
	}
	return formatDurationSingle(magnitude, negative, options), nil
}

// Format formats the value as a human-readable duration.
func (v Value) Format(options FormatOptions) (string, error) {
	return FormatMs(v.milliseconds, options)
}

func validateFormatOptions(options FormatOptions) error {
	if options.DecPlaces < 0 {
		return ErrFormatOptions
	}
	return nil
}

func formatSingle(milliseconds float64, options FormatOptions) string {
	abs := math.Abs(milliseconds)
	for _, unit := range formatUnits[:len(formatUnits)-1] {
		if abs >= unit.milliseconds {
			number := formatInteger(jsRound(milliseconds / unit.milliseconds))
			if options.DecPlaces > 0 {
				number = formatFloatRatio(abs, unit.milliseconds, milliseconds < 0, options.DecPlaces)
			}
			if options.Long {
				plural := ""
				if abs >= unit.milliseconds*1.5 {
					plural = "s"
				}
				if options.DecPlaces > 0 && isPluralRounded(number) {
					plural = "s"
				}
				return number + " " + unit.long + plural
			}
			return number + unit.short
		}
	}
	number := formatNumber(milliseconds)
	if options.DecPlaces > 0 {
		number = formatFloatRatio(abs, 1, milliseconds < 0, options.DecPlaces)
	}
	if options.Long {
		return number + " ms"
	}
	return number + "ms"
}

func formatBreakdown(milliseconds float64, long bool) string {
	negative := milliseconds < 0
	remaining := math.Abs(milliseconds)
	parts := make([]string, 0, len(formatUnits))

	for _, unit := range formatUnits {
		if unit.milliseconds == millisecond {
			if remaining > 0 {
				if long {
					parts = append(parts, formatNumber(remaining)+" ms")
				} else {
					parts = append(parts, formatNumber(remaining)+unit.short)
				}
			}
			break
		}
		if remaining < unit.milliseconds {
			continue
		}
		count := math.Floor(remaining / unit.milliseconds)
		if count == 0 {
			continue
		}
		if long {
			name := unit.long
			if count != 1 {
				name += "s"
			}
			parts = append(parts, formatInteger(count)+" "+name)
		} else {
			parts = append(parts, formatInteger(count)+unit.short)
		}
		remaining = math.Mod(remaining, unit.milliseconds)
	}

	if len(parts) == 0 {
		if long {
			return "0 ms"
		}
		return "0ms"
	}
	if negative {
		parts[0] = "-" + parts[0]
	}
	return strings.Join(parts, " ")
}

// jsRound matches JavaScript Math.round, including negative halfway values.
func jsRound(value float64) float64 { return math.Floor(value + 0.5) }

func formatInteger(value float64) string {
	return strconv.FormatFloat(value, 'f', 0, 64)
}

func formatNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func durationMagnitude(value time.Duration) (uint64, bool) {
	if value < 0 {
		// #nosec G115 -- value < 0 makes -(value+1) nonnegative and int64-representable.
		return uint64(-(value + 1)) + 1, true
	}
	return uint64(value), false
}

func formatDurationSingle(magnitude uint64, negative bool, options FormatOptions) string {
	for _, unit := range formatUnits[:len(formatUnits)-1] {
		if magnitude < unit.nanoseconds {
			continue
		}
		if options.DecPlaces > 0 {
			number := formatIntegerRatio(magnitude, unit.nanoseconds, negative, options.DecPlaces)
			if options.Long {
				plural := ""
				if isPluralRounded(number) {
					plural = "s"
				}
				return number + " " + unit.long + plural
			}
			return number + unit.short
		}
		count, remainder := magnitude/unit.nanoseconds, magnitude%unit.nanoseconds
		if negative {
			if remainder*2 > unit.nanoseconds {
				count++
			}
		} else if remainder*2 >= unit.nanoseconds {
			count++
		}
		number := strconv.FormatUint(count, 10)
		if negative {
			number = "-" + number
		}
		if options.Long {
			plural := ""
			if magnitude >= unit.nanoseconds+unit.nanoseconds/2 {
				plural = "s"
			}
			return number + " " + unit.long + plural
		}
		return number + unit.short
	}

	number := formatDurationMilliseconds(magnitude, negative)
	if options.DecPlaces > 0 {
		number = formatIntegerRatio(magnitude, milliNanoseconds, negative, options.DecPlaces)
	}
	if options.Long {
		return number + " ms"
	}
	return number + "ms"
}

func formatDurationBreakdown(magnitude uint64, negative, long bool) string {
	parts := make([]string, 0, len(formatUnits))
	for _, unit := range formatUnits[:len(formatUnits)-1] {
		count := magnitude / unit.nanoseconds
		if count == 0 {
			continue
		}
		magnitude %= unit.nanoseconds
		number := strconv.FormatUint(count, 10)
		if long {
			name := unit.long
			if count != 1 {
				name += "s"
			}
			parts = append(parts, number+" "+name)
		} else {
			parts = append(parts, number+unit.short)
		}
	}
	if magnitude > 0 {
		number := formatDurationMilliseconds(magnitude, false)
		if long {
			parts = append(parts, number+" ms")
		} else {
			parts = append(parts, number+"ms")
		}
	}
	if len(parts) == 0 {
		if long {
			return "0 ms"
		}
		return "0ms"
	}
	if negative {
		parts[0] = "-" + parts[0]
	}
	return strings.Join(parts, " ")
}

func formatDurationMilliseconds(magnitude uint64, negative bool) string {
	const nanosPerMillisecond = uint64(time.Millisecond)
	number := strconv.FormatUint(magnitude/nanosPerMillisecond, 10)
	if fraction := magnitude % nanosPerMillisecond; fraction != 0 {
		digits := strconv.FormatUint(nanosPerMillisecond+fraction, 10)[1:]
		number += "." + strings.TrimRight(digits, "0")
	}
	if negative && magnitude != 0 {
		number = "-" + number
	}
	return number
}

func formatFloatRatio(numerator, denominator float64, negative bool, places int) string {
	n := new(big.Rat).SetFloat64(numerator)
	d := new(big.Rat).SetFloat64(denominator)
	ratio := new(big.Rat).Quo(n, d)
	if negative {
		ratio.Neg(ratio)
	}
	return formatRoundedRat(ratio, places)
}

func formatIntegerRatio(numerator, denominator uint64, negative bool, places int) string {
	ratio := new(big.Rat).SetFrac(
		new(big.Int).SetUint64(numerator),
		new(big.Int).SetUint64(denominator),
	)
	if negative {
		ratio.Neg(ratio)
	}
	return formatRoundedRat(ratio, places)
}

func formatRoundedRat(value *big.Rat, places int) string {
	// Match Math.round: halfway values round toward positive infinity.
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	numerator := new(big.Int).Mul(value.Num(), scale)
	rounded, remainder := new(big.Int), new(big.Int)
	rounded.QuoRem(numerator, value.Denom(), remainder)

	twiceRemainder := new(big.Int).Lsh(new(big.Int).Abs(remainder), 1)
	comparison := twiceRemainder.Cmp(value.Denom())
	if numerator.Sign() < 0 {
		if comparison > 0 {
			rounded.Sub(rounded, big.NewInt(1))
		}
	} else if comparison >= 0 {
		rounded.Add(rounded, big.NewInt(1))
	}

	negative := rounded.Sign() < 0
	digits := new(big.Int).Abs(rounded).String()
	if places > 0 {
		if len(digits) <= places {
			digits = strings.Repeat("0", places+1-len(digits)) + digits
		}
		point := len(digits) - places
		fraction := strings.TrimRight(digits[point:], "0")
		digits = digits[:point]
		if fraction != "" {
			digits += "." + fraction
		}
	}
	if negative {
		digits = "-" + digits
	}
	return digits
}

func isPluralRounded(value string) bool {
	ratio, ok := new(big.Rat).SetString(value)
	if !ok {
		return false
	}
	ratio.Abs(ratio)
	return ratio.Cmp(big.NewRat(3, 2)) >= 0
}

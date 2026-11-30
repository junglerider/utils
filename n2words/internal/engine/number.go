package engine

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

const maxExponent = 10_000

// DecimalNumber is the exact decimal representation passed to language backends.
type DecimalNumber struct {
	Negative    bool
	Integer     *big.Int
	Fraction    string
	HasFraction bool
}

func parseDecimal(value string) (DecimalNumber, error) {
	original := value
	text := strings.TrimSpace(value)
	if text == "" {
		return DecimalNumber{}, invalidNumber(original)
	}

	negative := false
	switch text[0] {
	case '-':
		negative = true
		text = text[1:]
	case '+':
		text = text[1:]
	}
	if text == "" {
		return DecimalNumber{}, invalidNumber(original)
	}

	mantissa := text
	exponent := int64(0)
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		if strings.ContainsAny(text[i+1:], "eE") {
			return DecimalNumber{}, invalidNumber(original)
		}
		mantissa = text[:i]
		exponentText := text[i+1:]
		if exponentText == "" {
			return DecimalNumber{}, invalidNumber(original)
		}
		exponentSign := int64(1)
		if exponentText[0] == '+' || exponentText[0] == '-' {
			if exponentText[0] == '-' {
				exponentSign = -1
			}
			exponentText = exponentText[1:]
		}
		if exponentText == "" || !asciiDigits(exponentText) {
			return DecimalNumber{}, invalidNumber(original)
		}
		exponentText = strings.TrimLeft(exponentText, "0")
		if exponentText == "" {
			exponent = 0
		} else {
			if len(exponentText) > 5 {
				return DecimalNumber{}, fmt.Errorf("%w: exponent too large in %q", ErrInvalidNumber, original)
			}
			magnitude, err := strconv.ParseInt(exponentText, 10, 64)
			if err != nil || magnitude > maxExponent {
				return DecimalNumber{}, fmt.Errorf("%w: exponent too large in %q", ErrInvalidNumber, original)
			}
			exponent = exponentSign * magnitude
		}
	}

	if strings.Count(mantissa, ".") > 1 {
		return DecimalNumber{}, invalidNumber(original)
	}
	integerDigits, fractionDigits, hasDot := strings.Cut(mantissa, ".")
	if !asciiDigits(integerDigits) && integerDigits != "" {
		return DecimalNumber{}, invalidNumber(original)
	}
	if !asciiDigits(fractionDigits) && fractionDigits != "" {
		return DecimalNumber{}, invalidNumber(original)
	}
	if integerDigits == "" && (!hasDot || fractionDigits == "") {
		return DecimalNumber{}, invalidNumber(original)
	}

	hasFraction := hasDot && fractionDigits != ""
	if exponent != 0 {
		integerDigits, fractionDigits, hasFraction = shiftDecimal(integerDigits, fractionDigits, exponent)
	}

	integer := new(big.Int)
	if integerDigits == "" {
		integer.SetInt64(0)
	} else if _, ok := integer.SetString(integerDigits, 10); !ok {
		return DecimalNumber{}, invalidNumber(original)
	}
	if !hasFraction {
		fractionDigits = ""
	}
	return DecimalNumber{
		Negative:    negative,
		Integer:     integer,
		Fraction:    fractionDigits,
		HasFraction: hasFraction,
	}, nil
}

func shiftDecimal(integer, fraction string, exponent int64) (string, string, bool) {
	digits := integer + fraction
	point := int64(len(integer)) + exponent
	switch {
	case point >= int64(len(digits)):
		return digits + strings.Repeat("0", int(point)-len(digits)), "", false
	case point <= 0:
		return "", strings.Repeat("0", int(-point)) + digits, true
	default:
		return digits[:int(point)], digits[int(point):], true
	}
}

func asciiDigits(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func invalidNumber(value string) error {
	return fmt.Errorf("%w: %q", ErrInvalidNumber, value)
}

// IntegerFromDigits converts a nonempty string of decimal digits to a big integer.
func IntegerFromDigits(value string) *big.Int {
	n := new(big.Int)
	if value == "" {
		return n
	}
	n.SetString(value, 10)
	return n
}

// SplitGroups splits a nonnegative integer into base-1000 groups.
func SplitGroups(value *big.Int) []uint32 {
	if value.Sign() == 0 {
		return nil
	}
	base := big.NewInt(1000)
	quotient := new(big.Int).Set(value)
	remainder := new(big.Int)
	groups := make([]uint32, 0, (len(value.String())+2)/3)
	for quotient.Sign() > 0 {
		quotient.QuoRem(quotient, base, remainder)
		groups = append(groups, uint32(remainder.Uint64())) // #nosec G115 -- remainder is less than 1,000
	}
	return groups
}

func integerToWordsUint(value uint64) string {
	return integerToWords(new(big.Int).SetUint64(value), false, false)
}

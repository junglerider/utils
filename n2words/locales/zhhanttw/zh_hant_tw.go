package zhhanttw

import (
	"fmt"
	"math/big"
	"strings"
)

type zhHantNumerals struct {
	digits                 [10]string
	ten, hundred, thousand string
}

const chineseTraditionalDefaultCurrency = "TWD"

var chineseTraditionalBackend = languageBackend{
	Code:                "zh-Hant-TW",
	CardinalMaxExponent: 16,
	OrdinalMaxExponent:  16,
	CurrencyMaxExponent: 16,
	DefaultCurrency:     chineseTraditionalDefaultCurrency,
	Cardinal:            chineseTraditionalCardinal,
	Ordinal:             chineseTraditionalOrdinal,
	Currency:            chineseTraditionalCurrency,
}

func init() {
	registerBackend(chineseTraditionalBackend)
}

func chineseTraditionalCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "formal"); err != nil {
		return "", err
	}
	formal, err := boolOption(options, "formal", true)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	if number.Negative {
		result.WriteString("負")
	}
	result.WriteString(chineseTraditionalInteger(number.Integer, formal))
	if number.HasFraction {
		result.WriteString("點")
		numerals := chineseNumeralsForTraditional(formal)
		for i := 0; i < len(number.Fraction); i++ {
			result.WriteString(numerals.digits[number.Fraction[i]-'0'])
		}
	}
	return result.String(), nil
}

func chineseTraditionalOrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "formal"); err != nil {
		return "", err
	}
	formal, err := boolOption(options, "formal", true)
	if err != nil {
		return "", err
	}
	return "第" + chineseTraditionalInteger(number.Integer, formal), nil
}

func chineseTraditionalCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "formal", "currency"); err != nil {
		return "", err
	}
	formal, err := boolOption(options, "formal", true)
	if err != nil {
		return "", err
	}
	code := currencyOption(options, chineseTraditionalDefaultCurrency)
	if code != "TWD" {
		return "", fmt.Errorf("%w: %q", errUnsupportedCurrency, code)
	}
	minor := chineseHantMinorUnits(number.Fraction)
	yuan, jiao, fen := number.Integer.Sign() > 0, minor/10, minor%10
	numerals := chineseNumeralsForTraditional(formal)
	yuanWord := "元"
	if formal {
		yuanWord = "圓"
	}
	var result strings.Builder
	if number.Negative {
		result.WriteString("負")
	}
	if yuan || (jiao == 0 && fen == 0) {
		result.WriteString(chineseTraditionalInteger(number.Integer, formal))
		result.WriteString(yuanWord)
	}
	if jiao > 0 {
		result.WriteString(numerals.digits[jiao])
		result.WriteString("角")
	}
	if fen > 0 {
		if yuan && jiao == 0 {
			result.WriteString("零")
		}
		result.WriteString(numerals.digits[fen])
		result.WriteString("分")
	} else {
		result.WriteString("整")
	}
	return result.String(), nil
}

func chineseNumeralsForTraditional(formal bool) zhHantNumerals {
	if formal {
		return zhHantNumerals{
			digits:   [10]string{"零", "壹", "貳", "參", "肆", "伍", "陸", "柒", "捌", "玖"},
			ten:      "拾",
			hundred:  "佰",
			thousand: "仟",
		}
	}
	return zhHantNumerals{
		digits:   [10]string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九"},
		ten:      "十",
		hundred:  "百",
		thousand: "千",
	}
}

func chineseHantMinorUnits(fraction string) uint64 {
	if len(fraction) > 2 {
		fraction = fraction[:2]
	}
	minor := uint64(0)
	for i := 0; i < 2; i++ {
		minor *= 10
		if i < len(fraction) {
			minor += uint64(fraction[i] - '0')
		}
	}
	return minor
}

func chineseTraditionalInteger(value *big.Int, formal bool) string {
	n := value.Uint64()
	if n == 0 {
		return "零"
	}
	numerals := chineseNumeralsForTraditional(formal)
	if n >= 100_000_000 {
		high, remainder := n/100_000_000, n%100_000_000
		result := chineseTraditionalBelowYi(high, numerals) + "億"
		if remainder > 0 {
			if remainder < 10_000_000 {
				result += "零"
			}
			result += chineseTraditionalBelowYi(remainder, numerals)
		}
		return result
	}
	return chineseTraditionalBelowYi(n, numerals)
}

func chineseTraditionalBelowYi(value uint64, numerals zhHantNumerals) string {
	if value == 0 {
		return ""
	}
	if value < 10_000 {
		return chineseTraditionalBelowWan(value, numerals)
	}
	high, remainder := value/10_000, value%10_000
	result := chineseTraditionalBelowWan(high, numerals) + "萬"
	if remainder > 0 {
		if high%10 == 0 || remainder < 1_000 {
			result += "零"
		}
		result += chineseTraditionalBelowWan(remainder, numerals)
	}
	return result
}

func chineseTraditionalBelowWan(value uint64, numerals zhHantNumerals) string {
	if value == 0 {
		return ""
	}
	var result strings.Builder
	needsZero := false
	thousands, remainder := value/1_000, value%1_000
	if thousands > 0 {
		result.WriteString(numerals.digits[thousands])
		result.WriteString(numerals.thousand)
		needsZero = remainder > 0 && remainder < 100
	}
	hundreds, remainder := remainder/100, remainder%100
	if hundreds > 0 {
		if needsZero {
			result.WriteString("零")
		}
		result.WriteString(numerals.digits[hundreds])
		result.WriteString(numerals.hundred)
		needsZero = remainder > 0 && remainder < 10
	} else if thousands > 0 && remainder > 0 {
		needsZero = true
	}
	tens, ones := remainder/10, remainder%10
	if tens > 0 {
		if needsZero {
			result.WriteString("零")
			needsZero = false
		}
		result.WriteString(numerals.digits[tens])
		result.WriteString(numerals.ten)
	} else if (hundreds > 0 || thousands > 0) && ones > 0 {
		needsZero = true
	}
	if ones > 0 {
		if needsZero {
			result.WriteString("零")
		}
		result.WriteString(numerals.digits[ones])
	}
	return result.String()
}

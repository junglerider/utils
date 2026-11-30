package zhhanscn

import (
	"fmt"
	"math/big"
	"strings"
)

type chineseNumerals struct {
	digits                 [10]string
	ten, hundred, thousand string
}

const chineseSimplifiedDefaultCurrency = "CNY"

var (
	chineseCommon = chineseNumerals{
		digits:   [10]string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九"},
		ten:      "十",
		hundred:  "百",
		thousand: "千",
	}
	chineseFormal = chineseNumerals{
		digits:   [10]string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"},
		ten:      "拾",
		hundred:  "佰",
		thousand: "仟",
	}
	chineseSimplifiedBackend = languageBackend{
		Code:                "zh-Hans-CN",
		CardinalMaxExponent: 16,
		OrdinalMaxExponent:  16,
		CurrencyMaxExponent: 16,
		DefaultCurrency:     chineseSimplifiedDefaultCurrency,
		Cardinal:            chineseSimplifiedCardinal,
		Ordinal:             chineseSimplifiedOrdinal,
		Currency:            chineseSimplifiedCurrency,
	}
)

func init() {
	registerBackend(chineseSimplifiedBackend)
}

func chineseSimplifiedCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "formal"); err != nil {
		return "", err
	}
	formal, err := boolOption(options, "formal", true)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	if number.Negative {
		result.WriteString("负")
	}
	result.WriteString(chineseSimplifiedInteger(number.Integer, formal))
	if number.HasFraction {
		result.WriteString("点")
		numerals := chineseNumeralsFor(formal)
		for i := 0; i < len(number.Fraction); i++ {
			result.WriteString(numerals.digits[number.Fraction[i]-'0'])
		}
	}
	return result.String(), nil
}

func chineseSimplifiedOrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "formal"); err != nil {
		return "", err
	}
	formal, err := boolOption(options, "formal", true)
	if err != nil {
		return "", err
	}
	return "第" + chineseSimplifiedInteger(number.Integer, formal), nil
}

func chineseSimplifiedCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "formal", "currency"); err != nil {
		return "", err
	}
	formal, err := boolOption(options, "formal", true)
	if err != nil {
		return "", err
	}
	code := currencyOption(options, chineseSimplifiedDefaultCurrency)
	if code != "CNY" {
		return "", fmt.Errorf("%w: %q", errUnsupportedCurrency, code)
	}
	minor := chineseHansMinorUnits(number.Fraction)
	yuan, jiao, fen := number.Integer.Sign() > 0, minor/10, minor%10
	numerals := chineseNumeralsFor(formal)
	yuanWord := "元"
	if formal {
		yuanWord = "圆"
	}
	var result strings.Builder
	if number.Negative {
		result.WriteString("负")
	}
	if yuan {
		result.WriteString(chineseSimplifiedInteger(number.Integer, formal))
		result.WriteString(yuanWord)
	}
	if jiao > 0 {
		result.WriteString(numerals.digits[jiao])
		result.WriteString("角")
	} else if yuan && fen > 0 {
		result.WriteString("零")
	}
	if fen > 0 {
		result.WriteString(numerals.digits[fen])
		result.WriteString("分")
	} else if yuan || jiao > 0 {
		result.WriteString("整")
	}
	if !yuan && jiao == 0 && fen == 0 {
		result.WriteString("零")
		result.WriteString(yuanWord)
		result.WriteString("整")
	}
	return result.String(), nil
}

func chineseNumeralsFor(formal bool) chineseNumerals {
	if formal {
		return chineseFormal
	}
	return chineseCommon
}

func chineseHansMinorUnits(fraction string) uint64 {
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

func chineseSimplifiedInteger(value *big.Int, formal bool) string {
	return chineseMyriadInteger(value, formal, "万", "亿")
}

func chineseMyriadInteger(value *big.Int, formal bool, wan, yi string) string {
	n := value.Uint64()
	if n == 0 {
		return "零"
	}
	numerals := chineseNumeralsFor(formal)
	if n >= 100_000_000 {
		high := n / 100_000_000
		remainder := n % 100_000_000
		result := chineseBelowYi(high, numerals) + yi
		if remainder > 0 {
			if remainder < 10_000_000 {
				result += "零"
			}
			result += chineseBelowYi(remainder, numerals)
		}
		return result
	}
	return chineseBelowYi(n, numerals)
}

func chineseBelowYi(value uint64, numerals chineseNumerals) string {
	if value == 0 {
		return ""
	}
	if value < 10_000 {
		return chineseBelowWan(value, numerals)
	}
	high, remainder := value/10_000, value%10_000
	result := chineseBelowWan(high, numerals) + "万"
	if remainder > 0 {
		if high%10 == 0 || remainder < 1_000 {
			result += "零"
		}
		result += chineseBelowWan(remainder, numerals)
	}
	return result
}

func chineseBelowWan(value uint64, numerals chineseNumerals) string {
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
		}
		result.WriteString(numerals.digits[tens])
		result.WriteString(numerals.ten)
		needsZero = false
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

package n2words

import (
	"fmt"
	"math/big"
	"strings"
)

var japaneseScales = [...]string{
	"万", "億", "兆", "京", "垓", "秭", "穣", "溝", "澗", "正", "載", "極",
	"恒河沙", "阿僧祇", "那由他", "不可思議", "無量大数",
}

var japaneseDigits = [...]string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九"}

const japaneseDefaultCurrency = "JPY"

var japaneseBackend = languageBackend{
	code:                "ja-JP",
	cardinalMaxExponent: 72,
	ordinalMaxExponent:  72,
	currencyMaxExponent: 72,
	defaultCurrency:     japaneseDefaultCurrency,
	cardinal:            japaneseCardinal,
	ordinal:             japaneseOrdinal,
	currency:            japaneseCurrency,
}

func init() {
	registerBackend(japaneseBackend)
}

func japaneseCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("マイナス")
	}
	result.WriteString(japaneseIntegerWords(number.integer))
	if number.hasFraction {
		result.WriteString("点")
		for i := 0; i < len(number.fraction); i++ {
			result.WriteString(japaneseDigits[number.fraction[i]-'0'])
		}
	}
	return result.String(), nil
}

func japaneseOrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	return "第" + japaneseIntegerWords(number.integer), nil
}

func japaneseCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "currency"); err != nil {
		return "", err
	}
	code := currencyOption(options, japaneseDefaultCurrency)
	if code != "JPY" {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedCurrency, code)
	}
	if number.hasFraction {
		minor := japaneseCurrencyMinorUnits(number)
		if minor != 0 {
			return "", fmt.Errorf("%w: JPY has no minor unit", ErrInvalidOption)
		}
	}
	var result strings.Builder
	if number.negative {
		result.WriteString("マイナス")
	}
	result.WriteString(japaneseIntegerWords(number.integer))
	result.WriteString("円")
	return result.String(), nil
}

func japaneseIntegerWords(value *big.Int) string {
	if value.Sign() == 0 {
		return "零"
	}
	groups := splitMyriadGroups(value)
	var result strings.Builder
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		if i == 0 {
			result.WriteString(japaneseSegment(group))
		} else if group == 1 {
			result.WriteString("一")
			result.WriteString(japaneseScales[i-1])
		} else {
			result.WriteString(japaneseSegment(group))
			result.WriteString(japaneseScales[i-1])
		}
	}
	return result.String()
}

func japaneseSegment(value uint32) string {
	places := [...]string{"", "十", "百", "千"}
	var result strings.Builder
	divisor := uint32(1000)
	for i := 3; i >= 1; i-- {
		digit := value / divisor
		value %= divisor
		if digit > 0 {
			if digit != 1 {
				result.WriteString(japaneseDigits[digit])
			}
			result.WriteString(places[i])
		}
		divisor /= 10
	}
	if value > 0 {
		result.WriteString(japaneseDigits[value])
	}
	return result.String()
}

func splitMyriadGroups(value *big.Int) []uint32 {
	base := big.NewInt(10_000)
	quotient := new(big.Int).Set(value)
	remainder := new(big.Int)
	groups := make([]uint32, 0, (len(value.String())+3)/4)
	for quotient.Sign() > 0 {
		quotient.QuoRem(quotient, base, remainder)
		groups = append(groups, uint32(remainder.Uint64())) // #nosec G115 -- remainder is less than 10,000
	}
	return groups
}

func japaneseCurrencyMinorUnits(number decimalNumber) uint64 {
	if !number.hasFraction {
		return 0
	}
	fraction := number.fraction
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

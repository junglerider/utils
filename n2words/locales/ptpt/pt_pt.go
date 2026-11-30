package ptpt

import (
	"fmt"
	"math/big"
	"strings"
)

var portuguesePTOnes = [...]string{"", "um", "dois", "três", "quatro", "cinco", "seis", "sete", "oito", "nove"}
var portuguesePTTeens = [...]string{"dez", "onze", "doze", "treze", "catorze", "quinze", "dezasseis", "dezassete", "dezoito", "dezanove"}
var portuguesePTTens = [...]string{"", "", "vinte", "trinta", "quarenta", "cinquenta", "sessenta", "setenta", "oitenta", "noventa"}
var portuguesePTHundreds = [...]string{"", "cento", "duzentos", "trezentos", "quatrocentos", "quinhentos", "seiscentos", "setecentos", "oitocentos", "novecentos"}
var portuguesePTOrdinalOnes = [...]string{"", "primeiro", "segundo", "terceiro", "quarto", "quinto", "sexto", "sétimo", "oitavo", "nono"}
var portuguesePTOrdinalTeens = [...]string{"décimo", "décimo primeiro", "décimo segundo", "décimo terceiro", "décimo quarto", "décimo quinto", "décimo sexto", "décimo sétimo", "décimo oitavo", "décimo nono"}
var portuguesePTOrdinalTens = [...]string{"", "", "vigésimo", "trigésimo", "quadragésimo", "quinquagésimo", "sexagésimo", "septuagésimo", "octogésimo", "nonagésimo"}
var portuguesePTOrdinalHundreds = [...]string{"", "centésimo", "ducentésimo", "tricentésimo", "quadringentésimo", "quingentésimo", "sexcentésimo", "septingentésimo", "octingentésimo", "nongentésimo"}
var portuguesePTScaleSingular = [...]string{"milhão", "bilião", "trilião", "quatrilião"}
var portuguesePTScalePlural = [...]string{"milhões", "biliões", "triliões", "quatriliões"}
var portuguesePTOrdinalScales = [...]string{"", "milésimo", "milionésimo", "mil milionésimo", "bilionésimo", "mil bilionésimo", "trilionésimo"}

const portuguesePTDefaultCurrency = "EUR"

var portuguesePTBackend = languageBackend{
	Code:                "pt-PT",
	CardinalMaxExponent: 30,
	OrdinalMaxExponent:  21,
	CurrencyMaxExponent: 30,
	DefaultCurrency:     portuguesePTDefaultCurrency,
	Cardinal:            portuguesePTCardinal,
	Ordinal:             portuguesePTOrdinal,
	Currency:            portuguesePTCurrency,
}

func init() { registerBackend(portuguesePTBackend) }

type portuguesePTSegment struct {
	word              string
	exactHundred      bool
	startsWithHundred bool
}

func (s portuguesePTSegment) takesE() bool {
	return !s.startsWithHundred || s.exactHundred
}

func buildPortuguesePTSegment(n uint32) portuguesePTSegment {
	if n == 0 {
		return portuguesePTSegment{}
	}
	if n == 100 {
		return portuguesePTSegment{word: "cem", exactHundred: true, startsWithHundred: true}
	}
	ones, tens, hundreds := n%10, (n/10)%10, n/100
	hundredWord := ""
	if hundreds > 0 {
		hundredWord = portuguesePTHundreds[hundreds]
	}
	var tensOnes string
	switch {
	case tens == 1:
		tensOnes = portuguesePTTeens[ones]
	case tens >= 2:
		if ones > 0 {
			tensOnes = portuguesePTTens[tens] + " e " + portuguesePTOnes[ones]
		} else {
			tensOnes = portuguesePTTens[tens]
		}
	case ones > 0:
		tensOnes = portuguesePTOnes[ones]
	}
	word := hundredWord
	if tensOnes != "" {
		if word != "" {
			word += " e "
		}
		word += tensOnes
	}
	return portuguesePTSegment{
		word:              word,
		exactHundred:      hundreds > 0 && tens == 0 && ones == 0,
		startsWithHundred: n >= 100,
	}
}

func portuguesePTGroup(n uint32) string {
	if n < 1000 {
		return buildPortuguesePTSegment(n).word
	}
	thousands, remainder := n/1000, n%1000
	result := "mil"
	if thousands > 1 {
		result = buildPortuguesePTSegment(thousands).word + " mil"
	}
	if remainder > 0 {
		segment := buildPortuguesePTSegment(remainder)
		join := " "
		if segment.takesE() {
			join = " e "
		}
		result += join + segment.word
	}
	return result
}

func splitPortugueseLongScale(n *big.Int) []uint32 {
	if n.Sign() == 0 {
		return nil
	}
	base := big.NewInt(1_000_000)
	quotient := new(big.Int).Set(n)
	remainder := new(big.Int)
	var groups []uint32
	for quotient.Sign() > 0 {
		quotient.QuoRem(quotient, base, remainder)
		groups = append(groups, uint32(remainder.Uint64())) // #nosec G115 -- remainder is less than 1,000,000
	}
	return groups
}

func portuguesePTIntegerWords(n *big.Int) string {
	if n.Sign() == 0 {
		return "zero"
	}
	if n.IsUint64() && n.Uint64() < 1_000_000 {
		return portuguesePTGroup(uint32(n.Uint64())) // #nosec G115 -- n is below 1,000,000
	}
	groups := splitPortugueseLongScale(n)
	lowest := 0
	for i, group := range groups {
		if group != 0 {
			lowest = i
			break
		}
	}
	var result strings.Builder
	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		if group == 0 {
			continue
		}
		if result.Len() > 0 {
			upper, lower := group/1000, group%1000
			single := uint32(0)
			if upper == 0 {
				single = lower
			} else if lower == 0 {
				single = upper
			}
			if i == lowest && single > 0 && (single < 100 || single%100 == 0) {
				result.WriteString(" e ")
			} else {
				result.WriteByte(' ')
			}
		}
		switch {
		case i == 0:
			result.WriteString(portuguesePTGroup(group))
		case group == 1:
			result.WriteString("um " + portuguesePTScaleSingular[i-1])
		default:
			result.WriteString(portuguesePTGroup(group) + " " + portuguesePTScalePlural[i-1])
		}
	}
	return result.String()
}

func portugueseDecimalWords(digits string, toWords func(*big.Int) string) string {
	zeros := 0
	for zeros < len(digits) && digits[zeros] == '0' {
		zeros++
	}
	parts := make([]string, 0, zeros+1)
	for i := 0; i < zeros; i++ {
		parts = append(parts, "zero")
	}
	if zeros < len(digits) {
		parts = append(parts, toWords(integerFromDigits(digits[zeros:])))
	}
	return strings.Join(parts, " ")
}

func isPortugueseRoundMillion(n *big.Int) bool {
	million := big.NewInt(1_000_000)
	return n.Cmp(million) >= 0 && new(big.Int).Mod(n, million).Sign() == 0
}

func portuguesePTCardinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	var result strings.Builder
	if number.Negative {
		result.WriteString("menos ")
	}
	result.WriteString(portuguesePTIntegerWords(number.Integer))
	if number.HasFraction {
		result.WriteString(" vírgula ")
		result.WriteString(portugueseDecimalWords(number.Fraction, portuguesePTIntegerWords))
	}
	return result.String(), nil
}

func portuguesePTOrdinalSegment(n uint32) string {
	if n == 0 {
		return ""
	}
	ones, tens, hundreds := n%10, (n/10)%10, n/100
	var parts []string
	if hundreds > 0 {
		parts = append(parts, portuguesePTOrdinalHundreds[hundreds])
	}
	switch {
	case tens == 1:
		parts = append(parts, portuguesePTOrdinalTeens[ones])
	case tens >= 2:
		parts = append(parts, portuguesePTOrdinalTens[tens])
		if ones > 0 {
			parts = append(parts, portuguesePTOrdinalOnes[ones])
		}
	case ones > 0:
		parts = append(parts, portuguesePTOrdinalOnes[ones])
	}
	return strings.Join(parts, " ")
}

func portuguesePTOrdinalGroup(n uint32) string {
	if n < 1000 {
		return portuguesePTOrdinalSegment(n)
	}
	thousands, remainder := n/1000, n%1000
	words := portuguesePTOrdinalScales[1]
	if thousands > 1 {
		words = portuguesePTOrdinalSegment(thousands) + " " + words
	}
	if remainder > 0 {
		words += " " + portuguesePTOrdinalSegment(remainder)
	}
	return words
}

func portuguesePTOrdinal(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options); err != nil {
		return "", err
	}
	n := number.Integer
	groups := splitGroups(n)
	if len(groups) == 1 && groups[0] < 1000 {
		return portuguesePTOrdinalSegment(groups[0]), nil
	}
	lowest := 0
	for i, group := range groups {
		if group != 0 {
			lowest = i
			break
		}
	}
	i := len(groups) - 1
	first := groups[i]
	if i >= 3 && i%2 == 1 && groups[i-1] != 0 {
		i--
		first = first*1000 + groups[i]
	} else if i == lowest {
		if first == 1 {
			return portuguesePTOrdinalScales[i], nil
		}
		return portuguesePTOrdinalSegment(first) + " " + portuguesePTOrdinalScales[i], nil
	}
	result := portuguesePTOrdinalScales[i]
	if first != 1 {
		result = portuguesePTGroup(first) + " " + result
	}
	for i > lowest {
		i--
		value := groups[i]
		if i >= 3 && i%2 == 1 {
			i--
			value = value*1000 + groups[i]
		}
		if value == 0 {
			continue
		}
		result += " "
		if i == 0 {
			result += portuguesePTOrdinalSegment(value)
		} else if value == 1 {
			result += portuguesePTOrdinalScales[i]
		} else {
			result += portuguesePTOrdinalGroup(value) + " " + portuguesePTOrdinalScales[i]
		}
	}
	return result, nil
}

func portuguesePTCurrency(number decimalNumber, options Options) (string, error) {
	if err := rejectUnknownOptions(options, "and", "currency"); err != nil {
		return "", err
	}
	useAnd, err := boolOption(options, "and", true)
	if err != nil {
		return "", err
	}
	code := currencyOption(options, portuguesePTDefaultCurrency)
	if code != "EUR" {
		return "", fmt.Errorf("%w: %q", errUnsupportedCurrency, code)
	}
	minor := currencyMinor(number, 2)
	var result strings.Builder
	if number.Negative {
		result.WriteString("menos ")
	}
	if number.Integer.Sign() != 0 || minor == 0 {
		if number.Integer.Sign() == 0 {
			result.WriteString("zero ")
		} else {
			result.WriteString(portuguesePTIntegerWords(number.Integer))
			result.WriteByte(' ')
			if isPortugueseRoundMillion(number.Integer) {
				result.WriteString("de ")
			}
		}
		if number.Integer.Cmp(big.NewInt(1)) == 0 {
			result.WriteString("euro")
		} else {
			result.WriteString("euros")
		}
	}
	if minor > 0 {
		if number.Integer.Sign() != 0 {
			if useAnd {
				result.WriteString(" e ")
			} else {
				result.WriteByte(' ')
			}
		}
		result.WriteString(portuguesePTIntegerWords(new(big.Int).SetUint64(minor)))
		result.WriteByte(' ')
		if minor == 1 {
			result.WriteString("cêntimo")
		} else {
			result.WriteString("cêntimos")
		}
	}
	return result.String(), nil
}

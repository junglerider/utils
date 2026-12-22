package datefns

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/junglerider/utils/datefns/internal/locale"
)

var (
	// ErrUnsupportedLocale indicates that a locale package has not been imported.
	ErrUnsupportedLocale = errors.New("datefns: unsupported locale")
	// ErrInvalidPattern indicates that a pattern contains an unsupported token.
	ErrInvalidPattern = errors.New("datefns: invalid pattern")
	// ErrParse indicates that input does not match the given pattern.
	ErrParse = errors.New("datefns: parse failed")
)

type patternPart struct {
	token rune
	width int
	text  string
}

// Format formats date using a date-fns-style pattern and locale. An empty
// language selects the built-in English locale.
// The supported tokens are y, yy, yyyy, M, MM, MMM, MMMM, d, dd, E, EEE,
// EEEE, H, HH, h, hh, m, mm, s, ss, a, P, PP, PPP, PPPP, p, pp, ppp, and pppp.
func Format(date time.Time, pattern, language string) (string, error) {
	selected, ok := locale.Lookup(language)
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnsupportedLocale, language)
	}
	parts, err := expandPattern(pattern, selected, 0)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	for _, part := range parts {
		if part.token == 0 {
			result.WriteString(part.text)
			continue
		}
		value, err := formatToken(date, selected, part)
		if err != nil {
			return "", err
		}
		result.WriteString(value)
	}
	return result.String(), nil
}

// Parse parses value with a date-fns-style pattern and locale. An empty
// language selects English. Fields omitted from pattern retain their values
// from reference, including its location.
func Parse(value, pattern, language string, reference time.Time) (time.Time, error) {
	selected, ok := locale.Lookup(language)
	if !ok {
		return time.Time{}, fmt.Errorf("%w: %q", ErrUnsupportedLocale, language)
	}
	parts, err := expandPattern(pattern, selected, 0)
	if err != nil {
		return time.Time{}, err
	}

	fields := parsedFields{
		year:       reference.Year(),
		month:      int(reference.Month()),
		day:        reference.Day(),
		hour:       reference.Hour(),
		minute:     reference.Minute(),
		second:     reference.Second(),
		nanosecond: reference.Nanosecond(),
		weekday:    -1,
		meridiem:   -1,
	}
	cursor := 0
	for _, part := range parts {
		if part.token == 0 {
			if !strings.HasPrefix(value[cursor:], part.text) {
				return time.Time{}, parseError("expected %q at byte %d", part.text, cursor)
			}
			cursor += len(part.text)
			continue
		}
		consumed, err := parseToken(value[cursor:], selected, part, &fields, reference.Year())
		if err != nil {
			return time.Time{}, err
		}
		cursor += consumed
	}
	if cursor != len(value) {
		return time.Time{}, parseError("unexpected input at byte %d", cursor)
	}

	if fields.hour12 && (fields.hour < 1 || fields.hour > 12) {
		return time.Time{}, parseError("12-hour clock field is out of range")
	}
	if fields.hour12 {
		fields.hour %= 12
		if fields.meridiem == 1 {
			fields.hour += 12
		}
	}
	if fields.hour < 0 || fields.hour > 23 || fields.minute < 0 || fields.minute > 59 || fields.second < 0 || fields.second > 59 {
		return time.Time{}, parseError("time fields are out of range")
	}
	if fields.month < 1 || fields.month > 12 || fields.day < 1 || fields.day > 31 {
		return time.Time{}, parseError("date fields are out of range")
	}
	result := time.Date(
		fields.year, time.Month(fields.month), fields.day,
		fields.hour, fields.minute, fields.second, fields.nanosecond,
		reference.Location(),
	)
	year, month, day := result.Date()
	if year != fields.year || int(month) != fields.month || day != fields.day {
		return time.Time{}, parseError("date does not exist")
	}
	if fields.weekday >= 0 && int(result.Weekday()) != fields.weekday {
		return time.Time{}, parseError("weekday does not match date")
	}
	return result, nil
}

type parsedFields struct {
	year       int
	month      int
	day        int
	hour       int
	minute     int
	second     int
	nanosecond int
	weekday    int
	meridiem   int
	hour12     bool
}

func formatToken(date time.Time, selected locale.Locale, part patternPart) (string, error) {
	switch part.token {
	case 'y':
		switch part.width {
		case 1:
			return strconv.Itoa(date.Year()), nil
		case 2:
			return fmt.Sprintf("%02d", date.Year()%100), nil
		case 4:
			return fmt.Sprintf("%04d", date.Year()), nil
		}
	case 'M':
		switch part.width {
		case 1:
			return strconv.Itoa(int(date.Month())), nil
		case 2:
			return fmt.Sprintf("%02d", date.Month()), nil
		case 3:
			return selected.MonthsShort[int(date.Month())-1], nil
		case 4:
			return selected.Months[int(date.Month())-1], nil
		}
	case 'd':
		switch part.width {
		case 1:
			return strconv.Itoa(date.Day()), nil
		case 2:
			return fmt.Sprintf("%02d", date.Day()), nil
		}
	case 'E':
		index := int(date.Weekday())
		switch part.width {
		case 1, 3:
			return selected.WeekdaysShort[index], nil
		case 4:
			return selected.Weekdays[index], nil
		}
	case 'H':
		if part.width == 1 {
			return strconv.Itoa(date.Hour()), nil
		}
		if part.width == 2 {
			return fmt.Sprintf("%02d", date.Hour()), nil
		}
	case 'h':
		hour := date.Hour() % 12
		if hour == 0 {
			hour = 12
		}
		if part.width == 1 {
			return strconv.Itoa(hour), nil
		}
		if part.width == 2 {
			return fmt.Sprintf("%02d", hour), nil
		}
	case 'm':
		if part.width == 1 {
			return strconv.Itoa(date.Minute()), nil
		}
		if part.width == 2 {
			return fmt.Sprintf("%02d", date.Minute()), nil
		}
	case 's':
		if part.width == 1 {
			return strconv.Itoa(date.Second()), nil
		}
		if part.width == 2 {
			return fmt.Sprintf("%02d", date.Second()), nil
		}
	case 'a':
		if part.width == 1 {
			if date.Hour() < 12 {
				return selected.AM, nil
			}
			return selected.PM, nil
		}
	}
	return "", invalidPattern("unsupported token %s", tokenName(part))
}

func parseToken(input string, selected locale.Locale, part patternPart, fields *parsedFields, referenceYear int) (int, error) {
	switch part.token {
	case 'y':
		minimum, maximum := 1, 4
		switch part.width {
		case 2:
			minimum, maximum = 2, 2
		case 4:
			minimum, maximum = 4, 4
		case 1:
		default:
			return 0, invalidPattern("unsupported token %s", tokenName(part))
		}
		value, consumed, err := readNumber(input, minimum, maximum)
		if err != nil {
			return 0, err
		}
		if part.width == 2 {
			value = twoDigitYear(value, referenceYear)
		}
		fields.year = value
		return consumed, nil
	case 'M':
		if part.width == 3 || part.width == 4 {
			names := selected.MonthsShort
			if part.width == 4 {
				names = selected.Months
			}
			index, consumed, err := matchName(input, names[:])
			if err != nil {
				return 0, err
			}
			fields.month = index + 1
			return consumed, nil
		}
		if part.width != 1 && part.width != 2 {
			return 0, invalidPattern("unsupported token %s", tokenName(part))
		}
		minimum := 1
		if part.width == 2 {
			minimum = 2
		}
		value, consumed, err := readNumber(input, minimum, 2)
		if err != nil {
			return 0, err
		}
		fields.month = value
		return consumed, nil
	case 'd', 'H', 'h', 'm', 's':
		minimum, maximum := 1, 2
		if part.width == 2 {
			minimum = 2
		} else if part.width != 1 {
			return 0, invalidPattern("unsupported token %s", tokenName(part))
		}
		value, consumed, err := readNumber(input, minimum, maximum)
		if err != nil {
			return 0, err
		}
		switch part.token {
		case 'd':
			fields.day = value
		case 'H':
			fields.hour = value
		case 'h':
			fields.hour = value
			fields.hour12 = true
		case 'm':
			fields.minute = value
		case 's':
			fields.second = value
		}
		return consumed, nil
	case 'E':
		names := selected.WeekdaysShort
		if part.width == 4 {
			names = selected.Weekdays
		} else if part.width != 1 && part.width != 3 {
			return 0, invalidPattern("unsupported token %s", tokenName(part))
		}
		index, consumed, err := matchName(input, names[:])
		if err != nil {
			return 0, err
		}
		fields.weekday = index
		return consumed, nil
	case 'a':
		if part.width != 1 {
			return 0, invalidPattern("unsupported token %s", tokenName(part))
		}
		if strings.HasPrefix(strings.ToLower(input), strings.ToLower(selected.AM)) {
			fields.meridiem = 0
			return len(selected.AM), nil
		}
		if strings.HasPrefix(strings.ToLower(input), strings.ToLower(selected.PM)) {
			fields.meridiem = 1
			return len(selected.PM), nil
		}
		return 0, parseError("expected day period")
	}
	return 0, invalidPattern("unsupported token %s", tokenName(part))
}

func readNumber(input string, minimum, maximum int) (int, int, error) {
	length := 0
	for length < len(input) && length < maximum && input[length] >= '0' && input[length] <= '9' {
		length++
	}
	if length < minimum {
		return 0, 0, parseError("expected a number")
	}
	value, err := strconv.Atoi(input[:length])
	if err != nil {
		return 0, 0, parseError("invalid number")
	}
	return value, length, nil
}

func matchName(input string, names []string) (int, int, error) {
	bestIndex, bestLength := -1, 0
	for index, name := range names {
		if len(name) > bestLength && len(input) >= len(name) && strings.EqualFold(input[:len(name)], name) {
			bestIndex, bestLength = index, len(name)
		}
	}
	if bestIndex < 0 {
		return 0, 0, parseError("unrecognized localized name")
	}
	return bestIndex, bestLength, nil
}

func twoDigitYear(value, referenceYear int) int {
	candidate := referenceYear/100*100 + value
	if candidate-referenceYear > 50 {
		candidate -= 100
	} else if referenceYear-candidate > 50 {
		candidate += 100
	}
	return candidate
}

func expandPattern(pattern string, selected locale.Locale, depth int) ([]patternPart, error) {
	if depth > 4 {
		return nil, invalidPattern("recursive localized pattern")
	}
	parts, err := tokenize(pattern)
	if err != nil {
		return nil, err
	}
	result := make([]patternPart, 0, len(parts))
	for index := 0; index < len(parts); index++ {
		part := parts[index]
		if part.token == 'P' && index+1 < len(parts) && parts[index+1].token == 'p' {
			timePart := parts[index+1]
			if part.width < 1 || part.width > 4 || timePart.width < 1 || timePart.width > 4 {
				return nil, invalidPattern("unsupported localized date-time token")
			}
			dateParts, err := expandPattern(selected.DateFormats[part.width-1], selected, depth+1)
			if err != nil {
				return nil, err
			}
			timeParts, err := expandPattern(selected.TimeFormats[timePart.width-1], selected, depth+1)
			if err != nil {
				return nil, err
			}
			result = append(result, dateParts...)
			if selected.DateTimeJoin != "" {
				result = append(result, patternPart{text: selected.DateTimeJoin})
			}
			result = append(result, timeParts...)
			index++
			continue
		}
		if part.token != 'P' && part.token != 'p' {
			result = append(result, part)
			continue
		}
		if part.width < 1 || part.width > 4 {
			return nil, invalidPattern("unsupported token %s", tokenName(part))
		}
		var replacement string
		if part.token == 'P' {
			replacement = selected.DateFormats[part.width-1]
		} else {
			replacement = selected.TimeFormats[part.width-1]
		}
		expanded, err := expandPattern(replacement, selected, depth+1)
		if err != nil {
			return nil, err
		}
		result = append(result, expanded...)
	}
	return result, nil
}

func tokenize(pattern string) ([]patternPart, error) {
	parts := make([]patternPart, 0, len(pattern))
	var literal strings.Builder
	flushLiteral := func() {
		if literal.Len() > 0 {
			parts = append(parts, patternPart{text: literal.String()})
			literal.Reset()
		}
	}
	for index := 0; index < len(pattern); {
		if pattern[index] == '\'' {
			if index+1 < len(pattern) && pattern[index+1] == '\'' {
				literal.WriteByte('\'')
				index += 2
				continue
			}
			index++
			closed := false
			for index < len(pattern) {
				if pattern[index] == '\'' {
					if index+1 < len(pattern) && pattern[index+1] == '\'' {
						literal.WriteByte('\'')
						index += 2
						continue
					}
					index++
					closed = true
					break
				}
				r, size := rune(pattern[index]), 1
				if r >= 0x80 {
					r, size = decodeRune(pattern[index:])
				}
				literal.WriteRune(r)
				index += size
			}
			if !closed {
				return nil, invalidPattern("unterminated quoted literal")
			}
			continue
		}
		current := rune(pattern[index])
		if isPatternLetter(current) {
			flushLiteral()
			end := index + 1
			for end < len(pattern) && rune(pattern[end]) == current {
				end++
			}
			parts = append(parts, patternPart{token: current, width: end - index})
			index = end
			continue
		}
		r, size := rune(pattern[index]), 1
		if r >= 0x80 {
			r, size = decodeRune(pattern[index:])
		}
		literal.WriteRune(r)
		index += size
	}
	flushLiteral()
	return parts, nil
}

func decodeRune(value string) (rune, int) {
	return utf8.DecodeRuneInString(value)
}

func isPatternLetter(value rune) bool {
	return value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}

func tokenName(part patternPart) string {
	return strings.Repeat(string(part.token), part.width)
}

func invalidPattern(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidPattern, fmt.Sprintf(format, args...))
}

func parseError(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrParse, fmt.Sprintf(format, args...))
}

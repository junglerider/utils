package locale

import (
	"fmt"
	"strings"
)

// Locale contains the data needed by the supported localized date patterns.
type Locale struct {
	Code          string
	Aliases       []string
	Months        [12]string
	MonthsShort   [12]string
	Weekdays      [7]string
	WeekdaysShort [7]string
	AM            string
	PM            string
	DateFormats   [4]string
	TimeFormats   [4]string
	DateTimeJoin  string
}

var (
	locales = map[string]Locale{}
	aliases = map[string]string{}
)

func init() {
	if err := Register(Locale{
		Code:          "en-US",
		Aliases:       []string{"en"},
		Months:        [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		MonthsShort:   [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		Weekdays:      [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
		WeekdaysShort: [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		AM:            "AM",
		PM:            "PM",
		DateFormats:   [4]string{"MM/dd/yyyy", "MMM d, y", "MMMM d, y", "EEEE, MMMM d, y"},
		TimeFormats:   [4]string{"h:mm a", "h:mm:ss a", "h:mm:ss a", "h:mm:ss a"},
		DateTimeJoin:  " at ",
	}); err != nil {
		panic(err)
	}
}

// Register adds one locale and its accepted language tags.
func Register(value Locale) error {
	code := normalize(value.Code)
	if code == "" {
		return fmt.Errorf("datefns locale: empty locale code")
	}
	if _, exists := locales[code]; exists {
		return fmt.Errorf("datefns locale: duplicate locale code %q", value.Code)
	}
	for i := range value.Months {
		if value.Months[i] == "" || value.MonthsShort[i] == "" {
			return fmt.Errorf("datefns locale: missing month name for %q", value.Code)
		}
	}
	for i := range value.Weekdays {
		if value.Weekdays[i] == "" || value.WeekdaysShort[i] == "" {
			return fmt.Errorf("datefns locale: missing weekday name for %q", value.Code)
		}
	}
	if value.AM == "" || value.PM == "" || value.AM == value.PM {
		return fmt.Errorf("datefns locale: invalid day periods for %q", value.Code)
	}
	for _, pattern := range value.DateFormats {
		if pattern == "" {
			return fmt.Errorf("datefns locale: missing date pattern for %q", value.Code)
		}
	}
	for _, pattern := range value.TimeFormats {
		if pattern == "" {
			return fmt.Errorf("datefns locale: missing time pattern for %q", value.Code)
		}
	}
	if _, exists := aliases[code]; exists {
		return fmt.Errorf("datefns locale: duplicate locale alias %q", value.Code)
	}
	pending := make(map[string]struct{}, len(value.Aliases))
	for _, alias := range value.Aliases {
		normalized := normalize(alias)
		if normalized == "" {
			return fmt.Errorf("datefns locale: empty alias for %q", value.Code)
		}
		if _, exists := aliases[normalized]; exists {
			return fmt.Errorf("datefns locale: duplicate locale alias %q", alias)
		}
		if _, exists := pending[normalized]; exists || normalized == code {
			return fmt.Errorf("datefns locale: duplicate locale alias %q", alias)
		}
		pending[normalized] = struct{}{}
	}

	value.Code = code
	value.Aliases = append([]string(nil), value.Aliases...)
	locales[code] = value
	aliases[code] = code
	for _, alias := range value.Aliases {
		aliases[normalize(alias)] = code
	}
	return nil
}

// Lookup returns the registered locale for a language tag.
func Lookup(code string) (Locale, bool) {
	normalized := normalize(code)
	if normalized == "" {
		normalized = "en-us"
	}
	canonical, ok := aliases[normalized]
	if !ok {
		return Locale{}, false
	}
	value, ok := locales[canonical]
	return value, ok
}

func normalize(code string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), "_", "-"))
}

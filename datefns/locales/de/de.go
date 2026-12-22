package de

import "github.com/junglerider/utils/datefns/internal/locale"

func init() {
	if err := locale.Register(locale.Locale{
		Code:          "de-DE",
		Aliases:       []string{"de"},
		Months:        [12]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
		MonthsShort:   [12]string{"Jan", "Feb", "Mär", "Apr", "Mai", "Jun", "Jul", "Aug", "Sep", "Okt", "Nov", "Dez"},
		Weekdays:      [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"},
		WeekdaysShort: [7]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"},
		AM:            "vorm.",
		PM:            "nachm.",
		DateFormats:   [4]string{"dd.MM.yyyy", "d. MMM y", "d. MMMM y", "EEEE, d. MMMM y"},
		TimeFormats:   [4]string{"HH:mm", "HH:mm:ss", "HH:mm:ss", "HH:mm:ss"},
		DateTimeJoin:  " um ",
	}); err != nil {
		panic(err)
	}
}

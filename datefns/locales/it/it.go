package it

import "github.com/junglerider/utils/datefns/internal/locale"

func init() {
	if err := locale.Register(locale.Locale{
		Code:          "it-IT",
		Aliases:       []string{"it"},
		Months:        [12]string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"},
		MonthsShort:   [12]string{"gen", "feb", "mar", "apr", "mag", "giu", "lug", "ago", "set", "ott", "nov", "dic"},
		Weekdays:      [7]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"},
		WeekdaysShort: [7]string{"dom", "lun", "mar", "mer", "gio", "ven", "sab"},
		AM:            "AM",
		PM:            "PM",
		DateFormats:   [4]string{"dd/MM/yyyy", "d MMM y", "d MMMM y", "EEEE d MMMM y"},
		TimeFormats:   [4]string{"HH:mm", "HH:mm:ss", "HH:mm:ss", "HH:mm:ss"},
		DateTimeJoin:  " alle ",
	}); err != nil {
		panic(err)
	}
}

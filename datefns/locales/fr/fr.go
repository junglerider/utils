package fr

import "github.com/junglerider/utils/datefns/internal/locale"

func init() {
	if err := locale.Register(locale.Locale{
		Code:          "fr-FR",
		Aliases:       []string{"fr"},
		Months:        [12]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
		MonthsShort:   [12]string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."},
		Weekdays:      [7]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"},
		WeekdaysShort: [7]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."},
		AM:            "AM",
		PM:            "PM",
		DateFormats:   [4]string{"dd/MM/yyyy", "d MMM y", "d MMMM y", "EEEE d MMMM y"},
		TimeFormats:   [4]string{"HH:mm", "HH:mm:ss", "HH:mm:ss", "HH:mm:ss"},
		DateTimeJoin:  " à ",
	}); err != nil {
		panic(err)
	}
}

package format

import (
	"strconv"
	"time"
)

// Layout is one of the fixed date layouts below. Its value is the id the
// browser receives.
type Layout string

// The layouts, with their output for 2026-12-17 14:05:09 local time at offset
// -180. Numeric fields are zero-padded (year 4, the others 2) but the day of
// the named forms.
const (
	ISODate     Layout = "isoDate"     // 2026-12-17
	ISODateTime Layout = "isoDateTime" // 2026-12-17T14:05:09-03:00 (Z at offset 0)
	DMY         Layout = "dmy"         // 17/12/2026
	DMYHM       Layout = "dmyHM"       // 17/12/2026 14:05
	MDY         Layout = "mdy"         // 12/17/2026
	HM          Layout = "hm"          // 14:05
	HMS         Layout = "hms"         // 14:05:09
	DateLongPT  Layout = "dateLongPT"  // 17 de dezembro de 2026
	DateShortPT Layout = "dateShortPT" // 17 dez 2026
	MonthYearPT Layout = "monthYearPT" // dezembro de 2026
	WeekdayPT   Layout = "weekdayPT"   // quinta-feira
	DateLongEN  Layout = "dateLongEN"  // December 17, 2026
	DateShortEN Layout = "dateShortEN" // Dec 17, 2026
	MonthYearEN Layout = "monthYearEN" // December 2026
	WeekdayEN   Layout = "weekdayEN"   // Thursday
)

var (
	monthsPT      = [12]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}
	monthsShortPT = [12]string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"}
	weekdaysPT    = [7]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}
	monthsEN      = [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	monthsShortEN = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	weekdaysEN    = [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
)

const (
	maxOffset = 840                // minutes, ±14:00
	minLocal  = -62135596800000    // 0001-01-01T00:00:00.000
	maxLocal  = 253402300799999    // 9999-12-31T23:59:59.999
	offsetMs  = maxOffset * 60_000 // the largest shift of an offset
)

// Date writes the instant ms (Unix milliseconds) at a fixed offset (minutes
// east of UTC, -840 to 840) in a layout. It gives "" for an offset out of
// range, a local time outside the years 1 to 9999, or a layout not listed.
// The calendar is the proleptic Gregorian one, without leap seconds.
//
//	Date(1797527109000, DMY, -180)          // "17/12/2026"
//	Date(1797527109000, ISODateTime, -180)  // "2026-12-17T14:05:09-03:00"
//	Date(1797527109000, WeekdayPT, -180)    // "quinta-feira"
func Date(ms int, layout Layout, offset int) string {
	if offset < -maxOffset || offset > maxOffset || int64(ms) < minLocal-offsetMs || int64(ms) > maxLocal+offsetMs {
		return ""
	}
	local := int64(ms) + int64(offset)*60_000
	if local < minLocal || local > maxLocal {
		return ""
	}
	t := time.UnixMilli(local).UTC()
	year, month, day := t.Date()
	m := int(month) - 1
	date := pad(day, 2) + "/" + pad(int(month), 2) + "/" + pad(year, 4)
	switch layout {
	case ISODate:
		return pad(year, 4) + "-" + pad(int(month), 2) + "-" + pad(day, 2)
	case ISODateTime:
		return pad(year, 4) + "-" + pad(int(month), 2) + "-" + pad(day, 2) + "T" + clock(t) + zone(offset)
	case DMY:
		return date
	case DMYHM:
		return date + " " + clock(t)[:5]
	case MDY:
		return pad(int(month), 2) + "/" + pad(day, 2) + "/" + pad(year, 4)
	case HM:
		return clock(t)[:5]
	case HMS:
		return clock(t)
	case DateLongPT:
		return strconv.Itoa(day) + " de " + monthsPT[m] + " de " + pad(year, 4)
	case DateShortPT:
		return strconv.Itoa(day) + " " + monthsShortPT[m] + " " + pad(year, 4)
	case MonthYearPT:
		return monthsPT[m] + " de " + pad(year, 4)
	case WeekdayPT:
		return weekdaysPT[t.Weekday()]
	case DateLongEN:
		return monthsEN[m] + " " + strconv.Itoa(day) + ", " + pad(year, 4)
	case DateShortEN:
		return monthsShortEN[m] + " " + strconv.Itoa(day) + ", " + pad(year, 4)
	case MonthYearEN:
		return monthsEN[m] + " " + pad(year, 4)
	case WeekdayEN:
		return weekdaysEN[t.Weekday()]
	}
	return ""
}

// clock is hh:mm:ss on the 24-hour clock.
func clock(t time.Time) string {
	return pad(t.Hour(), 2) + ":" + pad(t.Minute(), 2) + ":" + pad(t.Second(), 2)
}

// zone is Z for offset 0, else ±hh:mm.
func zone(offset int) string {
	sign := "+"
	switch {
	case offset == 0:
		return "Z"
	case offset < 0:
		sign, offset = "-", -offset
	}
	return sign + pad(offset/60, 2) + ":" + pad(offset%60, 2)
}

// pad writes a non-negative n with at least width digits.
func pad(n, width int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

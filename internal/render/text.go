package render

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Scalar is the set of types that have a text form: the scalars of the
// wire format (see Descriptor), whose values the browser holds exactly.
type Scalar interface {
	~bool | ~string | ~int | ~float64
}

// Format returns the text form of v, the same text the browser shows for the
// value: integers in decimal, booleans as true or false, strings unchanged,
// and floating-point numbers as JavaScript writes them. It also takes an
// int64, the type reflect gives for every integer, which has the same text
// as an int.
func Format[T Scalar | ~int64](v T) string {
	// reflect rather than a type switch, so named types work.
	return FormatValue(reflect.ValueOf(v))
}

// FormatValue is Format of a value that reflect holds: a bool, string,
// int or float64, or a type based on one.
func FormatValue(value reflect.Value) string {
	switch value.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(value.Bool())
	case reflect.String:
		return ValidUTF8(value.String())
	case reflect.Float64:
		return floatText(value.Float(), 64)
	}
	return strconv.FormatInt(value.Int(), 10)
}

// ValidUTF8 returns s with each ill-formed sequence replaced by U+FFFD, as
// the browser's UTF-8 decoder reads it: one replacement for each maximal
// prefix of a valid sequence, and one for each other stray byte. A string
// that is not valid UTF-8 then shows the same on the server and in the
// browser, and fits in JSON.
func ValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r == utf8.RuneError && n == 1 {
			n = invalidPrefix(s)
			b.WriteRune(utf8.RuneError)
		} else {
			b.WriteString(s[:n])
		}
		s = s[n:]
	}
	return b.String()
}

// invalidPrefix returns the length of the ill-formed sequence that starts
// s: the lead byte and the bytes after it that could still have continued
// a valid sequence (the Unicode "maximal subpart"), or 1.
func invalidPrefix(s string) int {
	lo, hi, size := byte(0x80), byte(0xbf), 0
	switch c := s[0]; {
	case 0xc2 <= c && c <= 0xdf:
		size = 2
	case c == 0xe0:
		size, lo = 3, 0xa0
	case c == 0xed:
		size, hi = 3, 0x9f
	case 0xe1 <= c && c <= 0xef:
		size = 3
	case c == 0xf0:
		size, lo = 4, 0x90
	case c == 0xf4:
		size, hi = 4, 0x8f
	case 0xf1 <= c && c <= 0xf3:
		size = 4
	default:
		return 1
	}
	n := 1
	for n < size && n < len(s) && lo <= s[n] && s[n] <= hi {
		n, lo, hi = n+1, 0x80, 0xbf
	}
	return n
}

// floatText writes f as JavaScript's Number-to-string does: the shortest
// digits that read back as f, laid out without an exponent while the decimal
// point stays within 21 digits to the right and 6 zeros to the left.
func floatText(f float64, bitSize int) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0" // also for negative zero, as in JavaScript
	}
	sign := ""
	if f < 0 {
		sign, f = "-", -f
	}
	// 'e' with precision -1 gives the shortest digits as d.ddde±xx.
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, bitSize), "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	exp, _ := strconv.Atoi(exponent)
	point := exp + 1 // number of digits before the decimal point

	switch {
	case len(digits) <= point && point <= 21:
		return sign + digits + strings.Repeat("0", point-len(digits))
	case 0 < point && point <= 21:
		return sign + digits[:point] + "." + digits[point:]
	case -6 < point && point <= 0:
		return sign + "0." + strings.Repeat("0", -point) + digits
	}
	if len(digits) > 1 {
		digits = digits[:1] + "." + digits[1:]
	}
	if exp < 0 {
		return sign + digits + "e-" + strconv.Itoa(-exp)
	}
	return sign + digits + "e+" + strconv.Itoa(exp)
}

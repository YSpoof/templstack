package rx

import (
	"strconv"
	"strings"
)

// ParsedInt is the result of ParseInt.
type ParsedInt struct {
	Value int
	OK    bool
}

// ParseInt reads s as a decimal int: ASCII digits after an optional + or
// -, within the 64-bit range. Otherwise OK is false and Value is 0. A
// reactive expression may call it; the browser gives the same result.
func ParseInt(s string) ParsedInt {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		// strconv returns the range limit on overflow.
		return ParsedInt{}
	}
	return ParsedInt{Value: int(n), OK: true}
}

// Bounds of ParseDecimal: a result has at most 19 significant digits, so a
// text of 64 bytes leaves room for zeros and an exponent; 10^18 is the
// largest power of ten in an int64.
const (
	maxDecimalBytes  = 64
	maxDecimalPlaces = 18
	maxDecimalDigits = 19
)

// ParseDecimal reads s as a decimal number and returns it times 10^places
// as an int, so ParseDecimal("12.5", 2) is 1250, the cents of 12.50. OK is
// false and Value 0 when s is not a number of the grammar below, when the
// number has a part finer than 10^-places, when the result is outside the
// 64-bit range, when s is over 64 bytes, and when places is outside 0 to
// 18. A reactive expression may call it; the browser gives the same
// result. Digits are read as digits, never through a float.
//
// The grammar is the one the form decoding accepts for a float64 field,
// after the same trim of space, tab, line feed, form feed and carriage
// return at both ends: an optional -, digits with an optional . and digits
// or a . and digits, then an optional e or E, an optional + or -, and
// digits. So 1e3 is 1000, and unlike ParseInt there is no +, and the empty
// text is not OK. The places are checked by value: 1.500 is 150 with 2
// places, 1.005 is not OK. A zero number is 0 whatever its exponent.
func ParseDecimal(s string, places int) ParsedInt {
	if len(s) > maxDecimalBytes || places < 0 || places > maxDecimalPlaces {
		return ParsedInt{}
	}
	s = strings.Trim(s, " \t\n\f\r")
	negative := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, s := leadingDigits(s)
	frac, point := "", false
	if strings.HasPrefix(s, ".") {
		point = true
		frac, s = leadingDigits(s[1:])
	}
	if whole == "" && frac == "" || whole != "" && point && frac == "" {
		return ParsedInt{}
	}
	exp, ok := 0, true
	if s != "" {
		if s[0] != 'e' && s[0] != 'E' {
			return ParsedInt{}
		}
		exp, ok = exponent(s[1:])
		if !ok {
			return ParsedInt{}
		}
	}
	digits := strings.TrimLeft(whole+frac, "0")
	if digits == "" {
		return ParsedInt{OK: true}
	}
	shift := places + exp - len(frac)
	if shift >= 0 {
		if len(digits)+shift > maxDecimalDigits {
			return ParsedInt{}
		}
	} else {
		keep := len(digits) + shift
		if keep <= 0 || keep > maxDecimalDigits || strings.Trim(digits[keep:], "0") != "" {
			return ParsedInt{}
		}
		digits, shift = digits[:keep], 0
	}
	// At most 19 digits: the magnitude fits a uint64.
	var magnitude uint64
	for i := 0; i < len(digits); i++ {
		magnitude = magnitude*10 + uint64(digits[i]-'0')
	}
	for ; shift > 0; shift-- {
		magnitude *= 10
	}
	switch {
	case negative && magnitude <= 1<<63:
		return ParsedInt{Value: int(-magnitude), OK: true}
	case !negative && magnitude < 1<<63:
		return ParsedInt{Value: int(magnitude), OK: true}
	}
	return ParsedInt{}
}

// leadingDigits splits s after its ASCII digits.
func leadingDigits(s string) (digits, rest string) {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	return s[:n], s[n:]
}

// exponent reads the digits of an exponent after its e: an optional sign,
// then digits to the end. A value beyond four significant digits reads as
// 10000 (or -10000), where any non-zero number is out of range anyway.
func exponent(s string) (int, bool) {
	negative := strings.HasPrefix(s, "-")
	if negative || strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	digits, rest := leadingDigits(s)
	if digits == "" || rest != "" {
		return 0, false
	}
	digits = strings.TrimLeft(digits, "0")
	n := 10000
	if len(digits) <= 4 {
		n = 0
		for i := 0; i < len(digits); i++ {
			n = n*10 + int(digits[i]-'0')
		}
	}
	if negative {
		n = -n
	}
	return n, true
}

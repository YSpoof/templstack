package format

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Style chooses the separators of a number.
type Style string

const (
	PT    Style = "pt"    // 1.234,56
	EN    Style = "en"    // 1,234.56
	Plain Style = "plain" // 1234.56, for the value of a number input
)

// Currency is one of the currencies Money writes.
type Currency string

const (
	BRL Currency = "brl" // R$ 1.234,56, U+00A0 after R$
	USD Currency = "usd" // $1,234.56
)

// maxPlaces is the largest number of decimals Decimal and Fixed write.
const maxPlaces = 18

// separators returns the group and decimal separators of s, ok false for a
// style not listed.
func separators(s Style) (group, point string, ok bool) {
	switch s {
	case PT:
		return ".", ",", true
	case EN:
		return ",", ".", true
	case Plain:
		return "", ".", true
	}
	return "", "", false
}

// Number writes n in decimal, its digits grouped by three from the right.
// It gives "" for a style not listed.
//
//	Number(-1234567, PT)  // "-1.234.567"
//	Number(1234567, EN)   // "1,234,567"
//	Number(1234567, Plain) // "1234567"
func Number(n int, s Style) string {
	return Decimal(n, 0, s)
}

// Decimal writes units / 10^places with exactly places decimals, the integer
// part grouped, by integer digit work: no float. It gives "" for places
// outside 0 to 18 or a style not listed. A zero has no minus.
//
//	Decimal(123456, 2, PT)  // "1.234,56"
//	Decimal(-5, 2, PT)      // "-0,05"
//	Decimal(7, 0, EN)       // "7"
func Decimal(units int, places int, s Style) string {
	if places < 0 || places > maxPlaces {
		return ""
	}
	digits := strconv.FormatUint(magnitude(units), 10)
	return digitsText(digits, places, units < 0, s)
}

// Money writes cents in a currency's form, two decimals. It gives "" for a
// currency not listed.
//
//	Money(123456, BRL)  // "R$ 1.234,56", U+00A0 after R$
//	Money(-123456, USD) // "-$1,234.56"
func Money(cents int, c Currency) string {
	var sign string
	if cents < 0 {
		sign = "-"
	}
	switch c {
	case BRL:
		return sign + "R$ " + digitsText(strconv.FormatUint(magnitude(cents), 10), 2, false, PT)
	case USD:
		return sign + "$" + digitsText(strconv.FormatUint(magnitude(cents), 10), 2, false, EN)
	}
	return ""
}

// Fixed writes f with exactly places decimals, rounded half away from zero
// on f's exact binary value, the integer part grouped. It gives "" for NaN,
// an infinity, |f| of 1e21 or more, places outside 0 to 18 or a style not
// listed. A result whose digits are all zero has no minus.
//
//	Fixed(2.5, 0, PT)     // "3"
//	Fixed(1.005, 2, PT)   // "1,00": 1.005 is 1.00499999999999989...
//	Fixed(-0.001, 2, EN)  // "0.00"
func Fixed(f float64, places int, s Style) string {
	if math.IsNaN(f) || math.Abs(f) >= 1e21 || places < 0 || places > maxPlaces {
		return ""
	}
	r := new(big.Rat).SetFloat64(math.Abs(f))
	r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)))
	q, rem := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	if rem.Lsh(rem, 1).Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	return digitsText(q.String(), places, math.Signbit(f), s)
}

// Plural gives one when n is 1 or -1, else other: the word only.
//
//	Number(n, PT) + " " + Plural(n, "item", "itens")
func Plural(n int, one, other string) string {
	if n == 1 || n == -1 {
		return one
	}
	return other
}

// magnitude is |n|, exact for math.MinInt64.
func magnitude(n int) uint64 {
	if n < 0 {
		return -uint64(n)
	}
	return uint64(n)
}

// digitsText writes the decimal digits of a magnitude as places decimals in
// style s, with a minus when negative and some digit is not zero.
func digitsText(digits string, places int, negative bool, s Style) string {
	group, point, ok := separators(s)
	if !ok {
		return ""
	}
	if len(digits) <= places {
		digits = strings.Repeat("0", places+1-len(digits)) + digits
	}
	whole, frac := digits[:len(digits)-places], digits[len(digits)-places:]
	var b strings.Builder
	if negative && strings.Trim(digits, "0") != "" {
		b.WriteByte('-')
	}
	for i := range len(whole) {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(group)
		}
		b.WriteByte(whole[i])
	}
	if places > 0 {
		b.WriteString(point + frac)
	}
	return b.String()
}

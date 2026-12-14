package cases

import (
	"strconv"
	"strings"

	"github.com/yspoof/templstack/rx"
)

// A copy of the functions of examples/money/money.go, which is a command
// and cannot be imported. TestMoneyCopy keeps each function and constant
// here equal to the example's; pow10 is the one of parse.go.

// maxAmount is the largest amount parseDecimal accepts, so that a price
// times a quantity stays inside int.
const maxAmount = 999_999_999

// parseDecimal reads text such as "1.234,56", with a dot between groups of
// thousands and a comma before the decimals, as a whole number of
// 10^-places: "1.234,56" with places 2 is 123456. Decimals past places
// round half up, a negative half away from zero. OK is false for anything
// else and for amounts above maxAmount.
func parseDecimal(s string, places int) rx.ParsedInt {
	parts := strings.Split(strings.TrimSpace(s), ",")
	if len(parts) > 2 || len(parts) == 2 && len(parts[1]) == 0 {
		return rx.ParsedInt{}
	}
	groups := strings.Split(parts[0], ".")
	for i, g := range groups {
		digits := len(g)
		if i == 0 && (strings.HasPrefix(g, "-") || strings.HasPrefix(g, "+")) {
			digits--
		}
		if digits == 0 || i > 0 && digits != 3 || i == 0 && len(groups) > 1 && digits > 3 {
			return rx.ParsedInt{}
		}
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	digits := strings.ReplaceAll(parts[0], ".", "") + frac
	if len(digits) > 15 {
		return rx.ParsedInt{}
	}
	n := rx.ParseInt(digits)
	if !n.OK {
		return rx.ParsedInt{}
	}
	value := 0
	if len(frac) <= places {
		value = n.Value * pow10(places-len(frac))
	} else {
		value = roundDiv(n.Value, pow10(len(frac)-places))
	}
	if value > maxAmount || value < -maxAmount {
		return rx.ParsedInt{}
	}
	return rx.ParsedInt{Value: value, OK: true}
}

// roundDiv divides n by d, which is positive, rounding half up; a negative
// half rounds away from zero.
func roundDiv(n, d int) int {
	q := n / d
	r := n % d
	if 2*r >= d {
		q++
	} else if -2*r >= d {
		q--
	}
	return q
}

// lineTotal is the total of a line in cents: a price in cents times a
// quantity in thousandths.
func lineTotal(cents, milli int) int { return roundDiv(cents*milli, 1000) }

// formatCents writes cents as "R$ 1.234,56", a negative amount as
// "-R$ 1.234,56".
func formatCents(c int) string {
	sign := ""
	if c < 0 {
		sign = "-"
		c = -c
	}
	units := c / 100
	groups := ""
	for units >= 1000 {
		groups = "." + pad(units%1000, 3) + groups
		units /= 1000
	}
	return sign + "R$ " + strconv.Itoa(units) + groups + "," + pad(c%100, 2)
}

// pad writes n with leading zeros up to width digits.
func pad(n, width int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// totalText is what the page shows for a price and a quantity as typed.
func totalText(price, qty string) string {
	p := parseDecimal(price, 2)
	if !p.OK {
		return "the price is no amount such as 1.234,56"
	}
	q := parseDecimal(qty, 3)
	if !q.OK {
		return "the quantity is no number such as 1,5"
	}
	return formatCents(lineTotal(p.Value, q.Value))
}

// lineCents is the total in cents, or 0 while the input is not valid.
func lineCents(price, qty string) int {
	p := parseDecimal(price, 2)
	q := parseDecimal(qty, 3)
	if !p.OK || !q.OK {
		return 0
	}
	return lineTotal(p.Value, q.Value)
}

// Money runs the example's functions on both sides.
var Money = map[string]any{
	"moneyParse":    func(s string) rx.ParsedInt { return parseDecimal(s, 2) },
	"moneyQuantity": func(s string) rx.ParsedInt { return parseDecimal(s, 3) },
	"moneyRound":    func(n, d int) int { return roundDiv(n, d) },
	"moneyLine":     func(cents, milli int) int { return lineTotal(cents, milli) },
	"moneyFormat":   func(c int) string { return formatCents(c) },
	"moneyText":     func(price, qty string) string { return totalText(price, qty) },
	"moneyCents":    func(price, qty string) int { return lineCents(price, qty) },
}

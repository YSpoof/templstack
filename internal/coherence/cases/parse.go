package cases

import (
	"strings"

	"github.com/yspoof/templstack/rx"
)

// parseCents reads "1.234,56", "1234,5" or "-0,50" as cents. Groups of
// thousands have three digits; decimals past the second round half away
// from zero. OK is false for anything else. It is the example of
// docs/functions.md and design decision 10.
func parseCents(s string) rx.ParsedInt {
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
	digits := strings.Join(groups, "") + frac
	if len(digits) > 16 { // keeps value * 100 inside int
		return rx.ParsedInt{}
	}
	n := rx.ParseInt(digits)
	if !n.OK {
		return rx.ParsedInt{}
	}
	if len(frac) <= 2 {
		return rx.ParsedInt{Value: n.Value * pow10(2-len(frac)), OK: true}
	}
	p := pow10(len(frac) - 2)
	q := n.Value / p
	r := n.Value % p
	if 2*r >= p {
		q++
	} else if -2*r >= p {
		q--
	}
	return rx.ParsedInt{Value: q, OK: true}
}

func pow10(n int) int {
	p := 1
	for i := 0; i < n; i++ {
		p *= 10
	}
	return p
}

// Parsing covers rx.ParseInt and parsing built from the mapped calls.
var Parsing = map[string]any{
	"parseInt":      func(s string) rx.ParsedInt { return rx.ParseInt(s) },
	"parseIntValue": func(s string) int { return rx.ParseInt(s).Value },
	"parseDecimal":  func(s string) rx.ParsedInt { return rx.ParseDecimal(s, 2) },
	// The texts of the scenarios of ParseDecimal with 2 places: cents,
	// exponents, places by value, space, texts of no grammar and the bounds.
	"parseDecimalTable": func() []rx.ParsedInt {
		return []rx.ParsedInt{
			rx.ParseDecimal("12", 2), rx.ParseDecimal("12.5", 2), rx.ParseDecimal(".5", 2), rx.ParseDecimal("-0.25", 2),
			rx.ParseDecimal("007.50", 2), rx.ParseDecimal("-0", 2), rx.ParseDecimal("0e999999", 2),
			rx.ParseDecimal("1e3", 2), rx.ParseDecimal("1E3", 2), rx.ParseDecimal("1e+3", 2),
			rx.ParseDecimal("1.5e1", 2), rx.ParseDecimal("125e-2", 2), rx.ParseDecimal("1e-2", 2),
			rx.ParseDecimal("1e-3", 2), rx.ParseDecimal("1050e-3", 2), rx.ParseDecimal("1.500", 2),
			rx.ParseDecimal("1.005", 2), rx.ParseDecimal(" 1.5 ", 2), rx.ParseDecimal("\t2\n", 2),
			rx.ParseDecimal("\f3\r", 2), rx.ParseDecimal("\v1", 2), rx.ParseDecimal("\u00a01", 2),
			rx.ParseDecimal(" 1", 2), rx.ParseDecimal("1 000", 2), rx.ParseDecimal("", 2), rx.ParseDecimal(" ", 2),
			rx.ParseDecimal("+1", 2), rx.ParseDecimal("5.", 2), rx.ParseDecimal(".", 2), rx.ParseDecimal("-", 2),
			rx.ParseDecimal("e3", 2), rx.ParseDecimal("1e", 2), rx.ParseDecimal("1e+", 2), rx.ParseDecimal("Inf", 2),
			rx.ParseDecimal("Infinity", 2), rx.ParseDecimal("NaN", 2), rx.ParseDecimal("0x10", 2),
			rx.ParseDecimal("0x1p3", 2), rx.ParseDecimal("1_000", 2), rx.ParseDecimal("1,5", 2),
			rx.ParseDecimal("١", 2), rx.ParseDecimal("92233720368547758.07", 2),
			rx.ParseDecimal("-92233720368547758.08", 2), rx.ParseDecimal("92233720368547758.08", 2),
			rx.ParseDecimal("1e17", 2), rx.ParseDecimal("1e400", 2),
			rx.ParseDecimal("1000000000000000000000000000000000000000000000000000000000000000e-64", 2),
			rx.ParseDecimal("1000000000000000000000000000000000000000000000000000000000000000000000", 2),
		}
	},
	"parseDecimalPlaces": func() []rx.ParsedInt {
		return []rx.ParsedInt{
			rx.ParseDecimal("1", -1), rx.ParseDecimal("1.5", -1), rx.ParseDecimal("0", -1),
			rx.ParseDecimal("1", 0), rx.ParseDecimal("1.5", 0), rx.ParseDecimal("0", 0),
			rx.ParseDecimal("1", 1), rx.ParseDecimal("1.5", 1), rx.ParseDecimal("0", 1),
			rx.ParseDecimal("1", 18), rx.ParseDecimal("1.5", 18), rx.ParseDecimal("0", 18),
			rx.ParseDecimal("1", 19), rx.ParseDecimal("1.5", 19), rx.ParseDecimal("0", 19),
			rx.ParseDecimal("9.223372036854775807", 18), rx.ParseDecimal("0.000000000000000001", 18),
		}
	},
	"parseDecimalBounds": func() []rx.ParsedInt {
		return []rx.ParsedInt{rx.ParseDecimal("92233720368547758.07", 2), rx.ParseDecimal("-92233720368547758.08", 2),
			rx.ParseDecimal("92233720368547758.08", 2), rx.ParseDecimal("-92233720368547758.09", 2),
			rx.ParseDecimal("0e999999", 2), rx.ParseDecimal("1e10000", 2),
			rx.ParseDecimal("00000000000000000000000000000000000000000000000000000000000000001", 2),
			rx.ParseDecimal("0000000000000000000000000000000000000000000000000000000000000001", 2)}
	},
	"parseCents":      func(s string) rx.ParsedInt { return parseCents(s) },
	"parseLeadZeros":  func() rx.ParsedInt { return rx.ParseInt("-007") },
	"parseOutOfRange": func() rx.ParsedInt { return rx.ParseInt("9223372036854775808") },
	"parseNotPlain": func() []rx.ParsedInt {
		return []rx.ParsedInt{rx.ParseInt(""), rx.ParseInt("+"), rx.ParseInt("-"), rx.ParseInt(" 1"),
			rx.ParseInt("1_000"), rx.ParseInt("0x10"), rx.ParseInt("١")}
	},
	"parseCentsExamples": func() []rx.ParsedInt {
		return []rx.ParsedInt{parseCents("1.234,56"), parseCents("-0,50"), parseCents("1.5"),
			parseCents("1,-5"), parseCents("1,555"), parseCents("-1,555"), parseCents("1,554")}
	},
}

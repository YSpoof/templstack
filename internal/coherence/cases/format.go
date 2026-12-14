package cases

import (
	"math"

	"github.com/yspoof/templstack/rx"
)

// FormatCalls covers rx.Format, the text form of a scalar, in expressions: each
// type at its boundary values, inside concatenation, If, a derived value,
// a handler and an effect's value, and its argument's panics.
var FormatCalls = map[string]any{
	"formatInt":      func(n int) string { return rx.Format(n) },
	"formatFloat":    func(f float64) string { return rx.Format(f) },
	"formatBool":     func(b bool) string { return rx.Format(b) },
	"formatString":   func(s string) string { return rx.Format(s) },
	"formatNamed":    func(c Celsius) string { return rx.Format(c) },
	"formatConstant": func() string { return rx.Format(math.MinInt64) + " " + rx.Format(1e21) + " " + rx.Format(1e-7) },
	"formatConcat":   func(pct float64) string { return rx.Format(pct) + "%" },
	"formatInIf":     func(c bool, n int, f float64) string { return rx.If(c, rx.Format(n), rx.Format(f)) },
	"formatDerived":  func(total rx.Computed[int]) string { return "total " + rx.Format(total.Get()) },
	"formatHandler": func(s rx.Signal[float64], out rx.Signal[string]) {
		out.Set(rx.Format(s.Get()/2) + "px")
	},
	// The value an effect watches: the text changes only when the bool does.
	"formatEffectValue": func(q rx.Signal[string]) string { return rx.Format(len(q.Get()) > 2) },
	"formatDivision":    func(d int) string { return rx.Format(10 / d) },
	// Both may panic: Go runs the call first, as JavaScript does here.
	"formatIndexFirst": func(s []int, t []string, i, j int) string { return rx.Format(s[i]) + t[j] },
	"formatTwoIndexes": func(s []int, i, j int) string { return rx.Format(s[i]) + rx.Format(s[j]) },
}

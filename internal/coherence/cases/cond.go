package cases

import "github.com/yspoof/templstack/rx"

// Cond covers rx.If, including that both values are always evaluated.
var Cond = map[string]any{
	"condString": func(open bool) string { return rx.If(open, "shown", "hidden") },
	"condEager":  func(n int) int { return rx.If(n != 0, 10/n, 0) },
	"condInt":    func(c bool, a, b int) int { return rx.If(c, a, b) },
	"condFloat":  func(c bool, a, b float64) float64 { return rx.If(c, a, b) },
	"condBool":   func(c, a bool) bool { return rx.If(c, a, !a) },
	// The untyped constants take the type float64 from the other value.
	"condFloatAndConstant": func(c bool, x float64) float64 { return rx.If(c, x, 1) },
	"condMixedConstants":   func(c bool) float64 { return rx.If(c, 1, 2.5) },
}

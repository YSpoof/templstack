package cases

// limit is a named constant used from inside an expression. It must reach the
// translation as its value, never as a capture.
const limit = 1000

// Constant covers constant expressions, which Go folds before translation.
var Constant = map[string]any{
	"constIntDivision":   func() int { return 7 / 2 },
	"constSum":           func() int { return 1 + 2 },
	"constShift":         func(n int) int { return n + 1<<40 },
	"constNamed":         func(n int) int { return n + limit },
	"constNegative":      func(n int) int { return n - -5 },
	"constMaxInt":        func() int { return 1<<63 - 1 },
	"constMinInt":        func() int { return -1 << 63 },
	"constUntypedFloat":  func(x float64) float64 { return x + 1 },
	"constFloatDivision": func() float64 { return 1.0 / 3 },
	"constFloatLarge":    func() float64 { return 1e21 },
	"constFloatTiny":     func() float64 { return 5e-324 },
	// A constant -0.0 is exact zero in Go, so the result is positive zero.
	"constNegativeZero":  func() float64 { return -0.0 },
	"constStringEscapes": func() string { return "a\x00\"\\\n 😀" },
	"constBool":          func() bool { return limit > 1 },
}

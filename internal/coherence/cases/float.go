package cases

// Float covers every float64 operator and the conversion from int.
var Float = map[string]any{
	"floatAdd":          func(a, b float64) float64 { return a + b },
	"floatSub":          func(a, b float64) float64 { return a - b },
	"floatMul":          func(a, b float64) float64 { return a * b },
	"floatDiv":          func(a, b float64) float64 { return a / b },
	"floatNeg":          func(a float64) float64 { return -a },
	"floatEqual":        func(a, b float64) bool { return a == b },
	"floatNotEqual":     func(a, b float64) bool { return a != b },
	"floatLess":         func(a, b float64) bool { return a < b },
	"floatLessEqual":    func(a, b float64) bool { return a <= b },
	"floatGreater":      func(a, b float64) bool { return a > b },
	"floatGreaterEqual": func(a, b float64) bool { return a >= b },
	"floatSelfEqual":    func(a float64) bool { return a == a },
	"floatFromInt":      func(n int) float64 { return float64(n) },
	"floatFromIntSum":   func(a, b int) float64 { return float64(a) + float64(b) },
}

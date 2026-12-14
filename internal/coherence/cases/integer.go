package cases

// Integer covers every int operator, one case each, so a failure names the
// operator.
var Integer = map[string]any{
	"intAdd":          func(a, b int) int { return a + b },
	"intSub":          func(a, b int) int { return a - b },
	"intMul":          func(a, b int) int { return a * b },
	"intDiv":          func(a, b int) int { return a / b },
	"intRem":          func(a, b int) int { return a % b },
	"intNeg":          func(a int) int { return -a },
	"intEqual":        func(a, b int) bool { return a == b },
	"intNotEqual":     func(a, b int) bool { return a != b },
	"intLess":         func(a, b int) bool { return a < b },
	"intLessEqual":    func(a, b int) bool { return a <= b },
	"intGreater":      func(a, b int) bool { return a > b },
	"intGreaterEqual": func(a, b int) bool { return a >= b },
	// -7 is not a boundary value, but the specification names it.
	"intNegSevenDiv": func(b int) int { a := -7; return a / b },
	"intNegSevenRem": func(b int) int { a := -7; return a % b },
}

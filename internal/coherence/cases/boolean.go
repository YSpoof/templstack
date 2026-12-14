package cases

// Boolean covers the logical operators, bool comparison and short-circuit
// evaluation.
var Boolean = map[string]any{
	"boolAnd":      func(a, b bool) bool { return a && b },
	"boolOr":       func(a, b bool) bool { return a || b },
	"boolNot":      func(a bool) bool { return !a },
	"boolEqual":    func(a, b bool) bool { return a == b },
	"boolNotEqual": func(a, b bool) bool { return a != b },
	// The division panics when b is zero unless the left operand decides.
	"boolSkipRightAnd": func(a, b int) bool { return b != 0 && a/b > 1 },
	"boolSkipRightOr":  func(a, b int) bool { return b == 0 || a/b > 1 },
	"boolEveryScalar": func(on bool, n int, x float64, s string) bool {
		return on && float64(n) < x || len(s) > n
	},
}

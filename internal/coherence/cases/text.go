package cases

// Strings covers string concatenation, len and comparison.
var Strings = map[string]any{
	"stringConcat":       func(a, b string) string { return a + b },
	"stringLen":          func(s string) int { return len(s) },
	"stringLenConcat":    func(a, b string) int { return len(a + b) },
	"stringEqual":        func(a, b string) bool { return a == b },
	"stringNotEqual":     func(a, b string) bool { return a != b },
	"stringLess":         func(a, b string) bool { return a < b },
	"stringLessEqual":    func(a, b string) bool { return a <= b },
	"stringGreater":      func(a, b string) bool { return a > b },
	"stringGreaterEqual": func(a, b string) bool { return a >= b },
}

package cases

import "github.com/yspoof/templstack/rx"

// Assign covers declarations, zero values and every assignment operator.
var Assign = map[string]any{
	"assignPlain":     func(a, b int) int { x := a; x = b; return x },
	"assignAdd":       func(a, b int) int { x := a; x += b; return x },
	"assignSub":       func(a, b int) int { x := a; x -= b; return x },
	"assignMul":       func(a, b int) int { x := a; x *= b; return x },
	"assignDiv":       func(a, b int) int { x := a; x /= b; return x },
	"assignRem":       func(a, b int) int { x := a; x %= b; return x },
	"assignIncrement": func(a int) int { x := a; x++; return x },
	"assignDecrement": func(a int) int { x := a; x--; return x },
	"assignFloatOps": func(a, b float64) float64 {
		x := a
		x += b
		x = x * b
		x -= a
		x /= b
		return x
	},
	"assignStringAdd": func(a, b string) string { s := a; s += b; return s },
	"assignVarValue":  func(a int) int { var x int = a; var y = x + 1; return y },
	"assignZeroValues": func() int {
		var s string
		var f float64
		return len(s) + rx.If(f == 0, 1, 0)
	},
	"assignZeroInt":    func() int { var n int; return n },
	"assignZeroFloat":  func() float64 { var f float64; return f },
	"assignZeroString": func() string { var s string; return s },
	"assignZeroBool":   func() bool { var b bool; return b },
	"assignZeroNamed":  func() Celsius { var c Celsius; return c },
	"assignShadowSelf": func() int {
		x := 1
		{
			x := x + 1
			_ = x
		}
		return x
	},
}

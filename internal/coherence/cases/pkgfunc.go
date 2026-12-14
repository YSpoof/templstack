package cases

import "github.com/yspoof/templstack/rx"

// Cents is an amount in cents, a named int that called functions take and
// return.
type Cents int

// OrderLine is a price in cents and a quantity in thousandths.
type OrderLine struct {
	Cents int
	Milli int
}

// scale is a constant of the package, which a called function may read.
const scale = 100

// halfUpTotal rounds half up, for amounts that are not negative.
func halfUpTotal(cents, milli int) int { return (cents*milli + 500) / 1000 }

// orderTotal calls halfUpTotal for each line.
func orderTotal(lines []OrderLine) int {
	sum := 0
	for _, l := range lines {
		sum += halfUpTotal(l.Cents, l.Milli)
	}
	return sum
}

// perUnit panics with a zero n.
func perUnit(a, n int) int { return a / n }

// triple is called by both twiceTriple and tripleSquared: a shared callee,
// not a cycle.
func triple(n int) int { return 3 * n }

func twiceTriple(n int) int { return 2 * triple(n) }

func tripleSquared(n int) int { return triple(n) * triple(n) }

// scaled reads a package constant.
func scaled(n int) int { return n * scale }

// withTax takes and returns a named int.
func withTax(c Cents, percent int) Cents { return c + Cents(int(c)*percent/100) }

// warmer takes and returns a named float, and its product stands in a
// conversion to the named type.
func warmer(c Celsius, factor float64) Celsius { return Celsius(float64(c)*factor) + 1 }

// shout takes and returns a named string.
func shout(l Label) Label { return l + "!" }

// moved takes and returns a named struct.
func moved(v Vector, dx float64) Vector { return Vector{X: v.X + dx, Y: v.Y} }

// lastWord takes a named slice and returns its last element, or "".
func lastWord(w Words) string {
	if len(w) == 0 {
		return ""
	}
	return w[len(w)-1]
}

// movedX writes a field of its parameter, a copy: the caller's value stays.
func movedX(p Point) Point {
	p.X = p.X + 1
	return p
}

// fused would differ from JavaScript without its conversion.
func fused(a, b, c float64) float64 { return float64(a*b) + c }

// squared multiplies a float by itself through an assignment.
func squared(x float64) float64 {
	y := x
	y = float64(y * x)
	return y
}

// PackageFuncs covers calls of functions declared in this package: their
// bodies are translated with the expression.
var PackageFuncs = map[string]any{
	"pkgSharedTotal":     func(price, qty rx.Signal[int]) int { return halfUpTotal(price.Get(), qty.Get()) },
	"pkgSharedExample":   func() int { return halfUpTotal(1999, 1500) },
	"pkgCallsFunction":   func(lines []OrderLine) int { return orderTotal(lines) },
	"pkgPanicInside":     func(a, n int) int { return perUnit(a, n) },
	"pkgSharedCallee":    func(n int) int { return twiceTriple(n) + tripleSquared(n) },
	"pkgConstant":        func(n int) int { return scaled(n) },
	"pkgTwoCalls":        func(a, b int) int { return halfUpTotal(a, b) - halfUpTotal(b, a) },
	"pkgInHandler":       func(total rx.Signal[int], n int) { total.Set(halfUpTotal(total.Get(), n)) },
	"pkgNamedInt":        func(c Cents, percent int) Cents { return withTax(c, percent) },
	"pkgNamedFloat":      func(c Celsius, f float64) Celsius { return warmer(c, f) },
	"pkgNamedString":     func(l Label) Label { return shout(l) },
	"pkgNamedStruct":     func(v Vector, dx float64) Vector { return moved(v, dx) },
	"pkgNamedSlice":      func(w Words) string { return lastWord(w) },
	"pkgFloatConversion": func(a, b, c float64) float64 { return fused(a, b, c) },
	"pkgFloatAssign":     func(x float64) float64 { return squared(x) },
	"pkgStructCopy":      func(p Point) []Point { q := movedX(p); return []Point{p, q} },
	// Order: halfUpTotal holds no index and divides by a constant only, so
	// it is not ordered against the division; perUnit can panic and runs
	// first in Go, where it also comes first in JavaScript.
	"pkgCannotPanic":       func(a, b, d int) int { return 10/d + halfUpTotal(a, b) },
	"pkgPanicsFirst":       func(n int, s []int) int { return perUnit(7, n) + s[2] },
	"pkgDivisionStatement": func(d, a, n int) int { x := 10 / d; return x + perUnit(a, n) },
}

// Package cross calls functions of other packages: testdata/masks, which
// the tests' resolver gives (transpile.Sources), and packages it refuses.
package cross

import (
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/transpile/testdata/badhelper"
	"github.com/yspoof/templstack/internal/transpile/testdata/masks"
	"github.com/yspoof/templstack/internal/transpile/testdata/target"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var (
	n, a, d int
	s       string
	m       masks.Mask
	item    masks.Item
	label   rx.Signal[string]
)

// Digits is a function of this package with the name of one of masks.
func Digits(s string) string { return s }

// pick is generic: with Sources too, it is refused as a local function.
func pick[T any](a, b T) T { return a }

// Cases are translated.
var Cases = map[string]any{
	"crossPure":           masks.Twice(n),
	"crossChain":          masks.Quad(n),
	"crossThird":          masks.Label(s),
	"crossTwice":          masks.Twice(n) + masks.Quad(n),
	"crossMask":           masks.CPF(s),
	"crossLocal":          Digits(masks.Digits(s)),
	"crossHandler":        func() { label.Set(masks.CPF(label.Get())) },
	"crossStruct":         masks.Tag(masks.Item{Name: s, Kind: masks.Bold}),
	"crossCapturedStruct": masks.Tag(item),
	"crossMethod":         m.Apply(s),
	"crossMethodExpr":     masks.Mask.Apply(m, s),
	"crossMethodItem":     item.Label(),
	"crossConstant":       n * target.Size,
	"crossEnum":           target.High,
}

// Rejected are refused with the message after want.
var Rejected = []any{
	masks.Even(n),    // want "recursive call of masks.Even through masks.Odd is not supported"
	masks.Table(),    // want "in function masks.Table: using package variable table is not supported"
	masks.Pick(1, 2), // want "calling generic function masks.Pick is not supported"
	pick(1, 2),       // want "calling generic function pick is not supported"
	pick[int](1, 2),  // want "calling generic function pick is not supported"
	m.Grow(),         // want "the method masks.Mask.Grow has a pointer receiver: a template calls methods with value receivers only; declare it on Mask, or write a function"
	func() { f := masks.CPF; label.Set(f(s)) }, // want "using function masks.CPF except to call it is not supported"
	strings.ToTitle(s),                         // want "calling strings.ToTitle is not supported"
	templ.EscapeString(s),                      // want "calling templ.EscapeString is not supported"
	ui.LocalPath(s),                            // want "calling ui.LocalPath is not supported"
	badhelper.F(),                              // want "calling badhelper.F, whose package does not type-check: "
	target.Separator,                           // want "the constant target.Separator, which reads os.PathSeparator, depends on the target the binary is built for: "
	target.Built,                               // want "the constant target.Built, declared in built.go, a file with build constraints, depends on the target the binary is built for: "
	target.Path(s),                             // want "in function target.Path: the constant Separator, which reads os.PathSeparator, depends on the target the binary is built for: "
	func(a, d int) int { return 10/d + masks.Div(a, d) }, // want "integer division beside a call, && or || that Go runs first"
}

// Separators is a refused expression by name (transpile.TargetConstant).
var Separators = map[string]any{"crossSeparator": target.Separator}

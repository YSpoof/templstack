// Package funcvalues holds function values the translator must refuse.
// Each element of Values is given to transpile.FuncValue, each of Uses to
// transpile.Expr, under BrowserLocals; the want comment of its line gives
// part of the expected message.
package funcvalues

import (
	"strconv"
	"strings"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Order has a method.
type Order struct{ Cents int }

// Label is a method.
func (o Order) Label() string { return strconv.Itoa(o.Cents) }

func pager(n int, link func(int) string) string { return link(n) }

// selfLink passes itself on: as a value it could recurse.
func selfLink(p int) string { return pager(p-1, selfLink) }

func sum(xs ...int) int { return len(xs) }

var (
	order Order
	count rx.Signal[int]
)

// Values are refused as function values.
var Values = []any{
	order.Label,                       // want "the method order.Label as a value is not supported in a reactive expression; write a function literal that calls it"
	strings.ToUpper,                   // want "the function strings.ToUpper as a value is not supported in a reactive expression: only functions of this module translate; write a function literal"
	selfLink,                          // want "the function selfLink as a value, which calls a function taking a function, is not supported in a reactive expression: the browser could recurse through it"
	sum,                               // want "a function value of type func(xs ...int) int is not supported in a reactive expression: its parameters and its one result must be values"
	func(c rx.Signal[int]) {},         // want "a function value of type func(c rx.Signal[int])"
	func() int { return count.Get() }, // want "capturing count"
	func() { count.Set(1) },           // want "capturing count"
	func() { ui.Go("/") },             // want "navigating outside a handler"
}

// Uses are refused in expressions.
var Uses = []any{
	func(link func(int) string) string { return pager(1, func(p int) string { return link(p) }) }, // want "parameter of type func(int) string"
	// A nil function panics where Go calls it; it is no function value.
	func(n int) string { return pager(n, nil) }, // want "the function value nil is not supported in a reactive expression; give a function of this module by its name, or a function literal"
}

// Paginator is a template's function: link is a parameter of a function
// type, which a render in the browser holds.
func Paginator(page int, link func(page int) string) string {
	return link(page + 1)
}

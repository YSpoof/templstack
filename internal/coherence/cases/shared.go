package cases

import "github.com/yspoof/templstack/rx"

// Shared covers shared handler functions. Each case literal plays a
// template component: it declares shared functions and returns the handler
// under test, which the harness translates alone (form S). Its parameters
// are the handler's captures. Go calls the case literal with its inputs and
// then the handler with the rest; JavaScript runs the handler's
// translation, which carries the shared functions it calls.
var Shared = map[string]any{
	"sharedChoose": func(chosen, typed rx.Signal[string]) func() {
		choose := func() { chosen.Set(typed.Get()); typed.Set("") }
		return func() { choose() }
	},
	// One definition, called once in one branch and twice in the other.
	"sharedTwice": func(n rx.Signal[int], again bool) func() {
		bump := func() { n.Set(n.Get()*2 + 1) }
		return func() {
			if again {
				bump()
				bump()
			} else {
				bump()
			}
		}
	},
	// Two handlers of one component: the declaration is copied.
	"sharedTwoHandlersA": func(chosen, typed rx.Signal[string]) func() {
		choose := func() { chosen.Set(typed.Get()); typed.Set("") }
		return func() { choose() }
	},
	"sharedTwoHandlersB": func(chosen, typed rx.Signal[string]) func(rx.Event) {
		choose := func() { chosen.Set(typed.Get()); typed.Set("") }
		return func(e rx.Event) {
			typed.Set(e.Value())
			choose()
		}
	},
	"sharedChain": func(chosen, typed rx.Signal[string]) func() {
		clear := func() { typed.Set("") }
		choose := func() { chosen.Set(typed.Get() + "!"); clear() }
		return func() { choose() }
	},
	// The scenario "Parameters and a result".
	"sharedResult": func(total, last rx.Signal[int]) func() {
		add := func(n int) int { total.Set(total.Get() + n); return total.Get() }
		return func() { last.Set(add(5)) }
	},
	"sharedPkgFunc": func(total rx.Signal[int], cents int) func() {
		price := func(milli int) { total.Set(halfUpTotal(cents, milli)) }
		return func() { price(1500) }
	},
	"sharedEnterKey": func(chosen, typed rx.Signal[string]) func(rx.Event) {
		choose := func() { chosen.Set(typed.Get()); typed.Set("") }
		return func(e rx.Event) {
			if e.Key() == "Enter" {
				e.PreventDefault()
				choose()
			}
		}
	},
	// The statements of shared bodies run in Go's order, also across a
	// chain.
	"sharedOrder": func(log rx.Signal[string]) func() {
		step := func(s string) { log.Set(log.Get() + s) }
		both := func() { step("a"); step("b") }
		return func() {
			step("<")
			both()
			step(">")
		}
	},
	// A product in a shared body: no conversion, no fused operation.
	"sharedFloat": func(x, a, b rx.Signal[float64]) func() {
		product := func() { x.Set(a.Get() * b.Get()) }
		return func() { product() }
	},
	// x *= y in a shared body: no conversion needed, nothing fuses.
	"sharedFloatAssign": func(x, a rx.Signal[float64], b float64) func() {
		times := func() {
			v := a.Get()
			v *= b
			x.Set(v)
		}
		return func() { times() }
	},
	// Integer arithmetic of a shared body wraps as Go's does.
	"sharedIntOverflow": func(out rx.Signal[int], a, b int) func() {
		mix := func() { out.Set(a*b + a - b) }
		return func() { mix() }
	},
	// Division and remainder: a zero divisor panics on both sides.
	"sharedDivision": func(out rx.Signal[int], a, d int) func() {
		split := func() { out.Set(a/d + a%d) }
		return func() { split() }
	},
	"sharedFormat": func(out rx.Signal[string], n int, x float64, ok bool) func() {
		show := func() { out.Set(rx.Format(n) + "|" + rx.Format(x) + "|" + rx.Format(ok)) }
		return func() { show() }
	},
	// Both sides panic in the body; the effects before it stay.
	"sharedPanic": func(count rx.Signal[int], d int) func() {
		divide := func() {
			count.Set(1)
			count.Set(10 / d)
		}
		return func() {
			divide()
			count.Set(3)
		}
	},
}

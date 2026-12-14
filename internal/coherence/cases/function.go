package cases

import "github.com/yspoof/templstack/rx"

// Function covers function literals as local values and closures over the
// variables of enclosing literals.
var Function = map[string]any{
	"funcIntegerResult": func(n int) int { return n + 1 },
	"funcLocalHelper": func(n int) int {
		double := func(x int) int { return x * 2 }
		return double(n) + 1
	},
	"funcEnclosedChange": func() int {
		total := 0
		add := func() { total += 5 }
		add()
		return total
	},
	"funcArgumentOrder": func(a, b int) int {
		sub := func(x, y int) int { return x - y }
		return sub(b, a)
	},
	"funcMixedParams": func(a int, s string, f bool) int {
		if f {
			return a + len(s)
		}
		return a - len(s)
	},
	"funcNestedClosure": func(a int) int {
		outer := func(b int) int {
			inner := func(c int) int { return a*100 + b*10 + c }
			return inner(3)
		}
		return outer(2)
	},
	// a is written by bump, but every read of a happens before the call
	// it is next to: as an argument, or before an assignment of the result.
	"funcClosureWrittenArgument": func(n int) int {
		a := n
		bump := func(x int) int { a += x; return x * 2 }
		a = bump(a)
		return bump(a) + 1
	},
	// Go evaluates calls and operators left to right, so the log order is
	// fixed even though both calls write it.
	"funcCallOrder": func() string {
		log := ""
		first := func() string { log += "a"; return "1" }
		second := func() string { log += "b"; return "2" }
		both := first() + second()
		return log + both
	},
	"funcLiteralReturnsCall": func(s string) int {
		measure := func(t string) int { return len(t) }
		return measure(s + s)
	},
	// Each division below is ordered against the call: as its argument, as
	// its divisor, in an earlier statement, or with no call at all. A zero
	// divisor must panic with the same signal value on both sides.
	"funcDivisionArgument": func(count rx.Signal[int], d int) int {
		bump := func(x int) int { count.Set(count.Get() + 1); return x }
		return bump(10 / d)
	},
	"funcDivisionByCall": func(count rx.Signal[int], d int) int {
		bump := func() int { count.Set(count.Get() + 1); return d }
		return 10 / bump()
	},
	"funcDivisionOwnStatement": func(count rx.Signal[int], d int) int {
		bump := func() int { count.Set(count.Get() + 1); return 1 }
		x := 10 / d
		return x + bump()
	},
	"funcDivisionNoCall": func(count rx.Signal[int], d int) {
		count.Set(count.Get()/d + d/count.Get())
	},
	"funcCalledInPlace": func(n int) int {
		return func() int { return 2 }() + n
	},
	"funcCalledInPlaceWithArgument": func(a, b int) int {
		return func(x int) int { return x * b }(a)
	},
}

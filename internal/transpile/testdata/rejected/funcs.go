package rejected

import (
	"github.com/yspoof/templstack/internal/transpile/testdata/procpkg"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Bill has methods (methods.go).
type Bill struct{ Cents int }

func (o Bill) Total() int { return o.Cents }

var (
	bill Bill
	rate = 3
	a, d int
)

func external() int

func pick[T any](a, b T) T { return a }

func pointers(ps ...**int) int { return len(ps) }

// grown appends to its variadic parameter, whose array may be the
// caller's.
func grown(xs ...int) int {
	xs = append(xs, 1)
	return len(xs)
}

func split(n int) (int, int) { return n / 2, n % 2 }

func noop() {}

func named(n int) (r int) { return n }

func show(s rx.Signal[int]) int { return 1 }

func pointer(n int) *int { return &n }

func lineTotal(cents, milli int) int { return (cents*milli + 500) / 1000 }

func readRate() int { return rate }

func badText() string { return "\xff" }

func setRate() int {
	rate = 4
	return 1
}

func readOther() int { return procpkg.Limit }

func pendingSave() bool { return double.Pending() }

func resetSave() bool {
	signup.Reset()
	return true
}

func cancelSave() bool {
	signup.Cancel()
	return true
}

func leave() bool {
	ui.Go("/a")
	return true
}

func back() bool {
	ui.Back()
	return true
}

func refreshPage() bool {
	ui.RefreshPage()
	return true
}

func announce() bool {
	rx.Dispatch("app:saved")
	return true
}

func fact(n int) int {
	if n <= 1 {
		return 1
	}
	return n * fact(n-1)
}

func even(n int) bool {
	if n == 0 {
		return true
	}
	return odd(n - 1)
}

func odd(n int) bool {
	if n == 0 {
		return false
	}
	return even(n - 1)
}

// viaRate reaches readRate through another function.
func viaRate() int { return readRate() + 1 }

func perUnit(a, n int) int { return a / n }

func fusedRaw(a, b, c float64) float64 { return a*b + c }

func grow(x, y float64) float64 {
	x *= y
	return x
}

func withFallthrough(n int) int {
	switch n {
	case 1:
		fallthrough
	default:
		return 2
	}
}

func withDefer(n int) int {
	defer func() {}()
	return n
}

func withGoto(n int) int {
	goto end
end:
	return n
}

func withLabel(n int) int {
outer:
	for {
		break outer
	}
	return n
}

func withPanic(n int) int { panic(n) }

func withRecover(n int) int {
	recover()
	return n
}

func withPointer(n int) int {
	p := &n
	return *p
}

func withMap(n int) int {
	var m map[string]int
	return len(m) + n
}

func pointerParam(p **int) int { return 1 }

func mapParam(m map[string]int) int { return len(m) }

// callsPointer calls a function with a pointer parameter from its body.
func callsPointer(n int) int { return pointerParam(nil) + n }

// Funcs calls package functions that cannot be translated.
var Funcs = []any{
	func() int { return external() },                 // want "calling external, which has no Go body"
	func() int { return pick(1, 2) },                 // want "calling generic function pick"
	func() int { return pick[int](1, 2) },            // want "calling generic function pick"
	func() int { return pointers() },                 // want "parameter ps of pointers of type []**int"
	func() int { return grown(1) },                   // want "in function grown: append to xs, which holds a slice from elsewhere"
	func() { split(3) },                              // want "calling split, which does not return exactly one result"
	func() { noop() },                                // want "calling noop, which does not return exactly one result"
	func() int { return named(1) },                   // want "calling named, which has a named result"
	func() int { return show(count) },                // want "parameter s of show of type rx.Signal[int]"
	func() bool { return pointer(1) != nil },         // want "in function pointer: taking the address of a value is not supported"
	func() int { f := lineTotal; return f(1, 2) },    // want "using function lineTotal except to call it"
	func() int { return readRate() },                 // want "in function readRate: using package variable rate is not supported"
	func() string { return badText() },               // want "in function badText: a string constant that is not valid UTF-8"
	func() int { return setRate() },                  // want "in function setRate: using package variable rate is not supported"
	func() int { return readOther() },                // want "in function readOther: using package variable procpkg.Limit"
	func() bool { return pendingSave() },             // want "in function pendingSave: using package variable double"
	func() bool { return resetSave() },               // want "in function resetSave: signup.Reset: Reset belongs in a handler"
	func() bool { return cancelSave() },              // want "in function cancelSave: signup.Cancel: Cancel belongs in a handler"
	func(e rx.Event) { resetSave() },                 // want "in function resetSave: using package variable signup"
	func() int { return viaRate() },                  // want "in function readRate: using package variable rate"
	func() { leave() },                               // want "in function leave: navigating is not supported"
	func() { back() },                                // want "in function back: navigating is not supported"
	func() { refreshPage() },                         // want "in function refreshPage: navigating is not supported"
	func() { announce() },                            // want "in function announce: dispatching is not supported"
	func() int { return fact(3) },                    // want "in function fact: recursive call of fact is not supported"
	func() bool { return even(3) },                   // want "in function odd: recursive call of even through odd is not supported"
	func() int { return 10/d + perUnit(a, 2) },       // want "integer division beside a call"
	func() float64 { return fusedRaw(0.1, 10, -1) },  // want "in function fusedRaw: multiplying float64 values outside float64(...) is not supported in a reactive expression; write float64(a * b)"
	func() float64 { return grow(0.1, 10) },          // want "in function grow: x *= on float64 is not supported in a reactive expression; write x = float64(x*y)"
	func(e rx.Event) bool { return leave() || true }, // want "in function leave: navigating"
	func() int { return withFallthrough(1) },         // want "in function withFallthrough: fallthrough is not supported"
	func() int { return withDefer(1) },               // want "in function withDefer: defer statement is not supported"
	func() int { return withGoto(1) },                // want "in function withGoto: goto statement is not supported"
	func() int { return withLabel(1) },               // want "in function withLabel: label is not supported"
	func() int { return withPanic(1) },               // want "in function withPanic: panic of a value of type int is not supported in a reactive expression; panic with a string"
	func() int { return withRecover(1) },             // want "in function withRecover: calling recover is not supported"
	func() int { return withPointer(1) },             // want "in function withPointer: taking the address of a value is not supported"
	func() int { return withMap(1) },                 // want "in function withMap: var of type map[string]int is not supported"
	func() int { return callsPointer(1) },            // want "in function callsPointer: parameter p of pointerParam of type **int is not supported"
	func() int { return mapParam(map[string]int{}) }, // want "parameter m of mapParam of type map[string]int is not supported"
}

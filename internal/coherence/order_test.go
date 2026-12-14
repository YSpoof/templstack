package coherence

import (
	"fmt"
	"testing"

	"github.com/yspoof/templstack/rx"
)

// TestGoRunsCallsBeforeIndex records the compiler behavior that makes a
// slice index a panic point for the order rules: in s[i] + bump(), Go calls
// bump before the index panics, while JavaScript evaluates left to right.
func TestGoRunsCallsBeforeIndex(t *testing.T) {
	s, i := []int{1}, 5
	called := false
	bump := func() int { called = true; return 0 }
	func() {
		defer func() { _ = recover() }()
		_ = s[i] + bump()
	}()
	if !called {
		t.Error("bump did not run before the index panicked; the order rules may be stricter than needed")
	}
}

// TestGoOrderOfPanics records which of two panicking operations Go runs
// first. The order rules of internal/transpile follow these measurements:
// every call of a function or method moves ahead of the rest of its
// expression with its arguments, and inside a call's arguments the nested
// calls run before the other arguments; && and || move ahead like calls;
// builtins and conversions stay in place; everything else runs left to
// right, as in JavaScript. A toolchain that changes this fails here.
func TestGoOrderOfPanics(t *testing.T) {
	a, b, s, ts := []int{}, []int{1}, []int{1}, []string{"x"}
	i, j, k, d, c, n := 0, 3, 5, 0, true, 7
	var zero rx.Signal[int] // its Get panics, which shows where Go runs it
	const (
		a0   = "runtime error: index out of range [0] with length 0"
		b3   = "runtime error: index out of range [3] with length 1"
		s5   = "runtime error: index out of range [5] with length 1"
		div  = "runtime error: integer divide by zero"
		nilp = "runtime error: invalid memory address or nil pointer dereference"
	)
	for _, tc := range []struct {
		name string
		f    func() int
		want string
	}{
		{"b[j] + b[k]", func() int { return b[j] + b[k] }, b3},
		{"b[j] + 10/d", func() int { return b[j] + 10/d }, b3},
		{"10/d + b[j]", func() int { return 10/d + b[j] }, div},
		{"b[j] + len(rx.With(s, k, 0))", func() int { return b[j] + len(rx.With(s, k, 0)) }, s5},
		{"b[j] + len(rx.Without(s, k))", func() int { return b[j] + len(rx.Without(s, k)) }, s5},
		{"b[j] + rx.If(c, a[i], 0)", func() int { return b[j] + rx.If(c, a[i], 0) }, a0},
		{"rx.If(c, a[i], rx.If(c, b[j], 0))", func() int { return rx.If(c, a[i], rx.If(c, b[j], 0)) }, b3},
		{"rx.If(c, rx.If(c, b[j], 0), a[i])", func() int { return rx.If(c, rx.If(c, b[j], 0), a[i]) }, b3},
		{"10/d + rx.If(c, a[i], 0)", func() int { return 10/d + rx.If(c, a[i], 0) }, a0},
		{"b[j] + len(rx.Append(a, a[i]))", func() int { return b[j] + len(rx.Append(a, a[i])) }, a0},
		{"rx.If(c, s[k], 0) + s[j]", func() int { return rx.If(c, s[k], 0) + s[j] }, s5},
		{"rx.If(c, 10/d, 0) + s[j]", func() int { return rx.If(c, 10/d, 0) + s[j] }, div},
		{"rx.If(c, s[k], s[j])", func() int { return rx.If(c, s[k], s[j]) }, s5},
		{"rx.If(c, s[j], s[k])", func() int { return rx.If(c, s[j], s[k]) }, b3},
		{"s[j] + zero.Get()", func() int { return s[j] + zero.Get() }, nilp},
		{"len(s) + s[j]", func() int { return len(s) + s[j] }, b3},
		{"int(float64(n)) + s[j]", func() int { return int(float64(n)) + s[j] }, b3},
		{"s[j] + func() int { return a[i] }()", func() int { return s[j] + func() int { return a[i] }() }, a0},
		{"b[j] + rx.If(c && a[i] > 0, 1, 0)", func() int { return b[j] + rx.If(c && a[i] > 0, 1, 0) }, a0},
		{"(b[j] > 0) == (c && a[i] > 0)", func() int {
			x := (b[j] > 0) == (c && a[i] > 0)
			return rx.If(x, 1, 0)
		}, a0},
		// rx.Format is a call like any other: it moves ahead with its
		// argument.
		{"len(ts[j] + rx.Format(a[i]))", func() int { return len(ts[j] + rx.Format(a[i])) }, a0},
		{"len(ts[j] + rx.Format(10/d))", func() int { return len(ts[j] + rx.Format(10/d)) }, div},
		{"len(rx.Format(a[i]) + ts[j])", func() int { return len(rx.Format(a[i]) + ts[j]) }, a0},
		{"len(rx.Format(10/d) + ts[j])", func() int { return len(rx.Format(10/d) + ts[j]) }, div},
		{"len(rx.Format(b[j]) + rx.Format(a[i]))", func() int { return len(rx.Format(b[j]) + rx.Format(a[i])) }, b3},
		{"b[j] + rx.If(c, 1, 0)*a[i]", func() int { return b[j] + rx.If(c, 1, 0)*a[i] }, b3},
		// A package function that panics moves ahead like any call, whether
		// the compiler inlines it or not. Measured with -gcflags=-m: the
		// first is inlined, the second never, the third only when the test
		// runs with -gcflags=-l=4, where it passes too.
		{"b[j] + perUnitSmall(n, d)", func() int { return b[j] + perUnitSmall(n, d) }, div},
		{"b[j] + perUnitNoInline(n, d)", func() int { return b[j] + perUnitNoInline(n, d) }, div},
		{"b[j] + perUnitCalls(n, d)", func() int { return b[j] + perUnitCalls(n, d) }, div},
	} {
		if got := panicOf(tc.f); got != tc.want {
			t.Errorf("%s panics with %q, want %q", tc.name, got, tc.want)
		}
	}
}

// perUnitSmall is small enough for the compiler to inline it.
func perUnitSmall(a, n int) int { return a / n }

// perUnitNoInline is never inlined.
//
//go:noinline
func perUnitNoInline(a, n int) int { return a / n }

// perUnitCalls is above the inlining budget with the default cost of a
// call, and inlined under -gcflags=-l=4, which lowers that cost: a larger
// body inlined, as profile-guided optimization does for a hot function.
func perUnitCalls(a, n int) int { return perUnitNoInline(a, 1) + perUnitNoInline(a, 1) + a/n }

func panicOf(f func() int) (message string) {
	defer func() { message = fmt.Sprint(recover()) }()
	f()
	return "no panic"
}

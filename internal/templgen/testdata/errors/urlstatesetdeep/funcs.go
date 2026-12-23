package urlstatesetdeep

import "github.com/yspoof/templstack/rx"

// first reaches the Set through two more functions.
func first(p rx.Signal[int]) int { return second(1, p) }

func second(n int, p rx.Signal[int]) int {
	third(p, p)
	return n
}

// third sets both its parameters: given one signal twice, the first one's
// place is named, on every run.
func third(a, b rx.Signal[int]) {
	b.Set(2)
	a.Set(1)
}

// even and odd call each other; the Set is in odd.
func even(p rx.Signal[int], n int) bool { return n == 0 || odd(p, n-1) || odd(p, n-2) }

func odd(p rx.Signal[int], n int) bool {
	if n == 1 {
		p.Set(n)
	}
	return n > 0 && (even(p, n-1) || even(p, n-2))
}

func clampTo[T int | float64](p rx.Signal[T], last T) { p.Set(min(p.Get(), last)) }

// resetter returns a handler, which runs in the browser.
func resetter(p rx.Signal[int]) func() { return func() { p.Set(1) } }

// counter is no signal, whose Set is its own.
type counter struct{ n int }

func (c *counter) Set(n int) { c.n = n }

type props struct {
	Page  rx.Signal[int]
	Count *counter
}

// c01 to c24 each call the next twice, without a signal, and s01 to s24 with
// one that none sets: 16 million paths, 24 functions.
func c01(n int) int { return c02(n) + c02(n+1) }
func c02(n int) int { return c03(n) + c03(n+1) }
func c03(n int) int { return c04(n) + c04(n+1) }
func c04(n int) int { return c05(n) + c05(n+1) }
func c05(n int) int { return c06(n) + c06(n+1) }
func c06(n int) int { return c07(n) + c07(n+1) }
func c07(n int) int { return c08(n) + c08(n+1) }
func c08(n int) int { return c09(n) + c09(n+1) }
func c09(n int) int { return c10(n) + c10(n+1) }
func c10(n int) int { return c11(n) + c11(n+1) }
func c11(n int) int { return c12(n) + c12(n+1) }
func c12(n int) int { return c13(n) + c13(n+1) }
func c13(n int) int { return c14(n) + c14(n+1) }
func c14(n int) int { return c15(n) + c15(n+1) }
func c15(n int) int { return c16(n) + c16(n+1) }
func c16(n int) int { return c17(n) + c17(n+1) }
func c17(n int) int { return c18(n) + c18(n+1) }
func c18(n int) int { return c19(n) + c19(n+1) }
func c19(n int) int { return c20(n) + c20(n+1) }
func c20(n int) int { return c21(n) + c21(n+1) }
func c21(n int) int { return c22(n) + c22(n+1) }
func c22(n int) int { return c23(n) + c23(n+1) }
func c23(n int) int { return c24(n) + c24(n+1) }
func c24(n int) int { return n }

func s01(p rx.Signal[int]) int { return s02(p) + s02(p) }
func s02(p rx.Signal[int]) int { return s03(p) + s03(p) }
func s03(p rx.Signal[int]) int { return s04(p) + s04(p) }
func s04(p rx.Signal[int]) int { return s05(p) + s05(p) }
func s05(p rx.Signal[int]) int { return s06(p) + s06(p) }
func s06(p rx.Signal[int]) int { return s07(p) + s07(p) }
func s07(p rx.Signal[int]) int { return s08(p) + s08(p) }
func s08(p rx.Signal[int]) int { return s09(p) + s09(p) }
func s09(p rx.Signal[int]) int { return s10(p) + s10(p) }
func s10(p rx.Signal[int]) int { return s11(p) + s11(p) }
func s11(p rx.Signal[int]) int { return s12(p) + s12(p) }
func s12(p rx.Signal[int]) int { return s13(p) + s13(p) }
func s13(p rx.Signal[int]) int { return s14(p) + s14(p) }
func s14(p rx.Signal[int]) int { return s15(p) + s15(p) }
func s15(p rx.Signal[int]) int { return s16(p) + s16(p) }
func s16(p rx.Signal[int]) int { return s17(p) + s17(p) }
func s17(p rx.Signal[int]) int { return s18(p) + s18(p) }
func s18(p rx.Signal[int]) int { return s19(p) + s19(p) }
func s19(p rx.Signal[int]) int { return s20(p) + s20(p) }
func s20(p rx.Signal[int]) int { return s21(p) + s21(p) }
func s21(p rx.Signal[int]) int { return s22(p) + s22(p) }
func s22(p rx.Signal[int]) int { return s23(p) + s23(p) }
func s23(p rx.Signal[int]) int { return s24(p) + s24(p) }
func s24(p rx.Signal[int]) int { return p.Get() }

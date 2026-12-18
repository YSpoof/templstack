package run

import "github.com/yspoof/templstack/format"

// price wraps a call of package format: an application function the
// translator defines and the browser runs with format.js.
func price(cents int) string { return format.Money(cents, format.BRL) }

// items wraps two calls of package format, one of them inside another
// application function.
func items(n int) string {
	return format.Number(n, format.PT) + " " + format.Plural(n, "item", "itens") + " " + price(n*150)
}

// FormatWrapped calls application functions that wrap format calls, in a
// loop and in the final return.
func FormatWrapped(n int) string {
	s := ""
	for i := range 3 {
		s += price(n*i-n) + ";"
	}
	return s + items(n)
}

// limit returns its argument: a call that stands for an operand with a
// cost of its own.
func limit(m int) int { return m }

// RangeOperandOnce ranges over a call whose argument the body changes: the
// call is made once, before the first iteration, so the loop runs n times,
// not the fewer times a bound read again as m falls would give.
func RangeOperandOnce(n int) int {
	m := n
	count := 0
	for range limit(m) {
		m--
		count++
	}
	return count*1000 + m
}

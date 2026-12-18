package run

import (
	"strconv"
	"strings"
)

// Variadic functions: the callee sees its extra arguments as one slice,
// nil for none, which behaves as an empty one; a slice passed with ... is
// that slice.

// total adds its values.
func total(xs ...int) int {
	sum := 0
	for _, x := range xs {
		sum += x
	}
	return sum
}

// forward passes its values on with ....
func forward(xs ...int) int { return total(xs...)*10 + len(xs) }

// joined writes its values after a prefix, with their indexes and count.
func joined(prefix string, parts ...string) string {
	out := prefix
	for i, p := range parts {
		out += "|" + strconv.Itoa(i) + ":" + p
	}
	return out + "#" + strconv.Itoa(len(parts))
}

// pickAt reads one of its values: an index out of range panics.
func pickAt(i int, xs ...int) int { return xs[i] }

// Bag has a variadic method.
type Bag struct{ Name string }

// Tag joins the tags after the bag's name.
func (b Bag) Tag(tags ...string) string { return b.Name + ":" + strings.Join(tags, ",") }

// names joins the names of its bags.
func names(bags ...Bag) string {
	out := ""
	for _, b := range bags {
		out += b.Name + ";"
	}
	return out
}

// Variadic calls with no, one and many arguments, and with a slice, a nil
// one and nil itself.
func Variadic(n int) []int {
	s := []int{n, n * 2, n * 3}
	var none []int
	return []int{total(), total(n), total(n, n+1, n+2), total(s...), total(none...), total(nil...), forward(), forward(n, 4), forward(s...)}
}

// VariadicText passes strings after a fixed parameter.
func VariadicText(n int) []string {
	parts := strings.Split("a,b,é😀", ",")
	return []string{joined("x"), joined("y", "one"), joined("z", parts...), joined(strconv.Itoa(n), strconv.Itoa(n+1), "")}
}

// VariadicIndex indexes the values: out of range for n outside 0..2.
func VariadicIndex(n int) int { return pickAt(n, 7, 8, 9) + pickAt(0, n) }

// VariadicNone indexes no values: a nil slice of length 0.
func VariadicNone(n int) int { return pickAt(n) }

// VariadicMethod calls a variadic method, also as a method expression, and
// a function of structs.
func VariadicMethod(n int) []string {
	b := Bag{Name: strconv.Itoa(n)}
	return []string{b.Tag(), b.Tag("a"), b.Tag("a", "b"), Bag.Tag(b, "c"), b.Tag(strings.Split("p,q", ",")...), names(), names(b, Bag{Name: "x"})}
}

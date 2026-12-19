package run

// Struct literals of the module's types: named and positional elements,
// zero values for the fields left out, nested literals and slices of
// literals, as arguments, declarations and results of called functions.

// Size is a nested struct.
type Size struct{ W, H int }

// Option is a struct of values, as the options of a component.
type Option struct {
	Title string
	Wide  bool
	Size  Size
	Tags  []string
	Ratio float64
	Small int8
}

func area(o Option) int { return o.Size.W * o.Size.H }

func option(n int) Option { return Option{Title: "n", Size: Size{W: n}, Tags: []string{"a", "b"}} }

// Literals builds a slice of literals: keyed, positional, empty, with
// elided types, and one keyed in another order than the fields.
func Literals(n int) []Option {
	return []Option{
		{Title: "a", Wide: n > 0},
		{"b", true, Size{n, 2}, []string{"x"}, 0.5, -3},
		{},
		{Size: Size{H: n}},
		{Tags: []string{}, Title: "late"},
	}
}

// LiteralArgs passes literals to a called function.
func LiteralArgs(n int) int {
	return area(Option{Size: Size{W: n, H: 3}}) + area(Option{}) + area(option(n))
}

// LiteralDecl declares literals and a zero value, and returns a literal
// from a called function.
func LiteralDecl(n int) []Option {
	o := Option{Title: "t", Small: int8(n)}
	var p Option
	return []Option{o, p, option(n)}
}

// LiteralOrder evaluates the elements of a literal in source order: the
// index panics before the division for an index out of range.
func LiteralOrder(n int) Size {
	s := []int{1, 2, 3}
	return Size{H: s[n], W: 10 / (n - 1)}
}

func element(s []int, i int) int { return s[i] }

// LiteralCalls calls the functions of a literal's elements in source order,
// not in the order of the fields: of two calls out of range, the first
// written panics.
func LiteralCalls(n int) Size {
	s := []int{1, 2, 3}
	return Size{H: element(s, n+1), W: element(s, n)}
}

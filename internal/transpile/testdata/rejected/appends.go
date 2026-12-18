package rejected

// Appends lists the forms of append whose result depends on a slice's
// capacity in Go, which the browser does not have.
var Appends = []any{
	func() []int { s := []int{}; t := append(s, 1); return t },                   // want "append to s, whose result goes to another variable, is not supported in a reactive expression: Go may share the array of s with the result, depending on its capacity; write s = append(s, ...)"
	func() []int { s := []int{}; u := s; u = append(u, 1); return append(s, 2) }, // want "append to u, which holds a slice from elsewhere"
	func(u User) []string { return append(u.Tags, "x") },                         // want "append to u.Tags is not supported in a reactive expression: only a local variable can grow; build the slice in one, s = append(s, x), and use s"
	func() []int { // want "append to s, which holds a slice from elsewhere"
		var s []int
		for _, s = range [][]int{{1}} {
		}
		s = append(s, 1)
		return s
	},
	func() []int { s := scores; s = append(s, 1); return s },         // want "append to s, which holds a slice from elsewhere"
	func() []byte { b := []byte{}; b = append(b, "x"...); return b }, // want "appending the bytes of a string"
	// Each call of more writes after s's length in the one array: with room
	// there, Go's a holds what the second call wrote.
	func() int { // want "append to s, a variable of the function around the one that returns the result, is not supported in a reactive expression: each call may write into the same array, depending on its capacity; copy it first, as c := append([]T{}, s...)"
		s := make([]int, 0, 8)
		more := func(x int) []int { return append(s, x) }
		a := more(1)
		b := more(2)
		return a[0] + b[0]
	},
}

func sized(n int) []int {
	s := make([]int, n)
	return s
}

// MakeOrder lists a call of a function that makes a slice of a computed
// length beside an operation Go runs after it.
var MakeOrder = []any{
	func(a []int, i, n int) int { return a[i] + len(sized(n)) }, // want "indexing beside a call, && or || that Go runs first"
}

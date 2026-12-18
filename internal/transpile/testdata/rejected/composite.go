package rejected

import "github.com/yspoof/templstack/rx"

// User is a struct of the vocabulary.
type User struct {
	Name string
	Tags []string
}

// Tagged has a struct tag.
type Tagged struct {
	Name string `json:"name"`
}

// Embedding embeds a struct.
type Embedding struct {
	User
}

// Hidden has an unexported field.
type Hidden struct {
	Name   string
	secret int
}

var (
	users  []User
	scores []int
	hidden Hidden
)

// Composite lists structs and slices outside the vocabulary: types of
// rule 1, slice changes of rule 4 and nil comparisons of rules 2 and 7.
var Composite = []any{
	func(t Tagged) {},                                  // want "parameter of type rejected.Tagged"
	func(e Embedding) {},                               // want "parameter of type rejected.Embedding"
	func() int { return hidden.secret },                // want "reading a field of rejected.Hidden with the unexported field secret of rejected.Hidden"
	func(h Hidden) {},                                  // want "parameter of type rejected.Hidden with the unexported field secret of rejected.Hidden"
	func(p *User) {},                                   // want "parameter of type *rejected.User"
	func(m map[string]User) {},                         // want "parameter of type map[string]rejected.User"
	func(a [2]User) {},                                 // want "parameter of type [2]rejected.User"
	func(xs []any) {},                                  // want "parameter of type []any"
	func(s rx.Signal[*User]) {},                        // want "parameter of type rx.Signal[*rejected.User]"
	func(s []int) { s[0] = 1 },                         // want "assigning to s[0]"
	func(s []User) { s[0].Name = "x" },                 // want "assigning to a field of a slice element"
	func(s []int) []int { return append(s, 1) },        // want "append to s, which holds a slice from elsewhere (a parameter, a call's result, another variable), is not supported in a reactive expression: its array may be shared, depending on its capacity; copy it first, as s := append([]T{}, s...)"
	func(s []int) []int { return s[1:] },               // want "slicing a []int"
	func(s []int) int { return copy(s, scores) },       // want "calling copy"
	func(s []int) { clear(s) },                         // want "calling clear"
	func() int { return len(make([]int, 3)) },          // want "calling make inside an expression is not supported in a reactive expression; make the slice in its own statement, as s := make([]int, n)"
	func(s []int) int { return cap(s) },                // want "calling cap"
	func(s []int) bool { return s == nil },             // want "nil"
	func(u User) bool { return u.Tags != nil },         // want "nil"
	func() []int { return []int{2: 1} },                // want "slice literal with indexes"
	func() bool { return User{Tags: nil}.Tags == nil }, // want "nil"
	func(s []string) string { return s[1:][0] },        // want "slicing a []string is not supported in a reactive expression; build the part with a loop and append"
	func() { // want "capturing id64 of type int64 is not supported in a reactive expression; use int"
		for i := range id64 {
			_ = i
		}
	},
	func(s []int) { // want "range loop assigning to existing variables"
		i := 0
		for i = range s {
		}
		_ = i
	},
	func(s []int) int { // want "indexing beside a call, && or || that Go runs first"
		bump := func() int { return 1 }
		return s[5] + bump()
	},
	func(s []int, i int) int { return s[i] + len(rx.With(s, 9, 0)) }, // want "indexing beside a call, && or || that Go runs first"
	func() string { // want "reading u next to a call that may change it"
		u := User{}
		f := func() int { u.Name = "x"; return 0 }
		return u.Name + rx.If(f() > 0, "", "")
	},
	func(c, d rx.Computed[int]) { c = d },                // want "assigning to c, a read-only derived value"
	func(c rx.Computed[int]) { c2 := c; c2 = c; _ = c2 }, // want "assigning to c2, a read-only derived value"
	func(c, d rx.Computed[int]) bool { return c == d },   // want "operator == on rx.Computed[int]"
	func(c rx.Computed[int]) func() int { return c.Get }, // want "selector c.Get"
	func(o []Outer) {}, // want "parameter of type []rejected.Outer with the unexported field secret of rejected.Hidden"
}

// Outer holds a struct with an unexported field.
type Outer struct {
	In Hidden
}

// CallOrder lists panics that Go's compiler runs in another order than
// JavaScript, because it moves calls, && and || ahead.
var CallOrder = []any{
	func(a, b []int, i, j int, c bool) int { return b[j] + rx.If(c, a[i], 0) },          // want "indexing beside a call, && or || that Go runs first"
	func(a, b []int, i, j int, c bool) int { return rx.If(c, a[i], rx.If(c, b[j], 0)) }, // want "indexing beside a call, && or || that Go runs first"
	func(a []int, i, d int, c bool) int { return 10/d + rx.If(c, a[i], 0) },             // want "integer division beside a call, && or || that Go runs first"
	func(a, b []int, i, j int) int { return b[j] + len(rx.Append(a, a[i])) },            // want "indexing beside a call, && or || that Go runs first"
	func(a, b []int, i, j int, c bool) bool { return (b[j] > 0) == (c && a[i] > 0) },    // want "indexing beside a call, && or || that Go runs first"
}

// wide is an int64: translated code holds one, but it does not travel, so
// neither a parameter of the root literal nor a capture can be one.
var wide int64

// FormatCalls lists rx.Format outside the vocabulary or in an order Go does
// not keep.
var FormatCalls = []any{
	func(n int64) string { return rx.Format(n) },                        // want "parameter of type int64"
	func() string { return rx.Format(wide) },                            // want "capturing wide of type int64"
	func(s []string, i, d int) string { return s[i] + rx.Format(10/d) }, // want "indexing beside a call, && or || that Go runs first"
}

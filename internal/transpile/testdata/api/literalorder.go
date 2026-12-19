package api

// Placed nests two structs. An embedded field is no part of the reactive
// vocabulary.
type Placed struct {
	At    Point
	Label string
	Owner User
}

// SpelledAlike maps groups of literals of one value, each written another
// way: keyed in other orders, positional, partial, nested and in
// a slice. The key is the group, a dash and the member.
var SpelledAlike = map[string]any{
	"point-keyed":      func() Point { return Point{X: 1, Y: 2} },
	"point-swapped":    func() Point { return Point{Y: 2, X: 1} },
	"point-positional": func() Point { return Point{1, 2} },

	"user-partial":    func() User { return User{Name: "a", Age: 3} },
	"user-swapped":    func() User { return User{Age: 3, Name: "a"} },
	"user-full":       func() User { return User{Address: Address{}, Tags: nil, Age: 3, Name: "a"} },
	"user-positional": func() User { return User{"a", 3, []string{}, Address{City: ""}} },

	"placed-keyed": func() []Placed {
		return []Placed{{At: Point{X: 1, Y: 2}, Label: "p", Owner: User{Name: "a", Age: 3}}}
	},
	"placed-swapped": func() []Placed {
		return []Placed{{Owner: User{Tags: []string{}, Age: 3, Name: "a"}, Label: "p", At: Point{Y: 2, X: 1}}}
	},
	"placed-positional": func() []Placed { return []Placed{{Point{1, 2}, "p", User{Name: "a", Age: 3}}} },
}

// LiteralCalls maps a test name to a literal whose elements may be seen
// running: in another order than the fields, two of them keep the source
// order, one moves alone.
var LiteralCalls = map[string]any{
	"twoSeen": func(s []float64, i int) Point { return Point{Y: s[i], X: s[i+1]} },
	"oneSeen": func(s []float64) Point { return Point{Y: s[0], X: 1} },
}

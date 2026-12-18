// Package switchforms holds switches over state of the forms a block may
// not or may build: a tag the translator cannot compare, and the
// initializers templ accepts.
package switchforms

func half(n int) int { return n / 2 }

// Pair is a struct tag the translator compares field by field.
type Pair struct{ A, B int }

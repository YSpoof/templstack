package genericbindat

import . "github.com/yspoof/templstack/rx"

// Line and Item are two row types with an int Key, Tag one with a string
// Key.
type Line struct {
	Key  int
	Note string
	Qty  int
}

type Item struct {
	Key   int
	Title string
	Price float64
}

type Tag struct {
	Key  string
	Done bool
}

// Options is a shared component's options, generic over its row type.
type Options[T any, R any] struct {
	Rows  Signal[[]R]
	Key   int
	Label T
}

// pick returns a field name the generator does not know.
func pick() string { return "Note" }

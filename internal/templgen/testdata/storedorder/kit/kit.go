// Package kit declares handles whose initial value is a struct literal.
package kit

import "github.com/yspoof/templstack/rx"

// Point is a struct of the reactive vocabulary.
type Point struct {
	X, Y int
	Name string
}

// Pos is declared with its fields in the order of the type.
var Pos = rx.NewMemoryState("storedorder:pos", Point{X: 1, Y: 2, Name: "p"})

// Cur is declared with a positional literal.
var Cur = rx.NewLocalState("storedorder:cur", Point{1, 2, "p"})

// Tags is declared with a literal of a slice.
var Tags = rx.NewSessionState("storedorder:tags", []Point{{X: 1}, {Y: 2}})

// Moved is declared with a value that differs.
var Moved = rx.NewMemoryState("storedorder:moved", Point{X: 1, Y: 2, Name: "p"})

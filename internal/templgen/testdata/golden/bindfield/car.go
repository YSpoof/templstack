// Package bindfield binds the fields of a struct signal.
package bindfield

// Car is the struct of a dialog.
type Car struct {
	Model string
	Cost  string
	Year  int
	Price float64
	Used  bool
	Color Color
}

// Color is a named string.
type Color string

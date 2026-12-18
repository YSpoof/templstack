// Package blockmarkers holds blocks that write field bindings, the leave
// guard and the triggers on.Leave, on.Flash and on.Failure in the browser.
package blockmarkers

// Car is a struct state bound field by field.
type Car struct {
	Model string
	Year  int
	Used  bool
}

// Part is a row bound by key.
type Part struct {
	Key  int
	Name string
}

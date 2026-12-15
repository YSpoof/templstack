// Package detailsbind binds the open state of details elements.
package detailsbind

// Panel is a struct with a bool field.
type Panel struct {
	Title string
	Open  bool
}

// Row is a row of a list of panels.
type Row struct {
	Key  int
	Open Shown
}

// Shown is a named bool.
type Shown bool

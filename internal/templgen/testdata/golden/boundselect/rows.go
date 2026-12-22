// Package boundselect writes the options of bound selects, which mark the
// one that holds the select's value, and the content of bound textareas.
package boundselect

import "github.com/yspoof/templstack/ui"

// Row is a keyed row with a string field.
type Row struct {
	Key  int
	Kind string
}

// Cat is a category an option shows.
type Cat struct {
	Name string
	Kind Kind
}

// Kind is a string of its own.
type Kind string

// Profile is a struct a signal holds.
type Profile struct {
	Color string
	Note  string
}

// Signup is the input of the form.
type Signup struct {
	Plan  string
	Notes string
	Tags  []string
}

var signup = ui.NewForm("templgenTest.boundselect", func(cx *ui.Cx, in Signup) error { return nil })

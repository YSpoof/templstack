package view

import "github.com/yspoof/templstack/ui"

// Entry is the input of the failedvalues page's form: a text, a number, a
// sensitive field, and rows with a password.
type Entry struct {
	Name   string
	Seats  int
	Secret string
	Lines  []EntryLine
}

// EntryLine is a row of an entry.
type EntryLine struct{ Title, Pin string }

// Entries refuses every name.
var Entries = ui.NewForm("pages.entry", func(cx *ui.Cx, in Entry) error {
	return ui.Invalid("Name", "is taken")
}, ui.Sensitive("Secret"))

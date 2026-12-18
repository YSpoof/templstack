// Package serverevent has a page per server event handle a view listens
// to: declared readably or not.
package serverevent

import "github.com/yspoof/templstack/ui"

// arrived is declared with a constant name: readable.
var arrived = ui.NewEvent("serverevent:arrived")

// late is set in init among other statements: readable.
var late ui.Event

// made is built by a function: its name cannot be read.
var made = makeEvent()

func init() {
	n := 1
	_ = n
	late = ui.NewEvent("serverevent:late")
}

func makeEvent() ui.Event { return ui.NewEvent("serverevent:made") }

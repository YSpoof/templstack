package view

import "github.com/yspoof/templstack/ui"

// Arrived is a server event the page /serverevents listens to, declared
// with a constant name.
var Arrived = ui.NewEvent("pages:arrived")

// lateArrived is a server event set in init among other statements, as one
// that refers to itself would be.
var lateArrived ui.Event

// lateName is the name of lateArrived.
const lateName = "pages:late"

func init() {
	n := len(lateName)
	_ = n
	lateArrived = ui.NewEvent(lateName)
}

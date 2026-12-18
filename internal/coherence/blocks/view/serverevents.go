package view

import "github.com/yspoof/templstack/ui"

// heard is a server event the blocks of cases_serverevents.templ listen
// to, declared with a constant name.
var heard = ui.NewEvent("blocks:heard")

// lateHeard is a server event set in init, as a declaration that refers to
// itself would be.
var lateHeard ui.Event

func init() {
	count := len("blocks")
	_ = count
	lateHeard = ui.NewEvent("blocks:late")
}

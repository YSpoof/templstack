package freshload

import "github.com/yspoof/templstack/ui"

// Pick is what the choose form sends: a record, whose select starts at a
// disabled placeholder, a choice, whose placeholder comes last, and two
// notes, whose textareas write content of their own, and a choice of
// radios, the later one checked by its author, and a checkbox its author
// checks.
type Pick struct {
	Record, Late, Note, Other, Buy string
	Keep                           bool
}

// choose refuses every submission: the page shows what was sent.
var choose = ui.NewForm("freshload.choose", func(cx *ui.Cx, in Pick) error {
	return ui.Invalid("Record", "is gone")
})

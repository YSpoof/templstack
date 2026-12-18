package view

import (
	"github.com/yspoof/templstack/ui"
)

// Plan is the input of a second form type for the generic field helper,
// with a code no ui.Sensitive names, written as a password input.
type Plan struct {
	Plan  string
	Seats int
	Code  string
}

// Plans always fails, with an error on Plan whose text needs escaping.
var Plans = ui.NewForm("pages.plan", func(cx *ui.Cx, in Plan) error {
	return ui.Invalid("Plan", `<taken> & "gone"`)
})

// HelperOptions names the field a generic helper shows and its label.
type HelperOptions struct{ Name, Label string }

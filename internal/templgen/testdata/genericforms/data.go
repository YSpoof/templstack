// Package genericforms has generic field helpers over a form of any type.
package genericforms

import "github.com/yspoof/templstack/ui"

// Signup and Plan are the inputs of two forms.
type Signup struct{ Name string }

type Plan struct {
	Plan  string
	Seats int
}

var signups = ui.NewForm("genericforms.signup", func(cx *ui.Cx, in Signup) error { return nil })

var plans = ui.NewForm("genericforms.plan", func(cx *ui.Cx, in Plan) error { return nil })

// FieldOptions names a field and its label.
type FieldOptions struct{ Name, Label string }

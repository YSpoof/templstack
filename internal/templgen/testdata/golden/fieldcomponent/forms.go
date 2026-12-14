// Package fieldcomponent renders the fields of a form through shared
// components that receive the form, the field's name and, when there is
// one, a signal.
package fieldcomponent

import "github.com/yspoof/templstack/ui"

type Signup struct {
	Email   string
	Name    string
	Address struct{ City string }
}

var signup = ui.NewForm("templgenTest.fieldcomponent", func(cx *ui.Cx, in Signup) error { return nil })

// Package genericfields has generic helpers that spread f.Field of a form
// of any type on inputs whose kind needs no field type, and one that does.
package genericfields

import "github.com/yspoof/templstack/ui"

// Account is the input of the form.
type Account struct {
	Name     string
	Password string
	Plan     string
	Note     string
	Token    string
}

var accounts = ui.NewForm("genericfields.account", func(cx *ui.Cx, in Account) error { return nil })

// Package formfields writes controls with Field and their error elements
// with ErrorFor.
package formfields

import "github.com/yspoof/templstack/ui"

type Signup struct {
	Name     string
	Age      int
	Terms    bool
	Plan     string
	Password string
	Address  struct{ City string }
	Items    []struct{ Qty int }
}

var signup = ui.NewForm("templgenTest.formfields", func(cx *ui.Cx, in Signup) error { return nil }, ui.Sensitive("Password"))

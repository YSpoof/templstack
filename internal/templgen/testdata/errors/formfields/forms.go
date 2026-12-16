// Package formfields misplaces Field and ErrorFor.
package formfields

import "github.com/yspoof/templstack/ui"

type Signup struct {
	Name    string
	Address struct{ City string }
	Items   []struct{ Qty int }
}

var signup = ui.NewForm("templgenTest.badfields", func(cx *ui.Cx, in Signup) error { return nil })

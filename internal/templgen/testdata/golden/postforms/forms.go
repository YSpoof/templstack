// Package postforms writes forms that post to the page.
package postforms

import "github.com/yspoof/templstack/ui"

type Signup struct {
	Email   string
	Age     int
	Terms   bool
	Address struct{ City string }
}

var signup = ui.NewForm("templgenTest.signup", func(cx *ui.Cx, in Signup) error { return nil })

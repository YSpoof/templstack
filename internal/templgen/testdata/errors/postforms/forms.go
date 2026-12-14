package postforms

import "github.com/yspoof/templstack/ui"

type Signup struct {
	Email   string
	Address struct{ City string }
}

var signup = ui.NewForm("templgenTest.badSignup", func(cx *ui.Cx, in Signup) error { return nil })

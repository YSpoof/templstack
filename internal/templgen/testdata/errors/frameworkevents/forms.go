package frameworkevents

import (
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/ui"
)

type SignUp struct{ Email string }

var signUp = ui.NewForm("templgenTest.signUpErrors", func(cx *ui.Cx, in SignUp) error { return nil })

// lastFlash is the start of a signal of a flash, whose Effect may not reset
// a form: it is not a handler, though its function has the type of one.
var lastFlash = on.FlashMessage{}

// showFlash is a named function, which on.Flash does not take.
func showFlash(f on.FlashMessage) {}

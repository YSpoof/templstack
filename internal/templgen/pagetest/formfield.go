package pagetest

import "github.com/yspoof/templstack/ui"

// SignIn is the input of signIn, a form without sensitive fields.
type SignIn struct {
	Email    string
	Password string
}

var signIn = ui.NewForm("pagetest.signIn", func(*ui.Cx, SignIn) error { return nil })

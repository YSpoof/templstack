package pagetest

import "github.com/yspoof/templstack/ui"

// SignIn is the input of signIn, a form without sensitive fields.
type SignIn struct {
	Email    string
	Password string
}

var signIn = ui.NewForm("pagetest.signIn", func(*ui.Cx, SignIn) error { return nil })

// PinInput is the input of pinForm and codeForm, which refuse every
// submission; methods.templ writes Pin and Code as password inputs.
type PinInput struct{ Email, Pin, Code string }

var (
	pinForm  = ui.NewForm("pagetest.pin", func(*ui.Cx, PinInput) error { return ui.Invalid("Email", "is taken") })
	codeForm = ui.NewForm("pagetest.code", func(*ui.Cx, PinInput) error { return ui.Invalid("Email", "is taken") })
)

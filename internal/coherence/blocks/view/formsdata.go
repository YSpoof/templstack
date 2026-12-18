package view

import "github.com/yspoof/templstack/ui"

// Signup is the input of the form of the Forms case.
type Signup struct {
	Email string
	Agree bool
	Tags  []string
	Items []SignupItem
}

// SignupItem is a row of a signup.
type SignupItem struct{ Title string }

// Signups is the form of the Forms case.
var Signups = ui.NewForm("blocks.signup", func(cx *ui.Cx, in Signup) error { return nil }, ui.Sensitive("Email"))

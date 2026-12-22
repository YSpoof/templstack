package main

import (
	"errors"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// SignUp is what the form sends: each field's name in the form is its Go
// name, Address.City for the nested one.
type SignUp struct {
	Name string
	Age  int
	// Newsletter is nil until the visitor chooses: a bool could not tell "no"
	// from "not chosen" (docs/formfields.md, "A choice that must be made").
	Newsletter *bool
	Terms      bool
	Password   string
	Address    struct{ City string }
}

// signUp checks the input; nothing is stored. Each problem is an error next
// to its field, a name already taken the form's own error. On success the
// visitor goes to the page again, which shows the welcome: a flash, carried
// by a cookie through the redirect. The password is sensitive: a failure
// never gives it back.
var signUp = ui.NewForm("forms.signUp", func(cx *ui.Cx, in SignUp) error {
	var errs []error
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 40 {
		errs = append(errs, ui.Invalid("Name", "is required, at most 40 characters"))
	}
	if in.Age < 13 || in.Age > 150 {
		errs = append(errs, ui.Invalid("Age", "must be from 13 to 150"))
	}
	if in.Newsletter == nil {
		errs = append(errs, ui.Invalid("Newsletter", "choose yes or no"))
	}
	if len(in.Password) < 8 {
		errs = append(errs, ui.Invalid("Password", "is at least 8 characters"))
	}
	if strings.TrimSpace(in.Address.City) == "" {
		errs = append(errs, ui.Invalid("Address.City", "is required"))
	}
	if !in.Terms {
		errs = append(errs, ui.Invalid("Terms", "must be accepted"))
	}
	if len(errs) == 0 && name == "ada" {
		errs = append(errs, ui.Invalid("", "This name is taken: try another."))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	choice := "no"
	if *in.Newsletter {
		choice = "yes"
	}
	ui.Flash(cx, "success", "Welcome, "+name+"! Newsletter: "+choice)
	cx.Redirect("/")
	return nil
}, ui.Sensitive("Password"))

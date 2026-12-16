package main

import (
	"errors"
	"net/url"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// SignUp is what the form sends: each field's name in the form is its Go
// name, Address.City for the nested one.
type SignUp struct {
	Name    string
	Email   string
	Bio     string
	Plan    string
	Terms   bool
	Address struct{ City string }
}

// plans are the choices of the Plan select; "" is its prompt.
var plans = []string{"", "free", "pro"}

// signUp checks the input; nothing is stored. On success the visitor goes
// to the page again, with a welcome.
var signUp = ui.NewForm("fieldcomponent.signUp", func(cx *ui.Cx, in SignUp) error {
	var errs []error
	name := strings.TrimSpace(in.Name)
	if name == "" {
		errs = append(errs, ui.Invalid("Name", "is required"))
	}
	if !strings.Contains(in.Email, "@") {
		errs = append(errs, ui.Invalid("Email", "needs an @"))
	}
	if strings.TrimSpace(in.Address.City) == "" {
		errs = append(errs, ui.Invalid("Address.City", "is required"))
	}
	if len(strings.TrimSpace(in.Bio)) < 10 {
		errs = append(errs, ui.Invalid("Bio", "needs at least 10 characters"))
	}
	if in.Plan != "free" && in.Plan != "pro" {
		errs = append(errs, ui.Invalid("Plan", "choose a plan"))
	}
	if !in.Terms {
		errs = append(errs, ui.Invalid("Terms", "must be accepted"))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	cx.Redirect("/?welcome=" + url.QueryEscape(name))
	return nil
})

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

// plans is a resource: the choices of the Plan select; "" is its prompt.
var plans = ui.NewResource0("fieldcomponent.plans", func(cx *ui.Cx) ([]string, error) {
	return []string{"", "free", "pro"}, nil
})

// fieldID is the id of a field's control: id, or the field's name for "".
func fieldID(id, name string) string {
	if id == "" {
		return name
	}
	return id
}

// signUp checks the input; nothing is stored. On success the visitor goes
// to the page again, with a welcome.
var signUp = ui.NewForm("fieldcomponent.signUp", func(cx *ui.Cx, in SignUp) error {
	var errs []error
	name := strings.TrimSpace(in.Name)
	switch {
	case name == "":
		errs = append(errs, ui.Invalid("Name", "is required"))
	case len(name) > 40:
		// The name goes into the redirect below, whose destination has a
		// length limit: one that does not fit fails the call.
		errs = append(errs, ui.Invalid("Name", "is at most 40 characters"))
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

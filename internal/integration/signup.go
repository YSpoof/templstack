package integration

import (
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// SignUpInput is what the sign-up form sends: a nested field
// (Address.City), a number and a checkbox.
type SignUpInput struct {
	Name    string
	Age     int
	Terms   bool
	Address struct{ City string }
}

// signUp checks the input and welcomes the visitor; nothing is stored. Every
// problem is an error next to its field, a name already taken the form's
// own error.
var signUp = ui.NewForm("integration.signUp", func(cx *ui.Cx, in SignUpInput) error {
	var errs []error
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 40 {
		errs = append(errs, ui.Invalid("Name", "is required, at most 40 characters"))
	}
	if in.Age < 13 || in.Age > 150 {
		errs = append(errs, ui.Invalid("Age", "must be from 13 to 150"))
	}
	if strings.TrimSpace(in.Address.City) == "" {
		errs = append(errs, ui.Invalid("Address.City", "is required"))
	}
	if !in.Terms {
		errs = append(errs, ui.Invalid("Terms", "must be accepted"))
	}
	if len(errs) == 0 && (name == "ada" || name == "grace") {
		errs = append(errs, ui.Invalid("", "This name is taken: try another."))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	cx.Redirect("/signup?welcome=" + url.QueryEscape(name))
	return nil
})

// ageText writes an age for its field: empty for none.
func ageText(age int) string {
	if age == 0 {
		return ""
	}
	return strconv.Itoa(age)
}

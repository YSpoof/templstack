package main

import (
	"errors"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// Joining is what the join form sends.
type Joining struct {
	Name  string
	Age   int
	Terms bool
}

// join checks the input; nothing is stored. On success the visitor goes to
// the sign-up page, which shows the welcome flash.
var join = ui.NewForm("forms.join", func(cx *ui.Cx, in Joining) error {
	var errs []error
	name := strings.TrimSpace(in.Name)
	switch {
	case name == "":
		errs = append(errs, ui.Invalid("Name", "is required"))
	case len(name) > 40:
		// The name goes into the flash below, whose text has a limit that
		// ui.Flash enforces by panicking.
		errs = append(errs, ui.Invalid("Name", "is at most 40 characters"))
	}
	if !in.Terms {
		errs = append(errs, ui.Invalid("Terms", "must be accepted"))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	ui.Flash(cx, "success", "Joined, "+name+"!")
	cx.Redirect("/")
	return nil
})

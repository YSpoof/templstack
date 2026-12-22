package view

import (
	"errors"

	"github.com/yspoof/templstack/ui"
)

// Profile is the input of the forms page: a field per kind of control.
type Profile struct {
	Name   string
	Age    int
	Agree  bool
	Tags   []string
	Role   string
	Secret string
	Items  []Item
}

// Item is a row of a profile.
type Item struct{ Title string }

// Profiles always fails, with errors whose texts need escaping, so that
// every submission shows the page again with them. It has no time limit: its
// marker and its descriptor in the page's table say so alike on both sides.
var Profiles = ui.NewForm("pages.profile", func(cx *ui.Cx, in Profile) error {
	errs := []error{ui.Invalid("", `the form <failed> & "stayed"`)}
	if in.Name == "" {
		errs = append(errs, ui.Invalid("Name", "is required"))
	}
	if in.Role != "user" {
		errs = append(errs, ui.Invalid("Role", `is "taken" & <b>`))
	}
	return errors.Join(errs...)
}, ui.Sensitive("Secret"), ui.TimeLimit(ui.NoLimit))

// Picks is the input of a form shown again with its input (ui.Again).
type Picks struct {
	Count int
	Agree bool
	Picks []int
	Note  string
}

// Again shows its input again, one more pick added.
var Again = ui.NewForm("pages.again", func(cx *ui.Cx, in Picks) error {
	in.Picks = append(in.Picks, 3)
	in.Count++
	return ui.Again(in)
})

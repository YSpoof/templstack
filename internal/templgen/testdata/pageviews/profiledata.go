package pageviews

import "github.com/yspoof/templstack/ui"

// Profile is the input of a form with a control of every kind.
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

var profile = ui.NewForm("pageviews.profile", func(cx *ui.Cx, in Profile) error { return nil }, ui.Sensitive("Secret"))

var roles = []string{"admin", "user"}

package pagetest

import "github.com/yspoof/templstack/ui"

// Own is the input of ownForm.
type Own struct {
	Tags       []string
	Kind, Word string
	Agree      string
}

var ownForm = ui.NewForm("pagetest.own", func(*ui.Cx, Own) error { return nil })

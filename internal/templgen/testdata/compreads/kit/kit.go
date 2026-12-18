// Package kit has components that read resources of their package as
// hidden handles, one calling another.
package kit

import "github.com/yspoof/templstack/ui"

// Card is what cards returns.
type Card struct {
	Title  string
	Secret string
}

var cards = ui.NewResource1("kit.cards", func(cx *ui.Cx, n int) (Card, error) { return Card{Title: "t"}, nil })

var badges = ui.NewResource2("kit.badges", func(cx *ui.Cx, s string, n int) (string, error) { return s, nil })

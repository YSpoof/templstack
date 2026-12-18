// Package mergeuses holds pages that use the constructs of one generator
// change inside those of another: a form, ui.NotFound, templ.Raw, the ctx
// rule and the server mark beside ui.Head, children, islands and page
// modes.
package mergeuses

import (
	"context"

	"github.com/yspoof/templstack/ui"
)

// Signup is the input of a form.
type Signup struct{ Email string }

var signup = ui.NewForm("mergeuses.signup", func(cx *ui.Cx, in Signup) error { return nil })

var secretShard = ui.NewShard1("mergeuses.secretShard", Secret)

var count = ui.NewResource0("mergeuses.count", func(cx *ui.Cx) (int, error) { return 1, nil })

// viewer returns the name of the visitor, which the request's ctx holds.
func viewer(ctx context.Context) string { return "ann" }

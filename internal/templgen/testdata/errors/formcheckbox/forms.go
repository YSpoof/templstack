// Package formcheckbox writes the disabled of a checkbox with a form's
// Field and checked of its own in ways the generator cannot take twice.
package formcheckbox

import (
	"context"

	"github.com/yspoof/templstack/ui"
)

type Prefs struct{ Keep bool }

var prefs = ui.NewForm("templgenTest.badcheckbox", func(cx *ui.Cx, in Prefs) error { return nil })

// can reports whether the visitor may do what.
func can(ctx context.Context, what string) bool { return true }

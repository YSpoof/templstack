// Package formmultiple writes the disabled of a multiple select with a
// form's Field, and of its options, in ways the generator cannot take
// twice, and options of a select with a form's Field, multiple or not,
// whose value the generator cannot follow.
package formmultiple

import (
	"context"

	"github.com/yspoof/templstack/ui"
)

type Prefs struct {
	Tags []string
	One  string
}

var prefs = ui.NewForm("templgenTest.badmultiple", func(cx *ui.Cx, in Prefs) error { return nil })

// can reports whether the visitor may do what.
func can(ctx context.Context, what string) bool { return true }

// label returns the label of s.
func label(s string) string { return s }

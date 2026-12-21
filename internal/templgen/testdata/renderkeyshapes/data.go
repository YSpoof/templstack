// Package renderkeyshapes is a route tree with one small page per shape a
// key of URL state can be written and used in (TestRenderKeyShapes).
package renderkeyshapes

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// length is a helper that reads the signal it is given.
func length(s rx.Signal[string]) int { return len(s.Get()) }

// options hold a signal in a field.
type options struct{ S rx.Signal[string] }

// thing has a method template.
type thing struct{}

// goShow is a Go function that returns a component of the signal.
func goShow(s rx.Signal[string]) templ.Component { return shows(s) }

// Package hand has no .templ source: its component is written in Go.
package hand

import "github.com/a-h/templ"

// Hand shows v, written by hand.
func Hand(v int) templ.Component { return templ.NopComponent }

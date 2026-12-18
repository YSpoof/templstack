// Package widgets is another module: a component written in Go that an
// application's pages call.
package widgets

import "github.com/a-h/templ"

// Badge is a component written in Go.
func Badge(s string) templ.Component { return templ.Raw("<b>" + s + "</b>") }

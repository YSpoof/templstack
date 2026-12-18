// Package widgets is another module: a component written in Go that takes a
// struct, which an application's pages hand a resource's result to.
package widgets

import "github.com/a-h/templ"

// Item is what Card shows.
type Item struct{ Title, Body string }

// Card is a component written in Go.
func Card(i Item) templ.Component { return templ.Raw("<b>" + i.Title + "</b>") }

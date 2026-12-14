// Package statusesplain is a route tree without error pages, through the
// real package ui: a chosen status gets the plain answer of the status.
package statusesplain

import "github.com/a-h/templ"

//templstack:page
func Home() templ.Component { return templ.Raw("home") }

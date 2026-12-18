// Package structstops is a route tree whose pages pass structs holding
// components in the ways the browser cannot build them.
package structstops

import "github.com/a-h/templ"

// Options holds a component among values.
type Options struct {
	Title string
	Body  templ.Component
}

// Base is embedded in Embedded.
type Base struct{ Title string }

// Embedded holds a component and embeds a struct.
type Embedded struct {
	Base
	Body templ.Component
}

// Hidden holds a component in an unexported field.
type Hidden struct {
	Title string
	body  templ.Component
}

// Mapped holds a component and a map, which the browser cannot hold.
type Mapped struct {
	Body   templ.Component
	Counts map[string]int
}

// options builds the options in Go.
func options() Options { return Options{Title: "made", Body: templ.NopComponent} }

// Package kit holds the components the pages of markedcallees call.
package kit

import "github.com/a-h/templ"

// CardOptions holds a card's title and its footer.
type CardOptions struct {
	Title  string
	Footer templ.Component
}

// BoxOptions holds a box's body.
type BoxOptions struct {
	Body templ.Component
}

// boxDefaults is a struct holding a component, built away from its call.
var boxDefaults = BoxOptions{Body: templ.NopComponent}

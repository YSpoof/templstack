package kit

import "github.com/a-h/templ"

// CardOptions holds a card's values and its parts.
type CardOptions struct {
	Title   string
	Count   int
	Actions templ.Component
	Footer  templ.Component
}

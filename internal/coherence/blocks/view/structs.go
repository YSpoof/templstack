package view

import "github.com/a-h/templ"

// PanelOptions holds a panel's values and its parts.
type PanelOptions struct {
	Title string
	Count int
	Body  templ.Component
	Tail  templ.Component
}

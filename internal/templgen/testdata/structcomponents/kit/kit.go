// Package kit has a component that takes its parts in an options struct.
package kit

import "github.com/a-h/templ"

// ModalOptions holds a modal's title and count, values, and its parts,
// components.
type ModalOptions struct {
	Title   string
	Count   int
	Actions templ.Component
	Footer  templ.Component
}

package rx

import (
	"github.com/a-h/templ"
)

// ConfirmLeave guards the page against losing unsaved input, spread
// directly into an element: <form { ConfirmLeave(dirty.Get(), "Discard
// your changes?")... }>. While the element's part of the page is live and
// condition is true, a navigation in place (a link, a GET form, ui.Go,
// ui.Replace, and back or forward where the browser lets the runtime cancel
// them) first asks with window.confirm(message), and a document unload gets
// the browser's own dialog. Server redirects are never asked. message is
// rendered once on the server, so it may not read state. `templstack
// generate` rewrites it to ref.ConfirmLeaveRef; unrewritten it fails the
// render.
func ConfirmLeave(condition bool, message string) templ.Attributer {
	return unrewritten("rx.ConfirmLeave")
}

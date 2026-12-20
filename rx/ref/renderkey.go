package ref

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/internal/link"
)

// RenderKey is the generated form around a call of rx.Query or rx.QueryFlag
// whose key the page reads where the browser does not follow it: a
// statement, a resource read's or a component's argument outside every
// block (a render key, docs/urlstate.md). The signal's binding carries
// "render" after its initial value, so a navigation that changes the key
// renders the page again instead of setting the signal alone; and the
// page's signal table holds its entry although no marker reads it, so the
// browser binds the key on a page the server rendered as a page's view
// declares it (urlState.js bindTableKeys).
func RenderKey[T any](s rx.Signal[T]) rx.Signal[T] {
	link.RenderKey(s)
	return s
}

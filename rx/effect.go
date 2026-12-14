package rx

import "github.com/a-h/templ"

// Effect runs apply in the browser each time value changes:
// @Effect(query.Get(), func(q string) { hits.Set(search.Call(q)) }). The
// expression value is tracked; apply is not, so reading a signal inside
// apply does not make the effect run again. apply is not called when the
// page starts, because the server rendered the page from the same state,
// and never on the server. Calls of one effect do not overlap: changes made
// while a call waits collapse into one more call with the latest value.
// Effect renders nothing visible. Like the other markers it must be
// rewritten by `templstack generate`; unrewritten it fails the render.
func Effect[T any](value T, apply func(T)) templ.Component { return unrewritten("rx.Effect") }

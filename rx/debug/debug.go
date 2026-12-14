// Package debug shows the page's state while it is developed:
//
//	import "github.com/yspoof/templstack/rx/debug"
//
//	@debug.Signals()
//
// It renders only in development mode (TEMPLSTACK_DEV=1, as the
// development loop runs the application); otherwise it renders nothing, and
// nothing of it reaches the page.
package debug

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// Signals renders, in development mode only, a <pre class="templstack-debug">
// that the browser fills with one line per signal and derived value of the
// page, ID TYPE = VALUE, kept up to date, as text. Style it with the class.
// Outside development mode it renders nothing.
func Signals() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if !render.Dev {
			return nil
		}
		_, err := io.WriteString(w, `<pre class="templstack-debug" data-ts-debug="`+render.Marker(ctx, "signals")+`"></pre>`)
		return err
	})
}

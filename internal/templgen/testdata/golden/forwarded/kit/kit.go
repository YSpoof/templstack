// Package kit holds components of another package than their callers,
// written in Go: the generator of the caller sees only their calls.
package kit

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// Button spreads attrs on a button.
func Button(attrs templ.Attributer, label string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<button>"+templ.EscapeString(label)+"</button>")
		return err
	})
}

// Dialog spreads attrs on a dialog.
func Dialog(attrs templ.Attributer) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<dialog></dialog>")
		return err
	})
}

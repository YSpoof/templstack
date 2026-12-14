// Package realui is generated with the default configuration: templ and the
// real github.com/yspoof/templstack/ui, so its handler runs the real error pages and cross-origin
// protection.
package realui

import (
	"context"
	"io"
	"strconv"

	"github.com/a-h/templ"
)

func text(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

//templstack:layout
func Layout() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<main>"); err != nil {
			return err
		}
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</main>")
		return err
	})
}

//templstack:page
func Home() templ.Component { return text("home") }

//templstack:error
func Oops(status int) templ.Component { return text("oops " + strconv.Itoa(status)) }

// Package barefeed is a route tree through the real package ui whose
// directory feed starts a chain of layouts of its own (//templstack:layout
// bare) that writes nothing around its pages, which write XML.
package barefeed

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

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
func Home() templ.Component { return templ.Raw("home") }

// Package statuses is a route tree whose pages and layouts fail with
// statuses they choose, through the real package ui: its generated route
// code is what any tree gets, and the error pages take the chosen status.
package statuses

import (
	"context"
	"io"
	"strconv"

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

//templstack:error
func Oops(status int) templ.Component { return templ.Raw("oops " + strconv.Itoa(status)) }

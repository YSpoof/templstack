// Package realguard is generated with the default configuration: templ and
// the real github.com/yspoof/templstack/ui, so its middleware runs with the
// real pages, error pages and redirect answers.
package realguard

import (
	"context"
	"io"
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realguard/admin"
)

func text(s string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	})
}

// Layout shows the user the middleware handed on.
//
//templstack:layout
func Layout() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<main user="+admin.User(ctx)+">"); err != nil {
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

// Oops shows the user too.
//
//templstack:error
func Oops(status int) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "oops "+strconv.Itoa(status)+" for "+admin.User(ctx))
		return err
	})
}

// Package posts has its own layout and error page; post 7 is forbidden.
package posts

import (
	"context"
	"io"
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

//templstack:layout
func Layout() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<posts>"); err != nil {
			return err
		}
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</posts>")
		return err
	})
}

//templstack:page
func Post(id int) templ.Component {
	if id == 7 {
		return ui.Fail(403)
	}
	return templ.Raw("post " + strconv.Itoa(id))
}

//templstack:error
func Oops(status int) templ.Component { return templ.Raw("posts oops " + strconv.Itoa(status)) }

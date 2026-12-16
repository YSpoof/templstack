// Package realslash is generated with the default configuration, templ and
// the real github.com/yspoof/templstack/ui, and //templstack:slash: its
// handler runs the real redirect answers, forms and cross-origin protection
// with page addresses that end in a slash.
//
//templstack:slash
package realslash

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

//templstack:page
func Home() templ.Component { return text("home") }

//templstack:error
func Oops(status int) templ.Component { return text("oops " + strconv.Itoa(status)) }

// Package realdoc is generated with the default configuration: templ and the
// real github.com/yspoof/templstack/ui. It has no layout, so its pages and
// its error page render in the framework's default document.
package realdoc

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
func Home() templ.Component { return text("<p>home</p>") }

//templstack:error
func Oops(status int) templ.Component { return text("<p>oops " + strconv.Itoa(status) + "</p>") }

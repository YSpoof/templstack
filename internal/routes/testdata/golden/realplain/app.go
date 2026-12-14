// Package realplain is generated with the default configuration and has no
// error page: the plain answers of the real github.com/yspoof/templstack/ui.
package realplain

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

//templstack:page
func Home() templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "home")
		return err
	})
}

package admin

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

//templstack:page
func Index() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "admin of "+User(ctx))
		return err
	})
}

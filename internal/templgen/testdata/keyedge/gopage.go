package keyedge

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// GoPage is written in Go: the generator keeps no keys of it, so its
// declaration of the layout's key is not seen.
//
//templstack:page
func GoPage() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rx.Query(ctx, "k", 1)
		return nil
	})
}

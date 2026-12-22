package golayout

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// Layout is written in Go: the generator keeps no keys of it.
//
//templstack:layout bare
func Layout() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rx.Query(ctx, "gokey", 1)
		return templ.GetChildren(ctx).Render(ctx, w)
	})
}

// Package unseen stands for a package below admin that the route generator
// does not see, so no chain is registered for it: its only file is for
// another system or behind a build tag, or its directory is one the walk
// skips. Its procedures and shards are behind the chain of admin, the
// nearest registered package above it.
package unseen

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
)

var (
	// Purge returns the user of its request.
	Purge = ui.NewProc0("mw.unseen.purge", func(cx *ui.Cx) string { return mwtest.User(cx.Context()) })
	// Stats renders the user of its request.
	Stats = ui.NewShard0("mw.unseen.stats", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "unseen stats of "+mwtest.User(ctx))
			return err
		})
	})
)

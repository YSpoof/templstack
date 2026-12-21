package view

import (
	"context"
	"io"
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// keepShard is placed in KeepServer: its State is the shard's own.
var keepShard = ui.NewShard0("pages.keepShard", KeepShardBody)

// goKeepOpen makes a State in a Go file, which the generator does not
// rewrite: unknown in member k (keepserver.templ).
func goKeepOpen(ctx context.Context) rx.Signal[bool] { return rx.State(ctx, false) }

// keepKind is a value whose type depends on n, for a type switch.
func keepKind(n int) any {
	if n%2 == 0 {
		return n
	}
	return strconv.Itoa(n)
}

// keepFeed is a component written in Go that renders keepCard once for
// each title of its list: the generator does not read what it renders, so
// its call is wrapped, given no data as it is (keepserver.templ).
func keepFeed() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, title := range []string{"one", "two"} {
			if err := keepCard(title).Render(ctx, w); err != nil {
				return err
			}
		}
		return nil
	})
}

// keepCrumbsKey is the key of the crumbs left in a render's context.
type keepCrumbsKey struct{}

// withKeepCrumbs returns ctx with a trail of n crumbs left
// (keepserver.templ).
func withKeepCrumbs(ctx context.Context, n int) context.Context {
	return context.WithValue(ctx, keepCrumbsKey{}, &n)
}

// nextKeepCrumb takes one crumb of the trail of ctx and returns how many
// were left, 0 at its end.
func nextKeepCrumb(ctx context.Context) int {
	left, _ := ctx.Value(keepCrumbsKey{}).(*int)
	if left == nil || *left == 0 {
		return 0
	}
	*left--
	return *left + 1
}

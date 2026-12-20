package view

import (
	"context"
	"strconv"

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

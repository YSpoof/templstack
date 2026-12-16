package admin

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest"
)

// Flight refreshes Stats, which it declares with ui.Refreshes: the shard's
// chain is its own, so its answer carries the render.
var Flight = ui.NewProc0("mw.admin.flight", func(cx *ui.Cx) string {
	cx.Refresh(Stats)
	return mwtest.User(cx.Context())
}, ui.Refreshes(Stats))

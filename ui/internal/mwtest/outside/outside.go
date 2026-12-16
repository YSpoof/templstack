// Package outside is behind no middleware and refreshes a guarded shard.
package outside

import (
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin"
)

// Flight refreshes admin's Stats, which its own request does not guard:
// the answer names the shard, and the browser asks for it behind its
// middleware.
var Flight = ui.NewProc0("mw.outside.flight", func(cx *ui.Cx) int {
	cx.Refresh(admin.Stats)
	return 1
}, ui.Refreshes(admin.Stats))

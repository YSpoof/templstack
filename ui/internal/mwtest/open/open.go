// Package open is outside every route tree and places a guarded shard in a
// shard of its own.
package open

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin"
)

// Placing places admin's Stats; a request for it runs no middleware.
var Placing = ui.NewShard0("mw.open.placing", func() templ.Component { return admin.Stats.Component() })

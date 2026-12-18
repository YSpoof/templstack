// Package kit declares a shard and an event under names its importer
// declares too.
package kit

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

var Cards = ui.NewShard0("room.cards", func() templ.Component { return templ.NopComponent })

var ping = ui.NewEvent("room:ping")

// Package audit is below the attached package ban: its declarations are
// behind the middleware of admin too.
package audit

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Log is a shard below the attached package.
var Log = ui.NewShard0("audit.log", func() templ.Component { return templ.Raw("log") })

// Package realfeature is a feature package of the real ui that the golden
// tree realattach attaches.
package realfeature

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

var (
	// Ping is a procedure of the attached package.
	Ping = ui.NewProc0("realfeature.ping", func(*ui.Cx) string { return "feature" })
	// List is a shard of the attached package.
	List = ui.NewShard0("realfeature.list", func() templ.Component { return templ.Raw("list") })
)

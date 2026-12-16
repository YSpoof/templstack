// Package framed is a directory of the gated tree whose page has a layout:
// the page renders in the page region (ui.PageRegion), so its signals and
// shards have the region's identities, "0:N" and "0.N", while the layout's
// keep the page's numbering. Regenerate its Go with the gated tree's.
package framed

import "github.com/yspoof/templstack/ui"

// The shard of the layout and those of the page.
var (
	Menu    = ui.NewShard1("framed.menu", menu)
	Results = ui.NewShard1("framed.results", results)
	Outer   = ui.NewShard1("framed.outer", outer)
	Inner   = ui.NewShard1("framed.inner", inner)
)

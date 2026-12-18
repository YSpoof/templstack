package gapsislands

import "github.com/yspoof/templstack/ui"

func init() {
	once = ui.NewShard0("gapsislands.once", Later)
	twice = ui.NewShard0("gapsislands.twice", Later)
	twice = ui.NewShard0("gapsislands.twice2", Later)
}

func init() { split = ui.NewShard0("gapsislands.split", Later) }

func init() { split = ui.NewShard0("gapsislands.split2", Later) }

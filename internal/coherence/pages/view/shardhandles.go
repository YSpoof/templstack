package view

import "github.com/yspoof/templstack/ui"

// initShard is set in init, as a shard whose component refers to it is.
var initShard ui.Shard0

func init() { initShard = ui.NewShard0("pages.initShard", Later) }

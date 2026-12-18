// Package kit holds a component that reads a shard of its own.
package kit

import "github.com/yspoof/templstack/ui"

var feed = ui.NewShard0("shardhandles.feed", Feed)

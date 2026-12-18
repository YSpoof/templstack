// Package kit holds an unexported shard, whose handle its forms file
// registers for the views of other packages that hold it.
package kit

import "github.com/yspoof/templstack/ui"

var feed = ui.NewShard0("shardheld.feed", Feed)

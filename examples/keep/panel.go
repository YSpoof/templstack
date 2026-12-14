package main

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// panel is the shard the page renders again with its button.
var panel = ui.NewShard0("keep.panel", Panel)

// renders counts the panel's renders, for every visitor together.
var renders atomic.Int64

// rendered counts one more render of the panel.
func rendered() int64 { return renders.Add(1) }

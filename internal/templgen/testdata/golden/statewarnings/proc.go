// Package statewarnings reads derived values, procedure state and shard
// state where the browser cannot follow them.
package statewarnings

import "github.com/yspoof/templstack/ui"

var save = ui.NewProc1("templgenTest.stateSave", func(cx *ui.Cx, n int) int { return n })

// results is never registered: the package is generated, not run.
var results ui.Shard1[int]

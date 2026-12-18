// Package shardhandles is a route tree whose pages and components hold the
// handles of shards: Refresh in a handler, Pending and Failed read in the
// template, a handle passed to a component.
package shardhandles

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var results = ui.NewShard1("shardhandles.results", Results)

var panel = ui.NewShard0("shardhandles.panel", Panel)

// rows is set in init, as a shard whose component refers to it must be.
var rows ui.Shard1[rx.Signal[int]]

func init() { rows = ui.NewShard1("shardhandles.rows", Rows) }

// wrapped is made by a function, whose name the generator does not read.
var wrapped = makeShard()

func makeShard() ui.Shard0 { return ui.NewShard0("shardhandles.wrapped", Panel) }

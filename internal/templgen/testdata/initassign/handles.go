// Package initassign has a page per shard or server event set in a func
// init otherwise than by one assignment of one call: with :=, which
// declares a local, by a tuple of calls, by a call of two values, or
// changed again with +=.
package initassign

import "github.com/yspoof/templstack/ui"

var (
	shardLocal         ui.Shard0
	shardOne, shardTwo ui.Shard0
	shardP, shardQ     ui.Shard0
	eventLocal         ui.Event
	eventOne, eventTwo ui.Event
	eventP, eventQ     ui.Event
	eventPlus          ui.Event
)

func init() {
	shardLocal := ui.NewShard0("initassign.local", Part)
	_ = shardLocal
	shardOne, shardTwo = ui.NewShard0("initassign.one", Part), ui.NewShard0("initassign.two", Part)
	shardP, shardQ = twoShards()
	eventLocal := ui.NewEvent("initassign:local")
	_ = eventLocal
	eventOne, eventTwo = ui.NewEvent("initassign:one"), ui.NewEvent("initassign:two")
	eventP, eventQ = twoEvents()
	eventPlus = ui.NewEvent("initassign:plus")
	eventPlus += "x"
}

func twoShards() (ui.Shard0, ui.Shard0) {
	return ui.NewShard0("initassign.p", Part), ui.NewShard0("initassign.q", Part)
}

func twoEvents() (ui.Event, ui.Event) {
	return ui.NewEvent("initassign:p"), ui.NewEvent("initassign:q")
}

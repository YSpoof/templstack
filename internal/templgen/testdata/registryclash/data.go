// Package registryclash is a route tree whose declarations give a registry
// of ui one name twice: in the package, and in it and its package kit.
package registryclash

import (
	"github.com/yspoof/templstack/ui"

	"github.com/yspoof/templstack/internal/templgen/testdata/registryclash/kit"
)

var offer = ui.NewProc1("room.offer", func(cx *ui.Cx, n int) int { return n })

// offers has the name of the procedure offer: one registry holds both.
var offers = ui.NewResource0("room.offer", func(cx *ui.Cx) (int, error) { return 1, nil })

// panel has it too, in the registry of shards.
var panel = ui.NewShard0("room.offer", Panel)

// cards, set in init, has the name of kit's shard.
var cards ui.Shard0

func init() { cards = ui.NewShard0("room.cards", Panel) }

// ping has the name of kit's event.
var ping = ui.NewEvent("room:ping")

// computed has a name the generator does not read.
var computed = ui.NewProc0(name(), func(cx *ui.Cx) int { return 1 })

func name() string { return "room.offer" }

var _ = kit.Cards

// Package kit exports shards that the pages of another package place.
package kit

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

var (
	// Cards is declared with a constant name and options.
	Cards = ui.NewShard1("shardforeign.cards", CardList, ui.Debounce(300*time.Millisecond), ui.Live())

	// Panel is set in init, as a shard whose component refers to it must be.
	Panel ui.Shard0

	// Built is made by a function, whose name the generator does not read.
	Built = build()
)

func init() { Panel = ui.NewShard0("shardforeign.panel", PanelBody) }

func build() ui.Shard0 { return ui.NewShard0("shardforeign.built", PanelBody) }

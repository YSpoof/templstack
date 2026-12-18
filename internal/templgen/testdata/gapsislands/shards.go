// Package gapsislands has a page per shard declaration the generator reads
// or cannot read.
package gapsislands

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// once is set by one assignment in the init of another file: readable.
var once ui.Shard0

// twice is set by two assignments in the init of another file.
var twice ui.Shard0

// split is set in two init functions of another file, once in each.
var split ui.Shard0

// built is built by a function call.
var built = makeShard()

func makeShard() ui.Shard0 { return ui.NewShard0("gapsislands.built", Later) }

// delay is a variable, not a constant.
var delay = 300 * time.Millisecond

// pause is a constant duration: readable.
const pause = 2 * time.Second

var slow = ui.NewShard0("gapsislands.slow", Later, ui.Debounce(delay))

var ticking = ui.NewShard0("gapsislands.ticking", Later, ui.Every(interval()))

var steady = ui.NewShard0("gapsislands.steady", Later, ui.Every(pause), ui.Debounce(250*time.Millisecond))

func interval() time.Duration { return 2 * time.Second }

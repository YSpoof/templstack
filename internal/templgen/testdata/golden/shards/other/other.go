// Package other registers a component of package shards, which the
// generator of shards does not see.
package other

import (
	"github.com/yspoof/templstack/internal/templgen/testdata/golden/shards"
	"github.com/yspoof/templstack/ui"
)

var foreign = ui.NewShard1("templgenTest.foreign", shards.Foreign)

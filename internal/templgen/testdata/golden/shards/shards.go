// Package shards has components registered as shards, in this file and in
// the Go of a template, helpers of shards, and components that are not
// recognized as shards.
package shards

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

type rxString = rx.Signal[string]

var results = ui.NewShard2("templgenTest.results", Results)

var save = ui.NewProc1("templgenTest.shardSave", func(cx *ui.Cx, n int) int { return n })

var generic = ui.NewShard1("templgenTest.generic", Generic[string])

// register is a wrapper around NewShard1, which the generator does not
// follow.
func register(name string, c func(q rxString) templ.Component) ui.Shard1[rxString] {
	return ui.NewShard1(name, c)
}

var wrapped = register("templgenTest.wrapped", Wrapped)

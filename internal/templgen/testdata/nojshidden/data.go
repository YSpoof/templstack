// Package nojshidden has csr=false pages whose construct that needs the
// browser runtime is out of the check's sight.
package nojshidden

import (
	"context"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// built is a live shard built by a function call.
var built = liveOf()

func liveOf() ui.Shard0 { return ui.NewShard0("nojshidden.built", Later, ui.Live()) }

// options is a live shard whose options are spread.
var options = ui.NewShard0("nojshidden.options", Later, liveOptions...)

var liveOptions = []ui.ShardOption{ui.Live()}

// counter declares state for its caller.
func counter(ctx context.Context) rx.Signal[int] { return rx.State(ctx, 0) }

// clicker is a handler made in Go.
func clicker() templ.Attributer { return on.Click(func() {}) }

// classes is a plain value: a page without the runtime may call it.
func classes(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// attrs are attributes made in Go.
func attrs() templ.Attributes { return templ.Attributes{"data-x": "1"} }

// badge is a component written in Go.
func badge() templ.Component { return templ.Raw("<b>badge</b>") }

// made is a handler made by a function value.
var made = func() templ.Attributer { return on.Click(func() {}) }

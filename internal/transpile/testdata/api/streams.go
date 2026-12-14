package api

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var (
	feed      ui.Stream1[string, string]
	feedQuery rx.Signal[string]
	feedRows  rx.Signal[string]
	feedDone  rx.Signal[bool]
	feedAll   ui.Stream0[int]
)

// StreamCases are the expressions of streams.
var StreamCases = map[string]any{
	"streamEach": func() {
		feed.Each(feedQuery.Get(), func(r string) { feedRows.Set(r) })
		feedDone.Set(true)
	},
	"streamEachNoArgs": func() { feedAll.Each(func(n int) { count.Set(n) }) },
	"streamState":      func() bool { return feed.Pending() && feed.Failed() == "" },
	"streamEffect": func(q string) {
		feed.Each(q, func(r string) { feedRows.Set(r) })
	},
}

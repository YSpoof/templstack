package api

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var (
	save    ui.Proc1[string, int]
	total   rx.Computed[int]
	profile rx.Computed[User]
	pct     rx.Signal[float64]
	results ui.Shard2[rx.Signal[string], int]
	signup  ui.Form[struct{ Email string }]
	order   ui.Form[struct{ Items []struct{ Price float64 } }]
)

// State maps a test name to an expression reading procedure or shard
// state or a derived value.
var State = map[string]any{
	"procPending": save.Pending(),
	"procFailed":  rx.If(save.Failed() != "", "failed", ""),
	"procPendingThenCall": func() {
		if !save.Pending() {
			count.Set(save.Call(label.Get()))
		}
	},
	"shardPending": results.Pending(),
	"shardFailed":  results.Failed(),
	"formError":    signup.Error("Email"),
	"formState":    rx.If(signup.Pending(), "sending", signup.Failed()),
	"formInHandler": func() {
		label.Set(signup.Error(""))
	},
	"formReset":      func() { signup.Reset() },
	"formProgress":   rx.Format(signup.Progress()) + ":" + rx.Format(signup.Sent()) + "/" + rx.Format(signup.Total()),
	"formProgressIn": func() { label.Set(rx.Format(signup.Sent() / 1024)) },
	"formCancel":     func() { signup.Cancel() },
	"formResetEvent": func(e rx.Event) { label.Set("x"); signup.Reset() },
	"formRowError":   order.Error(order.Name("Items", n, "Price")),
	"formRowName":    order.Name("Items", n, "Price"),
	"shardInHandler": func() {
		label.Set(results.Failed())
	},
	"shardRefresh": func() { results.Refresh() },
	"shardRefreshEffect": func(v int) {
		if v > 0 {
			results.Refresh()
		}
	},
	"shardRefreshNested": func() {
		later := func() { results.Refresh() }
		later()
	},
	"shardRefreshAfterCall": func() {
		save.Call("x")
		results.Refresh()
	},
	"derivedRead":   total.Get() + n,
	"formatPercent": rx.Format(pct.Get()) + "%",
	"formatKinds":   rx.Format(n) + rx.Format(x) + rx.Format(open) + rx.Format(name) + rx.Format[int](3) + rx.Format(c1),
	"formatInFunc":  func() { label.Set(rx.Format(count.Get() + 1)) },
	"callOnly":      func() { save.Call("x") },
	"derivedStruct": func() string { return profile.Get().Name },
}

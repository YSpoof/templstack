// Package procs holds handlers that call procedures. It is type-checked and
// translated by proc_test.go, never compiled into a test: Go cannot run Call,
// and NewProc would register a procedure. The variable names match the fake
// procedures in driver.js.
package procs

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var (
	double ui.Proc1[int, int]
	kinds  ui.Proc3[int, float64, string, string]
	fail   ui.Proc0[int]
	rows   ui.Stream1[int, int]
	// results is a shard; only its state is read.
	results ui.Shard1[rx.Signal[string]]
	// list is a shard a handler refreshes.
	list ui.Shard0
	// upload is a form at rest, of the browser's form state.
	upload ui.Form[struct{ Title string }]
)

// Handlers maps a test name to a handler.
var Handlers = map[string]any{
	// The statement after Each runs when the stream has ended.
	"streamEach": func(count rx.Signal[int]) {
		rows.Each(3, func(v int) { count.Set(count.Get() + v) })
		count.Set(count.Get() * 2)
	},
	"procResultUsed": func(count rx.Signal[int]) { count.Set(double.Call(count.Get())) },
	"procThenStatement": func(count rx.Signal[int]) {
		count.Set(double.Call(count.Get()))
		count.Set(count.Get() + 1)
	},
	"procTwoCalls":  func(count rx.Signal[int]) { count.Set(double.Call(count.Get()) + double.Call(3)) },
	"procValueForm": func(out rx.Signal[string]) { out.Set(kinds.Call(1, 1.5, "a")) },
	"procReturned":  func(n int) int { return double.Call(n) + 1 },
	"procPanicAfterAwait": func(count rx.Signal[int], d int) {
		count.Set(double.Call(count.Get()))
		count.Set(10 / d)
		count.Set(3)
	},
	// State reads are not awaited, so this handler is synchronous.
	"procState": func(out rx.Signal[string]) {
		out.Set(rx.If(fail.Pending(), "busy", "idle") + ":" + fail.Failed() + rx.If(double.Pending(), "!", ""))
	},
	// The upload state of a form at rest, as the server writes it
	// (proc_test.go compares it with ui.Form's).
	"formAtRest": func(out rx.Signal[string]) {
		out.Set(rx.Format(upload.Progress()) + ":" + rx.Format(upload.Sent()) + ":" + rx.Format(upload.Total()))
	},
	// A shard's state reads as a procedure's: false and "" on the server,
	// the idle state of the fake shard.
	"shardState": func(out rx.Signal[string]) {
		out.Set(rx.If(results.Pending(), "busy", "idle") + ":" + results.Failed())
	},
	// The fake shard's Failed counts its refreshes, so the outcome shows
	// that Refresh ran once, before the statement after it.
	"shardRefresh": func(out rx.Signal[string]) {
		list.Refresh()
		out.Set(list.Failed())
	},
	"procRejected": func(count rx.Signal[int]) {
		count.Set(1)
		count.Set(fail.Call())
		count.Set(2)
	},
}

// Shared holds cases in the shape of the map Shared of package cases: the
// case literal declares shared functions and returns the handler.
var Shared = map[string]any{
	// done is set after the procedure's answer, as in Go.
	"sharedProcThenSet": func(n rx.Signal[int], done rx.Signal[bool]) func() {
		save := func() { n.Set(double.Call(n.Get())) }
		return func() {
			save()
			done.Set(n.Get() == 42)
		}
	},
	// A waiting shared function called through another.
	"sharedProcChain": func(n rx.Signal[int], done rx.Signal[bool]) func() {
		save := func() { n.Set(double.Call(n.Get())) }
		saveTwice := func() { save(); save() }
		return func() {
			saveTwice()
			done.Set(n.Get() == 84)
		}
	},
}

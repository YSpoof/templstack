package api

import "github.com/yspoof/templstack/rx"

// EventCases are the expressions of rx.Dispatch, in handlers and in the
// functions of an Effect and a trigger with values, of the reads of the
// Event and of Event.PreventDefault.
var EventCases = map[string]any{
	"dispatchNoEvent":    func() { rx.Dispatch("todo:saved") },
	"dispatchWithEvent":  func(e rx.Event) { rx.Dispatch("todo:saved", e.Value()); label.Set(e.Detail()) },
	"dispatchBlankEvent": func(_ rx.Event) { rx.Dispatch("app:x", label.Get()) },
	"dispatchUnnamed":    func(rx.Event) { rx.Dispatch("app:x") },
	"dispatchConstant":   func() { rx.Dispatch(savedEvent, "7") },
	"dispatchNested": func() {
		later := func() { rx.Dispatch("app:later") }
		later()
	},
	"dispatchAfterCall": func() { count.Set(double.Call(1)); rx.Dispatch("app:done") },
	"detail":            func(e rx.Event) { label.Set(e.Detail()) },
	"scrollAt":          func(e rx.Event) { count.Set(e.ScrollLeft() / e.ClientWidth()) },
	"scrollBox": func(e rx.Event) {
		count.Set(e.ScrollTop() + e.ScrollWidth() + e.ScrollHeight() + e.ClientHeight())
	},
	"open": func(e rx.Event) {
		if !e.Open() {
			flag.Set(true)
		}
	},
	"preventIf": func(e rx.Event) {
		if open && e.Key() == "Enter" {
			e.PreventDefault()
			return
		}
		count.Set(1)
	},
	"preventBeforeCall": func(e rx.Event) { e.PreventDefault(); count.Set(double.Call(1)) },
	"preventInLoop": func(e rx.Event) {
		for i := 0; i < 2; i++ {
			e.PreventDefault()
		}
	},
	"preventElseWait": func(e rx.Event) {
		if open {
			e.PreventDefault()
		} else {
			count.Set(double.Call(1))
		}
	},
	"preventThenEach": func(e rx.Event) {
		e.PreventDefault()
		feedAll.Each(func(n int) { count.Set(n) })
	},
	"pointer": func(e rx.Event) { count.Set(e.ClientX() + e.ClientY() + e.PageX() + e.PageY()) },
	"targetMatches": func(e rx.Event) {
		if e.TargetMatches("button, a") {
			count.Set(1)
		}
	},
	"dispatchEffect": func(v string) { rx.Dispatch("app:status", v) },
	"dispatchSize":   func(w, h int) { rx.Dispatch("app:size") },
	"dispatchEffectAfterCall": func(v int) {
		count.Set(double.Call(v))
		rx.Dispatch("app:done")
	},
	"dispatchEffectNested": func(v int) {
		later := func() { rx.Dispatch("app:later") }
		later()
	},
	"dispatchShadow": func() {
		e := 1
		count.Set(e)
		rx.Dispatch("app:x")
	},
}

const savedEvent = "todo:saved"

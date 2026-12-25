package api

import (
	"time"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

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
	"pointerFacts": func(e rx.Event) {
		if e.PointerType() == "pen" {
			count.Set(e.Button() + e.Buttons())
		}
	},
	"modifiedClick": func(e rx.Event) {
		if e.TargetMatches("a") && !e.CtrlKey() && !e.MetaKey() && !e.ShiftKey() || e.AltKey() {
			count.Set(1)
		}
	},
	// The long press of docs/expressionhandlers.md: on.PointerDown sets held and
	// starts a timer that reads it, on.PointerUp clears it.
	"longPressDown": func() {
		held.Set(true)
		ui.After(600*time.Millisecond, func() {
			if held.Get() {
				flag.Set(true)
			}
		})
	},
	"longPressUp": func() { held.Set(false) },
	"targetMatches": func(e rx.Event) {
		if e.TargetMatches("button, a") {
			count.Set(1)
		}
	},
	"targetData":     func(e rx.Event) { label.Set(e.TargetData("li[data-key]", "track-id2")) },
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

// Pairing, Track and Album are details of events: a flat struct, one with
// an optional value and a struct that holds others.
type (
	Pairing struct {
		State, Peer string
		LAN         bool
	}
	Track struct {
		ID    int
		Title *string
	}
	Album struct {
		By     Pairing
		Tracks []Track
		Price  float64
	}
)

// DetailCases are the expressions of rx.DetailOf, and of rx.Dispatch with a
// detail that is not a text.
var DetailCases = map[string]any{
	"detailStruct":   func(e rx.Event) { label.Set(rx.DetailOf(e, Pairing{State: "none"}).State) },
	"detailSlice":    func(e rx.Event) { count.Set(len(rx.DetailOf(e, []Track{}))) },
	"detailNilSlice": func(e rx.Event) { count.Set(len(rx.DetailOf[[]Track](e, nil))) },
	"detailString":   func(e rx.Event) { label.Set(rx.DetailOf(e, "")) },
	"detailInt":      func(e rx.Event) { count.Set(rx.DetailOf(e, 7)) },
	"detailNested":   func(e rx.Event) { label.Set(rx.DetailOf(e, Album{}).By.Peer) },
	"detailLater": func(e rx.Event) {
		read := func() string { return rx.DetailOf(e, Pairing{}).Peer }
		label.Set(read())
	},
	"dispatchStruct": func() { rx.Dispatch("app:state", Pairing{State: "paired", LAN: true}) },
	"dispatchSlice":  func() { rx.Dispatch("app:tracks", []Track{{ID: 1}}) },
	"dispatchInt":    func() { rx.Dispatch("app:count", count.Get()) },
	"dispatchConsts": func() { rx.Dispatch("app:n", 1); rx.Dispatch("app:n", 1.5); rx.Dispatch("app:n", true) },
	"dispatchOptional": func() {
		t := Track{ID: 2}
		rx.Dispatch("app:title", t.Title)
	},
	"dispatchStructEffect": func(v string) { rx.Dispatch("app:state", Pairing{State: v}) },
}

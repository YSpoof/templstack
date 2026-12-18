package api

import (
	"maps"

	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
)

// sharedRow is a row a shared function reads through a field path: the
// signal keeps it from being captured whole.
type sharedRow struct {
	ID  string
	Hit rx.Signal[int]
}

// component stands for a template component: its local function
// variables are shared functions of the handlers it returns, also of those
// inside an inner literal, as a children block is.
func component(rows []sharedRow) map[string]any {
	var chosen, typed rx.Signal[string]
	var done rx.Signal[bool]
	var last rx.Signal[int]
	var fa, fb, fx rx.Signal[float64]
	choose := func() { chosen.Set(typed.Get()); typed.Set("") }
	clear := func() { typed.Set("") }
	pick := func() { chosen.Set(typed.Get()); clear() }
	priced := func() { count.Set(lineTotal(count.Get(), 1000)) }
	local := func() { v := typed.Get() + "!"; chosen.Set(v) }
	add := func(n int) int { count.Set(count.Get() + n); return count.Get() }
	announce := func() { rx.Dispatch("item-added") }
	scale := func() { fx.Set(fa.Get() * fb.Get()) }
	times := func() { v := fa.Get(); v *= fb.Get(); fx.Set(v) }
	reset := func() { count.Set(0) }
	submit := func(e rx.Event) { e.PreventDefault(); count.Set(double.Call(len(e.Value()))) }
	save := func() { count.Set(double.Call(count.Get())) }
	saveAll := func() { save(); flag.Set(true) }
	hold := func() { flag.SetOptimistic(true) }
	report := func() { label.Set("seen") }
	var empty = func() {}
	push := func(text string) { label.Set(text); signup.Reset() }
	refocus := func() { rx.ElementByID("loadButton").Focus() }
	tally := func(xs []int) { last.Set(len(xs)) }
	cases := map[string]any{
		"sharedCall": func() { choose() },
		"sharedTwice": func(e rx.Event) {
			if e.Key() == "Enter" {
				choose()
			} else {
				choose()
			}
		},
		"sharedTwoA": func() { choose() },
		"sharedTwoB": func(e rx.Event) {
			if e.Key() == "Enter" {
				e.PreventDefault()
				choose()
			}
		},
		"sharedChain":     func() { pick() },
		"sharedPkgFunc":   func() { priced() },
		"sharedLocal":     func() { local() },
		"sharedResult":    func() { last.Set(add(5)) },
		"sharedDispatch":  func() { announce() },
		"sharedFloat":     func() { scale() },
		"sharedFloatName": scale,
		"sharedTimes":     func() { times() },
		"sharedReset":     reset,
		"sharedInPlace":   func() { count.Set(0) },
		"sharedSubmit":    submit,
		"sharedSave":      func() { save(); done.Set(true) },
		"sharedSaveChain": func() { saveAll() },
		"sharedHold":      func() { hold() },
		"sharedEffect":    func(n int) { report() },
		"sharedEmpty":     func() { empty() },
		"sharedByID":      func() { done.Set(false); refocus() },
		"sharedOwnLocal":  func() { chosen := 1; _ = chosen; choose() },
		// A handler runs in the browser only: nothing compares its x *= y.
		"handlerTimes": func() { v := fa.Get(); v *= fb.Get(); fx.Set(v + 1) },
		// An untyped nil for a slice parameter is an empty slice at every
		// call of a translated function, as at a package function's.
		"sharedNil":    func() { tally(nil) },
		"literalNil":   func() { last.Set(func(xs []int) int { return len(xs) }(nil)) },
		"localFuncNil": func() { size := func(xs []int) int { return len(xs) }; last.Set(size(nil)) },
		// The handlers of on.Flash and on.Failure (transpile.ValueHandler)
		// call shared functions as any handler does.
		"sharedInFlash":         func(f on.FlashMessage) { push(f.Text) },
		"sharedSaveInFailure":   func(f on.RequestFailure) { save() },
		"sharedDispatchInFlash": func(f on.FlashMessage) { announce() },
	}
	// A name declared again only after the handler is not seen there.
	{
		maps.Copy(cases, map[string]any{"sharedLaterName": func() { choose() }})
		chosen := 1
		_ = chosen
	}
	// An inner literal, as templ makes of a children block.
	inner := func() map[string]any {
		return map[string]any{"sharedInner": func() { choose() }}
	}
	maps.Copy(cases, inner())
	for _, row := range rows {
		mark := func() { chosen.Set(row.ID); row.Hit.Set(1) }
		maps.Copy(cases, map[string]any{"sharedLoop": func() { mark() }})
	}
	return cases
}

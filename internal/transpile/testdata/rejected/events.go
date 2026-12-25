package rejected

import "github.com/yspoof/templstack/rx"

var eventName = "app:x"

var eventCases = []any{
	func() int { rx.Dispatch("app:x"); return 1 },                                 // want "dispatching outside a handler"
	func() bool { rx.Dispatch("app:x"); return true }(),                           // want "dispatching outside a handler"
	func() { rx.Dispatch("click") },                                               // want "rx.Dispatch of \"click\": an application event name"
	func() { rx.Dispatch("toast") },                                               // want "holds - : or ."
	func() { rx.Dispatch("templstack:navigate") },                                 // want "does not start with templstack:"
	func() { rx.Dispatch(eventName) },                                             // want "the event name of rx.Dispatch must be a constant"
	func() { rx.Dispatch("app:x", "a", "b") },                                     // want "at most one detail"
	func() { rx.Dispatch("app:x", []any{"a", "b"}...) },                           // want "at most one detail"
	func() { rx.Dispatch("app:x", map[string]int{"a": 1}) },                       // want "rx.Dispatch with a detail of type map[string]int is not supported"
	func() { rx.Dispatch("app:x", func() {}) },                                    // want "rx.Dispatch with a detail of type func() is not supported"
	func() { rx.Dispatch("app:x", any("a")) },                                     // want "rx.Dispatch with a detail of type any is not supported"
	func() { rx.Dispatch("app:x", nil) },                                          // want "rx.Dispatch with a detail of type untyped nil is not supported"
	func() { rx.Dispatch("app:x", int64(1)) },                                     // want "rx.Dispatch with a detail of type int64 is not supported in a reactive expression; use int and convert at the boundary"
	func() { rx.Dispatch("app:x", hidden) },                                       // want "rx.Dispatch with a detail of type rejected.Hidden with the unexported field secret of rejected.Hidden is not supported"
	func(e rx.Event) { _ = rx.DetailOf(e, map[string]int{}) },                     // want "rx.DetailOf of type map[string]int is not supported"
	func(e rx.Event) { _ = rx.DetailOf[func()](e, nil) },                          // want "rx.DetailOf of type func() is not supported"
	func(e rx.Event) { _ = rx.DetailOf[any](e, nil) },                             // want "rx.DetailOf of type any is not supported"
	func(e rx.Event) { _ = rx.DetailOf(e, int64(1)) },                             // want "rx.DetailOf of type int64 is not supported in a reactive expression; use int and convert at the boundary"
	func(e rx.Event) { _ = rx.DetailOf(e, hidden) },                               // want "rx.DetailOf of type rejected.Hidden with the unexported field secret of rejected.Hidden is not supported"
	func(e rx.Event) { _ = rx.DetailOf(e, &User{}) },                              // want "rx.DetailOf of type *rejected.User is not supported"
	func(e rx.Event) bool { return e.TargetMatches(eventName) },                   // want "the selector of TargetMatches is a constant string that is not empty"
	func(e rx.Event) bool { return e.TargetMatches("") },                          // want "the selector of TargetMatches is a constant string that is not empty"
	func(e rx.Event) string { return e.TargetData(eventName, "key") },             // want "the selector of TargetData is a constant string that is not empty"
	func(e rx.Event) string { return e.TargetData("li", eventName) },              // want "the name of TargetData is a constant of lower-case letters, digits and hyphens, as e.TargetData(\"li\", \"track-id\") for data-track-id"
	func(e rx.Event) string { return e.TargetData("li", "Key") },                  // want "the name of TargetData is a constant of lower-case letters, digits and hyphens"
	func(e rx.Event) string { return e.TargetData("input", "ts-ref") },            // want "the name of TargetData may not start with ts- or templstack-: those attributes are the framework's markers"
	func(e rx.Event) string { return e.TargetData("script", "templstack-token") }, // want "the name of TargetData may not start with ts- or templstack-"
	func(e rx.Event) string { return e.TargetData("li", "") },                     // want "the name of TargetData is a constant of lower-case letters, digits and hyphens"
}

// preventCases call PreventDefault where it would run after the event was
// handled.
var preventCases = []any{
	func(e rx.Event) { double.Call(1); e.PreventDefault() }, // want "e.PreventDefault() would run after the event was handled: the handler waits"
	func(e rx.Event) { // want "the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it"
		_ = double.Call(1) + 1
		if true {
			e.PreventDefault()
		}
	},
	func(e rx.Event) { feed.Each("q", func(r string) {}); e.PreventDefault() }, // want "the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it"
	// Source order decides, also when the wait is in another branch at run
	// time: a branch that returns, an else, a loop that has ended.
	func(e rx.Event) { // want "the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it"
		if e.Key() == "x" {
			double.Call(1)
			return
		}
		e.PreventDefault()
	},
	func(e rx.Event) { // want "the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it"
		if e.Key() == "x" {
			double.Call(1)
		} else {
			e.PreventDefault()
		}
	},
	func(e rx.Event) { // want "the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it"
		for _, s := range []string{"a"} {
			feed.Each(s, func(r string) {})
		}
		e.PreventDefault()
	},
	func(e rx.Event) { func() { e.PreventDefault() }() },                       // want "a nested function literal may run at any time"
	func(e rx.Event) { feed.Each("q", func(r string) { e.PreventDefault() }) }, // want "a nested function literal may run at any time"
	func(e rx.Event) { // want "the loop around it waits"
		for _, s := range []string{"a", "b"} {
			e.PreventDefault()
			feed.Each(s, func(r string) {})
		}
	},
	func(e rx.Event) { // want "the loop around it waits"
		for i := 0; i < 2; e.PreventDefault() {
			double.Call(i)
		}
	},
}

// Package rejected holds function literals the translator must reject. Each
// literal starts on a line whose `want` comment gives part of the expected
// error message.
package rejected

import (
	"strings"

	"github.com/yspoof/templstack/internal/transpile/testdata/procpkg"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var (
	items  []string
	table  map[string]int
	point  struct{ x int }
	ptr    **int
	value  any
	ch     chan int
	small  int32
	single float32
	id     uint64
	id64   int64
	n      int
	f      float64
	s      string
	count  rx.Signal[int]
	list   rx.Signal[[]int]
	helper = func() int { return 1 }
	event  rx.Event
	double ui.Proc1[int, int]
	box    rx.ElementRef
	search ui.Shard1[rx.Signal[string]]
	signup ui.Form[struct{ Email string }]
)

// Types lists values whose type has no JavaScript form.
var Types = []any{
	func() int { return len(table) },                 // want "len of map[string]int"
	func(m map[string]int) {},                        // want "parameter of type map[string]int"
	func(a [3]int) {},                                // want "parameter of type [3]int"
	func() int { return table["a"] },                 // want "indexing a map[string]int"
	func() int { return point.x },                    // want "reading a field of struct{x int} with the unexported field x of struct{x int}"
	func(p struct{ x int }) {},                       // want "parameter of type struct{x int} with the unexported field x"
	func() int { return **ptr },                      // want "pointer dereference"
	func() any { return value },                      // want "result of type any"
	func() int { return value.(int) },                // want "type assertion"
	func() { ch <- 1 },                               // want "send statement"
	func() int { return <-ch },                       // want "operator <-"
	func(a, b int32) {},                              // want "parameter of type int32"
	func(u uint) {},                                  // want "parameter of type uint"
	func() bool { return small == 0 },                // want "capturing small of type int32"
	func() bool { return single > 0 },                // want "capturing single of type float32 is not supported in a reactive expression; use float64"
	func(u uint64) {},                                // want "parameter of type uint64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	func(i int64) {},                                 // want "parameter of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	func() bool { return id == 0 },                   // want "capturing id of type uint64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	func() bool { return id64 == 0 },                 // want "capturing id64 of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	func() bool { return list.Get() == nil },         // want "nil"
	func(a, b rx.Signal[int]) bool { return a == b }, // want "operator == on rx.Signal[int]"
	func() { var p **int; _ = p },                    // want "var of type **int"
	func() { _ = float32(1) },                        // want "a constant of type float32 is not supported in a reactive expression; use float64"
	func() [1]int { return [1]int{1} },               // want "result of type [1]int"
	func(g func()) bool { return g == nil },          // want "nil"
	// Nine levels of slices and structs, an empty struct the ninth: the
	// value codec allows eight (render.Descriptor).
	func(v [][][][][][][][]struct{}) {}, // want "parameter of type [][][][][][][][]struct{}"
}

// Operators lists bit operators on values that are not constant.
var Operators = []any{
	func(a, b int) int { return a & b },  // want "operator & on int"
	func(a, b int) int { return a | b },  // want "operator | on int"
	func(a, b int) int { return a ^ b },  // want "operator ^ on int"
	func(a, b int) int { return a &^ b }, // want "operator &^ on int"
	func(a int) int { return a << 2 },    // want "operator << on int"
	func(a int) int { return a >> n },    // want "operator >> on int"
	func(a int) int { return ^a },        // want "operator ^ on int"
	func(a int) { a <<= 1 },              // want "operator <<="
	func(a int) { _ = &a },               // want "taking the address of a value"
	// Go may fuse the product of x *= y with an addition after it, also in
	// a later statement, where the server runs the literal too (a derived
	// value); a handler's runs in the browser only (api: handlerTimes).
	func(a, b, c float64) float64 { x := a; x *= b; return x + c },              // want "x *= on float64 is not supported in a reactive expression: Go may fuse the product with an addition after it; write x = x * b"
	func(u struct{ X float64 }, k float64) float64 { u.X *= k + 1; return u.X }, // want "u.X *= on float64 is not supported in a reactive expression: Go may fuse the product with an addition after it; write u.X = u.X * (k + 1)"
}

// Conversions lists conversions outside float64(int) and same-representation.
var Conversions = []any{
	func() int { return int(f) },         // want "conversion from float64 to int"
	func() string { return string(n) },   // want "conversion from int to string"
	func() float32 { return float32(f) }, // want "result of type float32"
}

// Strings lists string operations outside the vocabulary.
var Strings = []any{
	func() bool { return s[0] == 'a' }, // want "indexing a string is not supported in a reactive expression: Go reads a byte"
	func() string { return s[1:] },     // want "slicing a string is not supported in a reactive expression: Go cuts bytes, and a cut inside a character makes a text the browser cannot hold; take it apart with strings.Split"
	func() string { return "\xff" },    // want "a string constant that is not valid UTF-8"
}

// Statements lists statements outside the vocabulary.
var Statements = []any{
	func(v int) int { // want "fallthrough is not supported in a reactive expression; repeat the statements or use one case with several values"
		switch v {
		case 1:
			fallthrough
		case 2:
			return 1
		}
		return 0
	},
	func(v any) { // want "type switch statement is not supported in a reactive expression; switch on a value instead, or use if statements"
		switch v.(type) {
		}
	},
	func() int { // want "operator == on rx.Signal[int]"
		switch count {
		case count:
			return 1
		}
		return 0
	},
	func() int { // want "reading a next to a call that may change it"
		a := 1
		f := func() int { a = 10; return 0 }
		switch 1 {
		case a + f():
			return 1
		}
		return 0
	},
	func() { // want "label"
	outer:
		for {
			switch {
			case true:
				break outer
			}
		}
	},
	func() { // want "capturing id64 of type int64"
		for range id64 {
		}
	},
	func() { defer count.Set(1) }, // want "defer statement"
	func() { go count.Set(1) },    // want "go statement"
	func() { select {} },          // want "select statement"
	func() { // want "label"
	outer:
		for {
			break outer
		}
	},
	func() { // want "goto statement"
		goto end
	end:
	},
	func() { type T int },                                           // want "type declaration"
	func() { var g func(); _ = g },                                  // want "var of function type without a value"
	func() { var sig rx.Signal[int]; sig.Set(1) },                   // want "var of signal type without a value"
	func() (int, int) { return 1, 2 },                               // want "function with multiple results"
	func() (r int) { return },                                       // want "named result"
	func(xs ...int) {},                                              // want "variadic function literal"
	func() { a, b := table["x"]; _, _ = a, b },                      // want "assigning several values from one call is not supported in a reactive expression: every function the browser calls has one result; return a struct"
	func() { var a, b = 1, 2; _, _ = a, b },                         // want "multiple assignment"
	func() { u := User{}; v := 1; u.Name, v = "x", 2; _, _ = u, v }, // want "assigning to u.Name among several values is not supported in a reactive expression; assign it in its own statement"
	func() { a, b := 1, 2; n, b = a, b },                            // want "assigning to captured variable n"
}

// Calls lists calls of functions and methods outside the vocabulary.
var Calls = []any{
	func() string { return strings.ToTitle(s) },      // want "calling strings.ToTitle"
	func() int { return strings.NewReader(s).Len() }, // want "calling strings.NewReader(s).Len"
	func() bool { return min(single, 1) > 0 },        // want "calling min on float32"
	func() { println(n) },                            // want "calling println"
	func() func() int { return count.Get },           // want "selector count.Get"
	func() int { return helper() },                   // want "capturing helper of type func() int"
}

// Captures lists writes to variables declared outside the expression.
var Captures = []any{
	func() { n = 1 },          // want "assigning to captured variable n"
	func() { n++ },            // want "assigning to captured variable n"
	func() { s += "a" },       // want "assigning to captured variable s"
	func() { items[0] = "a" }, // want "assigning to items[0]"
	func() { point.x = 1 },    // want "assigning to captured variable point"
}

// Order lists reads next to a call that may change the variable read. Go
// leaves the order of the two unspecified.
var Order = []any{
	func() int { // want "reading a next to a call that may change it"
		a := 1
		f := func() int { a = 10; return 0 }
		return a + f()
	},
	func(c bool) int { // want "reading a next to a call that may change it"
		a := 1
		f := func() int { a = 10; return 0 }
		return rx.If(c, a, f())
	},
	func() int { // want "reading a next to a call that may change it"
		a := 1
		f := func() int { a = 10; return 0 }
		a += f()
		return a
	},
	func() int { // want "reading a next to a call that may change it"
		a := 1
		f := func() int { a = 10; return 0 }
		g := func(x, y int) int { return x + y }
		return g(a, f())
	},
	func(a, b rx.Signal[int]) { // want "reading s next to a call that may change it"
		s := a
		g := func() int { s = b; return 7 }
		s.Set(g())
	},
}

// Recursion lists assignments to function variables, the only way to make a
// function call itself.
var Recursion = []any{
	func() int { // want "assigning to function variable f"
		f := func(k int) int { return 0 }
		f = func(k int) int {
			if k <= 0 {
				return 0
			}
			return 1 + f(k-1)
		}
		return f(3)
	},
	func(g func()) { g = func() {} }, // want "assigning to function variable g"
}

// Division lists an integer division beside a call that Go may run before
// the division panics.
var Division = []any{
	func(count rx.Signal[int], d int) int { // want "integer division beside a call, && or || that Go runs first"
		bump := func() int { count.Set(1); return 0 }
		return 10/d + bump()
	},
	func(count rx.Signal[int], d int) int { // want "integer division beside a call, && or || that Go runs first"
		bump := func() int { count.Set(1); return 0 }
		return rx.If(d != 0, 10/d, bump())
	},
	func(count rx.Signal[int], d int) { // want "integer division beside a call, && or || that Go runs first"
		bump := func() int { count.Set(1); return 0 }
		count.Set(10/d + bump())
	},
	func(count rx.Signal[int], d int) int { // want "integer division beside a call, && or || that Go runs first"
		bump := func() int { count.Set(1); return 0 }
		g := func(x, y int) int { return x + y }
		return g(10/d, bump())
	},
}

// Nesting lists nested literals that take or return a function, which could
// compose themselves to double the call depth.
var Nesting = []any{
	func() int { // want "function-typed parameter of a nested function literal"
		apply := func(f func(int) int, x int) int { return f(x) }
		return apply(func(x int) int { return x }, 1)
	},
	func() int { // want "function-typed result of a nested function literal"
		maker := func() func() int { return func() int { return 1 } }
		return maker()()
	},
}

// Events lists every use of rx.Event outside one parameter of the whole
// expression and calls of its three methods.
var Events = []any{
	func() { // want "Event parameter of a nested function literal"
		h := func(e rx.Event) {}
		_ = h
	},
	func(a, b rx.Event) {},                                  // want "a second Event parameter"
	func() string { return event.Value() },                  // want "capturing event of type rx.Event"
	func(e rx.Event) { var x rx.Event; _ = x },              // want "var of type rx.Event"
	func(e rx.Event) { x := e; _ = x },                      // want "using the event e except to call its methods"
	func(e rx.Event) bool { return e == e },                 // want "using the event e except to call its methods"
	func(e rx.Event) { func(v rx.Event) {}(e) },             // want "using the event e except to call its methods"
	func(e rx.Event) func() string { return e.Value },       // want "selector e.Value"
	func(e rx.Event) rx.Event { return e },                  // want "result of type rx.Event"
	func(e rx.Event) bool { return rx.If(true, e, e) == e }, // want "calling rx.If"
}

// Shards lists shard uses other than reading Pending or Failed and calling
// Refresh in a handler.
var Shards = []any{
	func() { box.ShowPopoverAt(rx.ElementByID("")) },                 // want "rx.ElementByID(\"\"): an id has at least one character and no spaces"
	func() { box.ShowPopoverAt(rx.ElementByID(s)) },                  // want "the id of rx.ElementByID must be a constant string"
	func() { p := search; _ = p },                                    // want "using the shard search except to read Pending or Failed or to call Refresh"
	func() { _ = search },                                            // want "using the shard search except to read Pending or Failed or to call Refresh"
	func() func() bool { return search.Pending },                     // want "selector search.Pending"
	func() func() { return search.Refresh },                          // want "selector search.Refresh"
	func() bool { search.Refresh(); return true }(),                  // want "refreshing a shard outside a handler"
	rx.If(func() bool { search.Refresh(); return true }(), "a", "b"), // want "refreshing a shard outside a handler"
}

// Forms lists form uses other than Error, Pending and Failed.
var Forms = []any{
	func() { _ = signup.Attrs() },                                   // want "signup.Attrs, which runs on the server only,"
	func() { f := signup; _ = f },                                   // want "using the form signup except to read Error, Pending, Failed, Progress, Sent or Total or to call Reset or Cancel"
	func() func() bool { return signup.Pending },                    // want "selector signup.Pending"
	func(v int) { signup.Reset() },                                  // want "signup.Reset: Reset belongs in a handler"
	func() int { signup.Reset(); return 1 },                         // want "Reset belongs in a handler"
	signup.Error(func() string { signup.Reset(); return "" }()),     // want "Reset belongs in a handler"
	func(v int) { signup.Cancel() },                                 // want "signup.Cancel: Cancel belongs in a handler"
	rx.If(func() bool { signup.Cancel(); return true }(), "a", "b"), // want "Cancel belongs in a handler"
	func() func() float64 { return signup.Progress },                // want "selector signup.Progress"
}

// Procs lists procedure uses other than Call in the body of the whole
// expression's function literal.
var Procs = []any{
	double.Call(n),                      // want "calling a procedure outside a handler"
	rx.If(double.Call(n) > 0, "a", "b"), // want "calling a procedure outside a handler"
	func() int { return func() int { return double.Call(1) }() }, // want "calling a procedure in a nested function literal"
	func() { // want "calling a procedure in a nested function literal"
		later := func() { count.Set(double.Call(1)) }
		later()
	},
	func() { p := double; _ = p },                   // want "using the procedure double except to call Call"
	func() bool { return double == double },         // want "using the procedure double except to call Call"
	func() bool { return procpkg.Double == double }, // want "using the procedure procpkg.Double except to call Call"
	func() { var p = double; _ = p },                // want "var of type ui.Proc1[int, int]"
	func(p ui.Proc0[int]) {},                        // want "parameter of type ui.Proc0[int]"
	func() func(int) int { return double.Call },     // want "selector double.Call"
	func() { // want "creating a procedure"
		p := ui.NewProc0("local", func(cx *ui.Cx) int { return 1 })
		_ = p
	},
	func(d int) int { return 10/d + double.Call(d) }, // want "integer division beside a call, && or || that Go runs first"
	func() int { // want "reading a next to a call that may change it"
		a := 1
		f := func() { a = 2 }
		f()
		return a + double.Call(1)
	},
}

// Sets lists writes of a signal in a reactive value: the server computes
// the value once, and the browser again whenever a signal it read changes,
// so a value that writes state shows another text there.
var Sets = []any{
	rx.Format(func() int { count.Set(count.Get() + 1); return count.Get() }()), // want "setting a signal outside a handler"
	rx.If(func() bool { count.Set(1); return true }(), "a", "b"),               // want "setting a signal outside a handler"
}

// Navs lists navigation calls outside a handler and constant destinations
// the destination rule refuses.
var Navs = []any{
	func() bool { ui.Go("/a"); return true }(),                // want "navigating outside a handler"
	rx.If(func() bool { ui.Back(); return true }(), "a", "b"), // want "navigating outside a handler"
	func() string { ui.Replace("/a"); return "x" }() + s,      // want "navigating outside a handler"
	func() bool { ui.RefreshPage(); return true }(),           // want "navigating outside a handler"
	func() { ui.Go("//evil.example") },                        // want "ui.Go to \"//evil.example\""
	func() { ui.BackOr("//evil.example") },                    // want "ui.BackOr to \"//evil.example\""
	func() int { ui.BackOr("/a"); return 1 }(),                // want "navigating outside a handler"
	func() { ui.Replace("javascript:alert(1)") },              // want "ui.Replace to \"javascript:alert(1)\""
	func() { ui.Go("/a b") },                                  // want "\"/a b\""
	func() { ui.Go("login") },                                 // want "\"login\""
	func() { ui.Go("https://user@pay.example/") },             // want "\"https://user@pay.example/\""
}

// Refs lists uses of an element reference other than a method call in a
// handler or an effect function.
var Refs = []any{
	func() bool { box.Focus(); return true }(),                          // want "acting on an element outside a handler"
	func() { other := box; other.Focus() },                              // want "using the element reference box"
	func() { box.Attr() },                                               // want "calling Attr of an element reference"
	func() bool { return box == box },                                   // want "using the element reference box"
	func() { box.ScrollIntoView(centre) },                               // want "the options of ScrollIntoView are written in the call"
	func() { box.ScrollIntoView(rx.AlignStart, rx.AlignEnd) },           // want "ScrollIntoView takes one alignment, not AlignStart and AlignEnd"
	func() { box.ScrollIntoView(rx.Smooth, rx.Smooth) },                 // want "ScrollIntoView takes Smooth once"
	func() { box.ScrollIntoView(scrollOptions...) },                     // want "the options of ScrollIntoView are written in the call"
	func() { rx.ElementByID("list").ScrollIntoView(rx.ScrollOption{}) }, // want "the options of ScrollIntoView are written in the call"
	func() { box.ScrollToChild(1, centre) },                             // want "the options of ScrollToChild are written in the call: one of AlignNearest, AlignCenter, AlignStart and AlignEnd, and Smooth, as r.ScrollToChild(i, AlignCenter, Smooth)"
	func() { box.ScrollToChild(1, rx.AlignEnd, rx.AlignCenter) },        // want "ScrollToChild takes one alignment, not AlignEnd and AlignCenter"
	func() { box.ScrollToChild(1, scrollOptions...) },                   // want "the options of ScrollToChild are written in the call"
	func() { box.FocusFirst(s) },                                        // want "the selector of FocusFirst is a constant string that is not empty, as r.FocusFirst(\"[role=menuitem]\")"
	func() { box.FocusLast("") },                                        // want "the selector of FocusLast is a constant string that is not empty, as r.FocusLast(\"[role=menuitem]\")"
	func() { rx.ElementByID("menu").FocusFirst(s) },                     // want "the selector of FocusFirst is a constant string that is not empty"
}

// centre and scrollOptions hold options of ScrollIntoView, which are
// written in the call.
var (
	centre        = rx.AlignCenter
	scrollOptions = []rx.ScrollOption{rx.Smooth}
)

// ElementsByID lists uses of rx.ElementByID other than a method call with a
// constant id in a handler or an effect function.
var ElementsByID = []any{
	func() { rx.ElementByID(s).Focus() },                                // want "the id of rx.ElementByID must be a constant string, as rx.ElementByID(\"loadButton\")"
	func() { rx.ElementByID("").Focus() },                               // want "rx.ElementByID(\"\"): an id has at least one character and no spaces"
	func() { rx.ElementByID("load button").Blur() },                     // want "rx.ElementByID(\"load button\"): an id has"
	func() { b := rx.ElementByID("loadButton"); b.Focus() },             // want "using rx.ElementByID except to call a method of its result, as rx.ElementByID(\"loadButton\").Focus()"
	func() { rx.ElementByID("loadButton").Attr() },                      // want "an element found by its id has no Attr; write id=\"loadButton\" on the element"
	func() bool { rx.ElementByID("loadButton").Focus(); return true }(), // want "acting on an element outside a handler"
	func() { _ = focusOpener() },                                        // want "acting on an element outside a handler"
}

// focusOpener is a package function: pure, so it cannot act on the page.
func focusOpener() bool { rx.ElementByID("loadButton").Focus(); return true }

// Optimistic lists SetOptimistic outside the root literal of a handler, a
// trigger or an Effect function.
var Optimistic = []any{
	func() int { count.SetOptimistic(1); return 1 }(), // want "setting an optimistic value outside a handler"
	func() { // want "setting an optimistic value outside a handler"
		later := func() { count.SetOptimistic(1) }
		later()
	},
	func() int { count.SetOptimistic(1); return 1 }, // want "setting an optimistic value outside a handler"
	func() func(int) { return count.SetOptimistic }, // want "selector count.SetOptimistic"
}

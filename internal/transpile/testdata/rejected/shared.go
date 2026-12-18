package rejected

import (
	"strings"

	"github.com/yspoof/templstack/rx"
)

// Each function below stands for a template component. A `// handler want`
// comment gives the name on its line to Handler, as on.Click(name) does;
// a `// want` comment gives the element to Expr.

var sharedPkg = func() { count.Set(1) }

func makeChooser(s rx.Signal[int]) func() { return func() { s.Set(1) } }

// sharedNotLiteral: a parameter, a call result, a package variable and two
// names in one declaration.
func sharedNotLiteral(fn func()) []any {
	made := makeChooser(count)
	one, two := func() { count.Set(1) }, func() { count.Set(2) }
	return []any{
		fn,                      // handler want "capturing fn of type func() is not supported in a reactive expression; a handler shares only a function variable set once to a function literal of its component"
		func() { fn() },         // want "capturing fn of type func() is not supported in a reactive expression; a handler shares only a function variable set once to a function literal of its component"
		made,                    // handler want "capturing made of type func() is not supported in a reactive expression; a handler shares only"
		sharedPkg,               // handler want "capturing sharedPkg of type func() is not supported in a reactive expression; a handler shares only"
		func() { one(); two() }, // want "capturing one of type func() is not supported in a reactive expression; a handler shares only"
	}
}

func sharedAssigned() []any {
	choose := func() { count.Set(1) }
	choose = func() { count.Set(2) }
	return []any{choose} // handler want "sharing function variable choose, which is assigned again, is not supported in a reactive expression"
}

func sharedAssignedTwo() []any {
	choose := func() { count.Set(1) }
	x := 0
	choose, x = func() { count.Set(2) }, 1
	_ = x
	return []any{func() { choose() }} // want "sharing function variable choose, which is assigned again, is not supported"
}

func sharedRedeclared() []any {
	choose := func() { count.Set(1) }
	choose, n := func() {}, 1
	_ = n
	return []any{choose} // handler want "sharing function variable choose, which is assigned again, is not supported"
}

func sharedRange(fns []func()) []any {
	choose := func() { count.Set(1) }
	for _, choose = range fns {
	}
	return []any{choose} // handler want "sharing function variable choose, which is assigned again, is not supported"
}

func sharedClosure() []any {
	choose := func() { count.Set(1) }
	other := func() { count.Set(2) }
	swap := func() { choose = other }
	_ = swap
	return []any{choose} // handler want "sharing function variable choose, which is assigned again, is not supported"
}

func sharedAddress() []any {
	choose := func() { count.Set(1) }
	p := &choose
	_ = p
	return []any{choose} // handler want "sharing function variable choose, whose address is taken, is not supported"
}

// sharedRules: the rules of a handler's own body, inside a shared body.
func sharedRules(name rx.Signal[string]) []any {
	bad := func() int {
		a := 1
		f := func() int { a = 2; return 1 }
		return a + f()
	}
	bump := func(s rx.Signal[int]) { s.Set(s.Get() + 1) }
	apply := func(f func()) { f() }
	two := func() (int, int) { return 1, 2 }
	submit := func(e rx.Event) { count.Set(len(e.Value())) }
	add := func(n int) int { return n + 1 }
	label := func() string { return name.Get() }
	return []any{
		func() { count.Set(bad()) },              // want "in function bad: reading a next to a call that may change it"
		func() { bump(count) },                   // want "parameter s of bump of type rx.Signal[int] is not supported"
		func() { apply(func() {}) },              // want "parameter f of apply of type func() is not supported"
		func() { two() },                         // want "calling two, which returns more than one result, is not supported"
		func(e rx.Event) { submit(e) },           // want "calling submit, which takes an Event: give it to the handler as on.KeyDown(submit), or pass it what it reads, as e.Value()"
		func(d int) { count.Set(10/d + add(1)) }, // want "integer division beside a call, && or || that Go runs first"
		label,                                    // want "label is a shared handler function: only handlers may use it; a reactive value may call a package function instead"
		label(),                                  // want "label is a shared handler function: only handlers may use it"
		func() string { return label() },         // want "label is a shared handler function: only handlers may use it"
		func() { f := label; _ = f },             // want "using shared function label except to call it"
	}
}

// sharedWaits: waiting and optimistic values across calls.
func sharedWaits() []any {
	save := func() { count.Set(double.Call(1)) }
	outer := func() { save() }
	hold := func() { count.SetOptimistic(1) }
	return []any{
		func(e rx.Event) { save(); e.PreventDefault() },  // want "e.PreventDefault() would run after the event was handled: save, called before it, waits for a procedure call, a stream, ui.CopyText or a resource read; call it first"
		func(e rx.Event) { outer(); e.PreventDefault() }, // want "outer, called before it, waits for a procedure call, a stream, ui.CopyText or a resource read"
		func(e rx.Event) { // want "e.PreventDefault() would run after the event was handled: save, called in the loop around it, waits for a procedure call, a stream, ui.CopyText or a resource read; call it before the loop"
			for i := 0; i < 2; i++ {
				e.PreventDefault()
				save()
			}
		},
		func() { later := func() { save() }; later() },       // want "calling save, which waits for a procedure call, a stream, ui.CopyText or a resource read, in a nested function literal is not supported"
		func() { later := func() { hold() }; later() },       // want "calling hold, which sets an optimistic value, in a nested function literal is not supported"
		func() { feed.Each("q", func(r string) { hold() }) }, // want "calling hold, which sets an optimistic value, in a nested function literal is not supported"
	}
}

// sharedShadowed: a capture of the shared function names another variable
// at the handler.
func sharedShadowed(rows []sharedRow) []any {
	chosen := count
	choose := func() { chosen.Set(1) }
	if len(rows) > 0 {
		chosen := 1
		_ = chosen
		return []any{func() { choose() }} // want "in function choose: chosen names another variable at this handler; rename one of them"
	}
	for _, row := range rows {
		mark := func() { count.Set(row.ID) }
		{
			row := 1
			_ = row
			return []any{mark} // handler want "in function mark: row names another variable at this handler; rename one of them"
		}
	}
	return nil
}

// sharedRow is a row that cannot be captured whole.
type sharedRow struct {
	ID  int
	Hit rx.Signal[int]
}

// sharedErrors holds the errors whose positions TestSharedErrors checks.
func sharedErrors(text rx.Signal[string], fn func() int) map[string]any {
	upper := func() { text.Set(strings.ToTitle("a")) }
	clearText := func() { text.Set(strings.ToTitle("b")) }
	choose := func() { count.Set(1); clearText() }
	viaPkg := func() { count.Set(readRate()) }
	return map[string]any{
		"call":   func() { upper() },
		"byName": upper,
		"chain":  func() { choose() },
		"pkg":    func() { viaPkg() },
		"twiceA": func() { upper() },
		"twiceB": func(e rx.Event) { upper() },
		// A value's function: no hint about handlers.
		"valueRoot": func() int { return fn() },
	}
}

// Act is a named function type whose pointer method changes a variable
// without = or &.
type Act func()

func (a *Act) Swap(f func()) { *a = f }

func sharedVariadic() []any {
	add := func(ns ...int) { count.Set(len(ns)) }
	return []any{
		func() { add(1, 2) }, // want "calling variadic function add is not supported"
		add,                  // handler want "calling variadic function add is not supported"
	}
}

func sharedNamedType() []any {
	var act Act = func() { count.Set(1) }
	act.Swap(func() { count.Set(2) })
	return []any{
		func() { act() }, // want "sharing function variable act of the named type rejected.Act is not supported in a reactive expression; declare it with := and a function literal"
		act,              // handler want "sharing function variable act of the named type rejected.Act"
	}
}

func sharedRecursive() []any {
	var again func()
	again = func() { again() }
	var ping func()
	pong := func() { ping() }
	ping = func() { pong() }
	return []any{
		func() { again() }, // want "recursive function variable again, which calls itself directly or through another function, is not supported"
		func() { pong() },  // want "recursive function variable pong, which calls itself directly or through another function, is not supported"
		noop,               // handler want "using function noop except to call it"
	}
}

# Effects

`Effect` calls a function in the browser when a value changes. This page covers
when it runs, what it does in the rows of a block's `for`, the order within one
update and what the generator refuses. Signals, `State` and derived values are
in [reactivity](reactivity.md).

```templ
@Effect(qty.Get(), func(q int) { changes.Set(changes.Get() + 1) })
```

`@Effect(value, apply)` calls `apply` in the browser each time `value`
changes. Only `value` is tracked: a signal read inside `apply` does not make
the effect run again. `apply` does not run when the page starts, because the
server rendered the page from the same state, and never on the server. Changes
made together lead to one call with the latest value, and a value equal to the
last one calls nothing. `apply` may set signals and call procedures; while a
call waits for the server the same effect is not called again, and changes
meanwhile collapse into one more call afterwards. An effect renders nothing.

An effect runs only when its value changes. A slider that follows a stream
and lets the visitor seek: the thumb follows `pos`, which a stream sets,
unless the visitor holds it; on release the handler asks to seek, then puts
the thumb where the stream is, whatever the answer. A refused seek leaves
`pos` unchanged, so the effect would not move the thumb back, and a value
that came while the thumb was held was skipped: the last statement covers
both.

```templ
{{ pos := State(ctx, 0) }}   // set by a stream: position.Each(func(p int) { pos.Set(p) })
{{ thumb := State(ctx, 0) }}
{{ held := State(ctx, false) }}
@Effect(pos.Get(), func(p int) {
	if !held.Get() {
		thumb.Set(p)
	}
})
<input type="range" min="0" max="300" { Bind(thumb)... }
	{ on.PointerDown(func() { held.Set(true) })... }
	{ on.Change(func() { seek.Call(thumb.Get()); held.Set(false); thumb.Set(pos.Get()) })... }/>
```

Because `apply` does not run at start, a dialog that an effect opens when a
flag is set (`docs/refs.md`) stays closed when the page renders with the
flag already set: open it then with `on.Mount` on the dialog,
`on.Mount(func() { if open.Get() { dialog.ShowModal() } })`.

An effect that a render makes (a page, a shard's answer) starts from the value
that render shows and runs on later changes in the browser. It does not run
because a shard rendered again with another value. To act when the server
renders a state, put `on.Mount` on an element that exists only in that state.

The same holds for a row of a block's `for` whose data changed: the row is bound
anew, its `State` stays, and its effect starts from the value it computes now, so
the change of the data alone does not call `apply`. A signal the effect reads
that changed in the same update still calls it, once, with the new row's data.
A value that must follow the row's data is therefore not a `State` that an
effect sets: write the expression where the row shows it, with a handler that
writes the source:

```templ
<input type="radio" name={ p.ID } value="a" checked?={ choiceOf(p, picks.Get()) == "a" }
	{ on.Change(func() { picks.Set(withChoice(picks.Get(), p.ID, "a")) })... }/>
```

Do not declare that value with `Derived` in the row: each render of the block
makes a new one, so the row counts as changed and is bound anew at every
render, which restarts its `on.Interval` and `on.Visible`.

Inside a keyed row an effect is found by where the template calls it, not by
its place in the document: a text or an element that comes or goes before it
changes nothing, and two branches, or two calls of one component, keep their
effects apart. One that was not in the row's last render starts anew.

Where the call owed to a row bound anew is still lost, or made by the data
alone: a row whose element is replaced instead of kept (keep the row's tag
and the type of its input the same from render to render); rows without keys
that shift; a signal set and set back in the update that changes the row's
data; a branch that the same change opens. In
`if n.Get() > 3 { @Note(n) } else { @Note(n) }` the change of `n` that flips the
branch calls nothing: the two are different calls, and the effect of the new
one starts anew. Put the `@Effect` outside the `if`. The same holds for one
keyed list written as two `for` loops in an `if` and its `else`: every row's
effects start anew when it flips. Choose the slice first and write one loop.

When a keyed row that the browser renders one by one
([structure](structure.md#rows-rendered-one-by-one)) is bound anew, an `apply`
of it that is awaiting (a procedure call, a stream, `ui.CopyText`, a resource)
runs to its end, with the data it started with, as a handler does: nothing is
called or requested again for it, a stream goes on, and its `ui.After` timers,
pending or started later, run. A call owed meanwhile waits for that end, so an
open stream holds it back until the stream ends, as in an effect outside a row.
When the row is gone (removed, or its block, shard or page part released), the
`apply` stops at that await without an error report, and its stream and timers
end.

Everywhere else in a block a render that binds the effect anew stops its
`apply` in the same way: outside rows (a panel of a `switch` that closes), and
in rows without keys or whose keys repeat, also when the row stays. So it does
in a keyed row whose element is replaced, or whose markup the parser moves (a
`<tr>` without its `<tbody>`), and for an effect of a kept row whose branch
closes. A closed panel's stream is aborted, but a procedure call it awaits
is not: the first call of the panel shown in its place waits for that answer (30
seconds at most by default, `docs/timelimits.md`).

The rows of these loops are not rendered one by one, keyed or not, so a render
of the block stops the `apply` of each, unless the loop stands inside a keyed
row that is (below):

- a row that is not one element, or one call without children of a component
  of the package whose body is one element: two elements, text beside the
  element, an `if` around it (`{{ }}` declarations before it are fine);
- a row after which templ writes a space: an inline one (`<a>`, `<span>`,
  `<button>`) when text or something inline follows the loop, a component call
  when text follows it;
- a loop in a component that the block calls, in the children it gives to a
  call, or inside another `for`;
- a `for` that does not range over a slice: over an int, with a condition, or
  with three clauses.

Inside one keyed row an `apply` may still go on for another one, or stop:

- A `for` without keys inside the keyed row: its effects are found by their
  place in the document. When the first of two inner rows is removed, its
  `apply` goes on for the one that is left, whose own stops. Key the inner
  rows, on the element that stands directly in the `for`: an inner row that
  is a call (`@Item(t)`, its key inside the component) and holds only effects
  goes by place too.
- Calls the template does not tell apart, such as those of a row whose key
  repeats in an inner `for`, are found by their place too, so a text that
  comes or goes before them stops their `apply`.
- A component value placed once (`@v`) that becomes another one of the same
  component: the `apply` of the first goes on for the second.
- The first render in the browser pairs the server's rows with the template's
  calls. Where it could not (it failed, or a signal it reads had changed
  before it), effects go by their place until the row is rendered again.

Pages generated before this version keep the old behaviour, by place, for all
their effects until `templstack generate` is run again.

Within one update (`browser/reactive.js`): all texts, attributes, toggles and
fields are current before any function runs. Functions run in document order.
What a function changes is applied before the next runs, and an effect whose
function has not run yet runs once, with the latest value. A function that keeps
changing its own watched value is slowed, not stopped: after its own changes
have caused 100 runs in a row, the effect runs at most once per second and one
console message says so, until a run makes no such change. The last value is
always handled. A change is the function's own only when a write of its function
changed the watched value (a write that leaves it unchanged never counts); an
effect that writes other state (a status text around an awaited save) is never
slowed, nor is an autosave fed by typing. While an asynchronous function is under way, changes collect into one
more call with the latest value; one under way after 30 seconds is reported
once in the console (`browser/runtime.js`).

Inside `<textarea>` and `<title>`, an effect that a component renders is left
out; the server logs it once per marker, at run time, with its reference:
`rx: inside <textarea> or <title>, effect left out; it does not update` (for a
text, `reactive text written as plain text`; `rx/ref/forms.go`).

The generator refuses (test data `testdata/errors/effect`):

```
this effect can never run: its value reads no state
the function of Effect has to be a function literal, func(v T) { ... }
an effect cannot stand inside <textarea>, whose content the browser shows as text, comments included
```

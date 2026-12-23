# Triggers

Handlers for something that is not an event of their element: it comes into
view, changes size, time passes, its page is left, it is first bound, the
runtime announces a flash or a failure. Read `docs/reactivity.md` first.

```templ
<div { on.Visible(func() { n.Set(n.Get() + 1) })... } { on.Visible(func() { n.Set(0) }, on.Once)... }></div>
<div { on.SizeChange(func(w, h int) { area.Set(w * h) })... } { on.SizeChange(func(w, _ int) { n.Set(w) }, on.Throttle(16*time.Millisecond))... }></div>
<p { on.Interval(5*time.Second, func() { n.Set(n.Get() + 1) })... }>{ n.Get() } { area.Get() }</p>
```

(`internal/templgen/testdata/golden/triggers`.) Seven functions of package
`on` run a handler for something that is not an event of the element. Spread them on an
element like handlers; each lives exactly as long as the element's part of
the page.

- `on.Visible(func() { ... })` runs each time the element enters the
  viewport, by any pixel; an element in view when the page binds it counts.
  With `on.Once` it runs the first time only. It runs a frame after the
  element appears; leaving the viewport has no form yet. A shard rendered
  again binds the elements its morph keeps anew, so a once-trigger on a kept
  element runs again after it; for once per element, use `on.Mount`. A
  block's row whose markup and captured values did not change keeps its
  triggers running, untouched (`docs/structure.md`, "Rows rendered one by
  one").
- `on.SizeChange(func(w, h int) { ... })` runs with the element's border box
  in whole CSS pixels (`offsetWidth`, `offsetHeight`): once when the page
  binds it, since the server cannot know the size, and whenever the pair
  changes. `on.Debounce` and `on.Throttle` apply. (`on.Resize` is the
  `resize` event.)
- `on.Interval(d, func() { ... })` runs every `d`, counted from the end of the
  previous run, so a handler that awaits a procedure never overlaps itself.
  Nothing runs while the page is hidden; when it shows again, a run that came
  due happens at once. The first run comes `d` after the page binds it. `d`
  is a constant whole number of milliseconds from 100ms to one hour.
  For something to happen once, a moment after a click or a change, use
  `ui.After(d, func() { ... })` in that handler or `Effect` function
  instead (`docs/browsercalls.md`): it needs no element of
  its own, runs once, and a second call from the same place restarts it.
  `on.Interval` is for what repeats while the element is there: a clock, a
  countdown, a poll.
- `on.Leave(func() { ... })` runs when the page that holds the element is
  about to be left by a navigation in place, while the page's signals and
  elements still exist, and the swap waits for it at most 2 seconds; a
  procedure call it makes outlives the page (`docs/leaving.md`, Leaving a
  page; `examples/leave`). It takes no event, and one option:
  `on.Leave(func() { ... }, on.BeforeFetch)` makes the navigation wait for
  the handler (within the same 2 seconds) before it fetches the destination,
  and not use a copy fetched ahead, for a destination whose render reads
  what the handler saves; it costs one round trip more per leave
  (`docs/leaving.md`, Leave work before the fetch). The marker reads
  `t leave/beforeFetch`.
- `on.Mount(func() { ... })` runs once for its element, in a microtask after
  the binding pass that first binds it: the element references and bindings
  of that pass exist, and focus can move
  (`<h2 tabindex="-1" { heading.Attr()... } { on.Mount(func() { heading.Focus() })... }>`).
  The runtime remembers each element (and each mount handler on it) that
  ran: an element a shard's morph keeps, bound anew, does not run it again;
  a new element does (content replaced when the update in place fails, the
  elements of a page reached in place, by a link or by back and forward).
  The mount follows the node, not the item: a row the answer adds runs it
  only when rows have a unique `data-templstack-key` (`docs/shardstate.md`);
  without keys, or with a repeated key, rows match by position, so a row
  added at the top takes the old first node and the mount runs on the last
  row, an old item. An element released or removed before the run does not
  run it; an element on or inside an element kept whole with `Keep()` is
  never bound, on any page, so never runs it (`docs/shardstate.md`, Elements that
  keep the visitor's version). A page restored from the back-forward cache
  (`pageshow` with `persisted`) is not bound again, so nothing runs. Unlike
  `on.Visible` with `on.Once`, it waits for no viewport and does not run
  again for a kept element. It never runs on the server and takes no event
  and no options; its body may set signals, call procedures and element
  reference methods, and read a stream with `Each`
  (`internal/templgen/testdata/golden/mount`).

  Do not rely on its order against `templstack:shard` or
  `templstack:navigate`: without a view transition their listeners run
  before the mounts (under the Navigation API `templstack:navigate` comes
  after them), with one the mounts run first. Under both navigation drivers
  a focus a mount moves stays: the Navigation API skips its focus reset when
  focus moved during the navigation (`browser/e2e/mountnav_e2e_test.go`). Once
  per element bounds a loop only while the morph keeps the element: a mount
  that sets an argument of its own shard, on an element each render
  replaces, renders the shard again without end.
- `on.Flash(func(f on.FlashMessage) { ... })` and
  `on.Failure(func(f on.RequestFailure) { ... })` run for each flash and
  each failed request the runtime announces while the element's part of the
  page lives (below).

The generator refuses (`testdata/errors/triggers`):

```
on.Visible is a trigger of its element, not an event of the window: spread { on.Visible(...)... } on the element
on.Visible takes the option on.Once only
on.SizeChange takes the options on.Debounce and on.Throttle only
an interval is a whole number of milliseconds from 100ms to 1h, not 10ms
the period of on.Interval has to be a constant, such as 5*time.Second
a trigger of package on can only be spread directly into an element, as <div { on.Visible(...)... }>, or passed to a component as an argument
```

and, for `on.Leave` (`testdata/errors/leavehook`,
`testdata/errors/leavebeforefetch`), each option at its place, and a
function with an event parameter as a type error:

```
on.Leave takes the option on.BeforeFetch only: it runs once when its page is left, with no event to act on
on.BeforeFetch is given twice
on.BeforeFetch is an option of on.Leave only: it makes a navigation wait for a leave handler before it fetches
cannot use (func(e Event) literal) (value of type func(e rx.Event)) as func() value in argument to on.Leave
```

and, for `on.Mount` (`testdata/errors/mount`, `testdata/errors/mountevent`),
each option at its place, `on.Window` or `on.Document` around it, and a
function with an event parameter:

```
on.Mount takes no options: it runs once when its element is first bound, with no event to act on
on.Mount is a trigger of its element, not an event of the window: spread { on.Mount(...)... } on the element
cannot use (func(e Event) literal) (value of type func(e rx.Event)) as func() value in argument to on.Mount
```

## Flash and failure handlers

```templ
<ol { on.Flash(func(f on.FlashMessage) { last.Set(f.Kind + ":" + f.Text); signUp.Reset() })... }
	{ on.Failure(func(f on.RequestFailure) { code.Set(f.Status / 100) })... }>
```

(A toast stack with no script: `examples/toasts`.) `on.Flash` runs for the
flash of an answer that does not navigate (a redirect's is rendered with
`ui.Flashed`); `on.Failure` for a failed call, shard request, stream read or
form submission. A form's well-formed 422 is not a failure, whatever its
errors are keyed by (one of the whole form, key `""`, included): the form
shows them, so a general "the save failed" message here never doubles
them; a 422 the runtime cannot read is one (`malformed response`). Fields: `docs/expressionhandlers.md`,
Handlers of a flash or a failure. A `templstack:flash` that a page script
dispatches on the document reaches no `on.Flash` handler: the runtime calls
them itself, not through the event, so a script can neither forge nor
replay a flash.

- They run after the request's bookkeeping and the document's listeners,
  once per announcement each, in registration order; one that throws stops
  no other. `Pending()` reads false; the markup updates a microtask later.
- A call whose run a render of its shard stopped (an `Effect`,
  `on.Visible`, `on.SizeChange`, `on.Interval`) still announces its flash,
  emitted events and failure; a call of a page replaced in place announces
  nothing.
- Not through the DOM: the runtime calls them, each with its own copy. Via
  the events a script cannot forge, replay, change or stop what they get.
- A function literal; it may do what a handler does, `Reset` and `Cancel`
  included; no event (`Dispatch` refused, an `Event` parameter a type
  error).
- No loops: a flash or failure of a call or stream read that such a handler
  made, also after an await, runs none of them (scripts still get it,
  `Failed()` is set); so a report or retry from it is sent once. Not
  covered: an `Effect` woken by its write, or a shard refreshed by its call
  or whose argument it writes, failing runs them again.
- Only the shown page's handlers run; a shard rendered again leaves one per
  marker; in `Keep()` nothing is bound, one kept by attributes runs once.

The generator refuses (`testdata/errors/frameworkevents`):

```
on.Flash takes no options: it runs once for each flash the runtime announces, with no event to act on
on.Failure takes no options: it runs once for each failed request the runtime announces, with no event to act on
on.Flash needs no wrapper: the runtime calls it for what it announces on the document, wherever its element stands; spread { on.Flash(...)... } on the element
on.Flash takes a function literal, as on.Flash(func(f on.FlashMessage) { ... })
rx.Dispatch needs the event of an element; on.Flash and on.Failure have none
```

`on.Event` with a `templstack:` name gets a warning: off `on.Document` it
never arrives, a flash's or error's detail never reaches a handler, an
unknown name is listed against the five events. Scripts: `examples/runtime_events`.

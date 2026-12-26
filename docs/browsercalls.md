# Browser calls

Package `ui` has calls that use an ability of the browser, so that a handler
needs no script. Each stands in a handler, a trigger or the function of an
`Effect`, nowhere else: in a reactive value it is refused with `calling
ui.CopyText outside a handler`, and in a package function, which is pure,
with `calling ui.CopyText in a package function`. On the server each panics,
as `ui.Go` does.

The basics of handlers are in `docs/expressionhandlers.md` ("Events") and `docs/expressions.md` ("Procedure
calls"); the server side of a service worker in `docs/serviceworker.md`.

## Copying text

`ui.CopyText(text)` writes `text` to the clipboard and returns whether the
browser did. The handler waits for it, as for a procedure call: it becomes
`async`, the call stands only in the handler's own body (`calling
ui.CopyText in a nested function literal`), and it counts as a wait for
`e.PreventDefault()`, for shared functions and for the order of evaluation.
It is a statement or a value:

```templ
<button { on.Click(func() { if ui.CopyText(code.Get()) { copied.Set(true) } else { failed.Set(true) } })... }>Copy</button>
```

```js
(code, copied, failed) => async (e$, run$) => { if ((await $.copyText(run$, code.get()))) { copied.set(true); } else { failed.set(true); } }
```

It is false when the page has no clipboard, as a page that is not a secure
context (plain HTTP to a host other than `localhost`), and when the browser
refuses the write. The run (`run$`) stops the handler at the wait when its
page was left meanwhile, as a procedure call does (an `Effect` function's
when its part of the page was released). Browsers want the click's activation for it, which a wait
for the server can outlast: call it before any procedure call of the handler.

`ui.CopyTextOf(ref)` copies what an element shows, so the handler does not
hold the text a second time: the browser reads the ref's element when the
call runs, the `value` of an input or a textarea, else its text without the
white space around it (nothing inside is collapsed). It stands, waits and
answers as `ui.CopyText`; false also when the element is not in the page:

```templ
<code { link.Attr()... }>{ inviteURL }</code>
<button { on.Click(func() { copied.Set(ui.CopyTextOf(link)) })... }>Copy</button>
```

## Waiting a moment

`ui.After(d, func() { ... })` runs the function once, `d` from now. A check
that a copy button shows goes away after 2.5 seconds (`examples/copy`):

```templ
<button { on.Click(func() { copied.Set(true); ui.After(2500*time.Millisecond, func() { copied.Set(false) }) })... }>
```

```js
(copied) => (e$, run$) => { copied.set(true); $.after(run$, 1, 2500, () => { copied.set(false); }); }
```

`d` is a constant whole number of milliseconds from 100ms to one hour, the
bounds of `on.Interval`: `the delay of ui.After has to be a constant, such as
2*time.Second`, `the delay of ui.After is a whole number of milliseconds from
100ms to 1h, not 10ms`. The function is a literal written in the call (`ui.After
takes a function literal, as ui.After(2*time.Second, func() { ... })`), with
the limits of a nested function literal: it sets signals, acts on element
references, calls `ui.After` again, but calls no procedure and no
`ui.CopyText`. The call itself may stand in a nested literal of the handler.

A timer started by an event handler, `on.Mount`, `on.Flash` or `on.Failure`
belongs to the page: a shard rendered again does not cancel it, leaving the
page does. One started by an `Effect` function or by `on.Visible`,
`on.SizeChange` or `on.Interval`, which the new content runs again, goes
with its part of the page, and the state it was to set stays as it is. In a
keyed row that the browser renders one by one, an `Effect`'s timers go on when
the row is bound anew and stays ([reactivity](reactivity.md), which lists the
loops without such rows). A
second call from the same call site of the same binding, made while the
first is pending, replaces it, so a second click restarts the delay, also
after a render of its shard that kept the button: a handler's timers are
kept per element. A button the render replaced is a new one, and the old
one's timer still runs. Another `ui.After` of the handler, or the same
handler on another element (the buttons of a loop), keeps its own. A call in
a loop is one call site: each pass replaces the one before. A timer of
another call site is never cancelled. In JavaScript the run (`run$`) carries the binding's timers and `1` is the call
site's number. For something that repeats, use `on.Interval`
(`docs/triggers.md`).

## One timer for several handlers

`ui.After` keeps one timer per binding, also when several handlers share one
function (`docs/handlers.md`, "Shared handler functions"): the function
given to `on.Wheel`, `on.TouchMove` and `on.KeyDown` holds three timers,
and the first to end clears the state while another kind of scroll goes on.
`ui.AfterKeyed(key, d, func() { ... })` keeps one timer per key instead:
any call with the key replaces the pending one, from any handler, element
or call site of the page:

```templ
{{ hold := func() { held.Set(true); ui.AfterKeyed("hold", 3*time.Second, func() { held.Set(false) }) } }}
<div { on.Wheel(hold)... } { on.TouchMove(hold)... } { on.KeyDown(hold)... }>
```

```js
(held) => (e$, run$) => { held.set(true); $.afterKeyed(run$, "hold", 3000, () => { held.set(false); }); }
```

`held` turns false 3 seconds after the last wheel, touch or key event. The
key is a constant string that is not empty (`the key of ui.AfterKeyed is a
constant string that is not empty, as ui.AfterKeyed("hold", 3*time.Second,
func() { ... })`); the delay and the function follow `ui.After`'s rules, with
its messages naming `ui.AfterKeyed`. The last call's function is the one that
runs. Keys belong to the owner of the timers, with `ui.After`'s lifetimes:
the page for event handlers, `on.Mount`, `on.Flash` and `on.Failure`, so
every handler of the page shares a key, and leaving the page cancels it;
the part of the page for an `Effect` and for `on.Visible`, `on.SizeChange`
and `on.Interval`, which share a key among the calls of that part only and
lose it when the part is released (an `Effect`'s keys stay with a keyed row
that the browser renders one by one when that row is bound anew).

## Vibrating

`ui.Vibrate(d...)` vibrates the device: a vibration, a pause, a vibration
and so on, as `navigator.vibrate` takes it, also in the handler of
`on.Flash`, so a failed save can buzz:

```templ
<button { on.Click(func() { ui.Vibrate(20 * time.Millisecond) })... }>Tap</button>
<p { on.Flash(func(f on.FlashMessage) { ui.Vibrate(100*time.Millisecond, 50*time.Millisecond, 100*time.Millisecond) })... }></p>
```

The durations become `$.vibrate([100, 50, 100])`. They are from 1 to 16
constants written as arguments, each a whole number of milliseconds from 0 to
10s: `ui.Vibrate takes from 1 to 16 durations, written as arguments, as
ui.Vibrate(20*time.Millisecond)`, `a duration of ui.Vibrate has to be a
constant, such as 20*time.Millisecond`, `a duration of ui.Vibrate is a whole
number of milliseconds from 0 to 10s, not 11s`. Where the browser cannot
vibrate (most desktops, iOS), or refuses before the visitor touched the
page, nothing happens.

## Leaving fullscreen

`ui.ExitFullscreen()` leaves fullscreen, which an element entered through
its reference's `RequestFullscreen()` (`docs/refs.md`, "Fullscreen"):
`$.exitFullscreen()`. With no element in fullscreen it does nothing, and a
refusal of the browser is swallowed. The visitor leaves with Escape too;
`on.FullscreenChange` fires either way.

## Posting to the service worker

`ui.PostToWorker(message)` posts a string, any string expression, to the
application's own service worker, `$.postToWorker(message)`. It waits for
the worker to be active, so `on.Mount` reaches it on a first load; without
service workers nothing happens. The worker's side is in
`docs/serviceworker.md`, "Messages from the page".

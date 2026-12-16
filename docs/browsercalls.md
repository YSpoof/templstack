# Browser calls

Package `ui` has calls that use an ability of the browser, so that a handler
needs no script. Each stands in a handler, a trigger or the function of an
`Effect`, nowhere else: in a reactive value it is refused with `calling
ui.CopyText outside a handler`, and in a package function, which is pure,
with `calling ui.CopyText in a package function`. On the server each panics,
as `ui.Go` does.

The basics of handlers are in `docs/expressions.md` ("Events", "Procedure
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
(code, copied, failed) => async () => { if ((await $.copyText(code.get()))) { copied.set(true); } else { failed.set(true); } }
```

It is false when the page has no clipboard, as a page that is not a secure
context (plain HTTP to a host other than `localhost`), and when the browser
refuses the write. Browsers want the click's activation for it, which a wait
for the server can outlast: call it before any procedure call of the handler.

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

The timer belongs to the binding that started it, its handler's, trigger's
or `Effect`'s, and goes with that binding's part of the page: a shard
rendered again, or a page left, cancels it. The state it was to set stays as
it is: keep such a signal outside a shard that renders again. A second call
from the same call site of the same binding, made while the first is
pending, replaces it, so a second click restarts the delay; another
`ui.After` of the handler, or the same handler on another element (the
buttons of a loop), keeps its own. A call in a loop is one call site: each
pass replaces the one before. A timer of another call site is never
cancelled. In
JavaScript the run (`run$`) carries the binding's timers and `1` is the call
site's number. For something that repeats, use `on.Interval`
(`docs/triggers.md`).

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

## Posting to the service worker

`ui.PostToWorker(message)` posts a string, any string expression, to the
application's own service worker, `$.postToWorker(message)`. It waits for
the worker to be active, so `on.Mount` reaches it on a first load; without
service workers nothing happens. The worker's side is in
`docs/serviceworker.md`, "Messages from the page".

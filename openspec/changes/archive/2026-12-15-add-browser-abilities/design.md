# Design

## Context

Handlers are translated by `internal/transpile` and run by the browser
runtime. The event view (`browser/handlers.js`, `eventView`) is a snapshot
of the event; ref methods (`browser/refs.js`) call DOM methods with constant
arguments only; framework calls such as `ui.Go` and `rx.Dispatch` are hooked
in `transpile/call.go`. A procedure call is awaited and allowed in the root
literal only. Every handler, trigger and `Effect` function already receives
its run (`run$`, `browser/optimistic.js`) after its arguments.

## Goals / Non-Goals

**Goals:** the six abilities of the proposal, each translated, refused where
it cannot run, and tested in Go, Node and Chrome.

**Non-Goals:** reading the page's own scroll; awaiting a timer; a vibration
pattern computed at run time; messages from the worker to the page (the page
listens with its own script or a broadcast); push notifications.

## Decisions

1. **New calls live in package `ui`.** Every name of `rx` joins the list of
   dot-imported names that may collide with an application's; `ui` is
   imported by name. On the server each panics, as `ui.Go` does.
2. **One browser module, `browser/device.js`,** holds `copyText`, `after`,
   `vibrate` and `postToWorker`, exported through `expr.js`; one translation
   file, `transpile/device.go`, hooked in `call` beside `navCall`.
3. **`ui.CopyText` is awaited like a procedure call:** the same root-literal
   rule, the handler `async`, and it counts as a wait for `PreventDefault`,
   shared functions and the order of evaluation. Alternative: a callback
   form; rejected, an `if` reads better and matches `p.Call`.
4. **The owner of `ui.After` travels on the run, not on the event view.** An
   `Effect` function and a value trigger have no event view, but every run
   has one. `deviceCall` keeps one table of the four calls; `ui.CopyText` is
   recognised by the object a call names, so a dot import of `ui` waits too.
   Each binding (a handler's listener, a trigger, an effect) makes
   one timer holder `{ owner, pending }` and puts it on each run it starts
   (`run.timers`). `ui.After` translates to `$.after(run$, site, ms, fn)`;
   `site` is a number the translator gives each call site of the root
   literal. Pending timers are kept per holder and site, so a second call
   from the same site replaces the first, other sites and other bindings of
   the same code are independent, and the owner's disposal clears them.
   Alternative: key by owner and code position; rejected, two buttons of one
   loop share both and would cancel each other.
5. **Event geometry and `Open`'s fallback are read lazily, once per run.** Reading `scrollLeft` and
   the others may force a layout; reading them for every event of every
   handler would cost every keystroke. The view reads all six the first time
   one is asked and keeps them for the run, so a throttled scroll handler
   reads the position at its run.
6. **Ref methods take arguments.** The translation passes the call's
   arguments; the browser's method table gains actions, functions of the
   element and the arguments, beside the DOM methods with constant arguments.
   `scrollToChild` converts its `BigInt` index with `Number`, skips a child
   without boxes, reads the direction from the computed style (`:dir()` is
   missing in older engines), measures the two boxes and calls `scrollTo` on
   the element without `behavior`, so CSS decides smoothness and reduced
   motion stays a media query.
7. **Durations are constants.** `ui.After` reuses the bounds of `on.Interval`
   (100ms to 1h, whole milliseconds); `ui.Vibrate` takes 1 to 16 constant
   steps of 0 to 10s. Both are checked by the translator, as `rx.Dispatch`
   checks its name.
8. **No coherence case.** The new calls run in the browser only and panic on
   the server, like `ui.Go`; the event methods return zero values on the
   server like `e.Key()`. Their browser side is tested in Node and Chrome.

## Risks / Trade-offs

- [Clipboard needs a user activation] → documented: call `ui.CopyText`
  before any procedure call of the handler.
- [Headless Chrome may refuse the clipboard] → the end-to-end test accepts
  the branch the browser takes and checks the other in Node.
- [Lazy geometry is read after an await when the handler waits first] →
  documented: read the position before waiting.

# Design

## Context

Both drivers (`browser/navigateApi.js`, `browser/navigateHistory.js`) run a
navigation in place through the shared `createPages`
(`browser/navigatePage.js`): the leave guard (`mayGo`) first, then
`begin(link)` (pending marks, prefetch stop), `prepare(url, signal)` (fetch,
redirects, parse) and `show` (swap, bind, `end()`). A second navigation calls
`begin` again without `end`; `end` runs after the swap, before every
document load, on Stop and on a page restored from the back-forward cache.
Moves that keep the page (fragments, URL state, entries of the page on
screen) never call `begin`. Traversals: the History driver gets `popstate`
after the address moved and fetches before it swaps; the Navigation API
driver intercepts traversals without a precommit handler, so the entry
commits at once and its handler fetches before it swaps. Both can therefore
hold the swap of a traversal; neither can hold the address.

Triggers (`on.Visible`, `on.SizeChange`, `on.Interval`) are markers
`t NAME[/OPTIONS]` bound by `browser/triggers.js` under the element's owner.
Procedure calls (`browser/procedure.js`) are tied to two abort signals: the
handler's owner (`halted`) and the page's owner (`turn.signal`, which aborts
the request itself), both fired by `page.dispose()` at the swap.

## Goals / Non-Goals

**Goals:** code that runs before a page is left in place, while its state
exists, without a question; a call sent from it reaches the server; the
navigation is never held long nor cancelled by it.

**Non-Goals:** a cancelable event (that is `ConfirmLeave`); running on a
document unload (that is `pagehide` with `sendBeacon`); the destination as a
value in Go code.

## Decisions

### 1. `on.Leave` is a trigger

`on.Leave(func(), options ...Option)` joins `on.Visible` and friends: marker
`t leave`, no option. The trigger machinery already refuses wrappers
(`on.Window(on.Leave(...))`), reports each option at its position with one
message ("on.Leave takes no options: it runs once when its page is left,
with no event to act on"), translates the function, and passes a run
(`withRun`) and `reportFailure`. The handler type `func()` makes an event
parameter, and so `e.PreventDefault()`, a type error.

Refused: an event handler form (`on.Event("templstack:leave", ...)` or a
handler kind of its own), which would need a new path through the handler
options and their conflicts for an "event" that takes none of them. Refused
too: a signature without `options`, as `on.Interval` has; the type checker
would say "too many arguments", where the brief asks for the conflict named
at the option.

### 2. Dispatch in `begin`, wait in `prepare`

`begin(link, url)` is where every leave in place passes after its guards and
nothing else does: it dispatches `templstack:leave` and starts the leave
handlers once, keeping the promise of their wait (`leaveWait`) until `end()`.
A second navigation's `begin` finds it set and reuses it: one event and one
run per leave. `prepare` awaits that promise after the fetch, also when the
fetch failed (unless aborted), so the swap and the fallback document load
wait alike while the fetch runs in parallel; it checks the abort signal
after the wait, as before.

Refused: waiting in `show`, whose synchronous return the drivers rely on
when no view transition runs; dispatching in each driver, which would
duplicate the once-per-leave state in two places.

### 3. Order when the destination loads as a document

Event, handlers started, fetch (in parallel), fetch fails, wait (at most 2
seconds), document load. The event has fired already when the failure is
known; firing nothing (or `pagehide` alone) would lose the draft for every
link to a page of another build after a deploy.

Refused: no wait before the fallback load. Calls already sent survive with
`keepalive`, but a handler that awaits one call before the next would lose
the second.

### 4. The limit

`leaveLimit = 2000` ms, one constant in `browser/leave.js`; the server does
not need it. After it the navigation goes on and the calls under way are
left to finish.

### 5. Calls of leave handlers survive the release

`bind.js` binds a `leave` trigger under a child owner of the element's owner,
registered in `procedure.js` as lasting. A call made through a lasting owner
gets a turn whose request signal is not the page's, and is posted with
`keepalive` when its body is at most 64 KiB (the browsers' keepalive budget;
a larger body is sent without it and survives the navigation in place but
not a document load). The handler's own owner still aborts `halted`: after
the release the answer is ignored and the handler stops silently; a call not
sent by then (queued, or awaited after another) is not sent.

Refused: aborting with the page as other calls are, which loses the draft
after the limit; keeping the whole handler alive past the release, which
would let a released page's code write signals and follow redirects;
`keepalive` for every call, which fails outright above 64 KiB.

### 6. Back and forward

Both drivers can hold the swap of a traversal (Context), so the event and
the wait apply there too; only the address cannot wait, it already shows
the destination. A page restored from the back-forward cache, or an entry
loaded as a document, is not a leave in place.

### 7. Removed and kept elements

The registry entry of a leave handler is removed with its owner, so a
handler whose element a shard render dropped does not run. A whole kept
element is never bound (`staticKept`), so a leave handler on or inside it
never registers; the list form's element is the destination's, bound on each
page, so its handler belongs to the page that bound it. Making a whole kept
element's handler run would need binding inside kept elements, which the
keeping rule forbids.

### 8. Event before handlers

`leavePage` dispatches the event first, then starts the handlers in
registration (document) order without awaiting between them, so a listener
sees the page exactly as the handlers do.

### 9. Review: redirect answers to leave calls are not followed

A leave handler's call answered with a redirect would follow it through
`go`, whose `prepare` waits for this very handler: every navigation held 2
seconds and the visitor's destination replaced. The call is treated as done
(`Failed()` cleared) and stops its handler like any redirected call, without
following. Refused: following after the wait, which still replaces the
destination the visitor chose.

### 10. Review: keepalive budget and retry

Browsers give all `keepalive` requests of a document 64 KiB together. A
leave call the browser refuses with a `TypeError` is posted once more
without `keepalive`, with the same signal, so the retry is not aborted at
the release either but does not survive a document load. Refused: tracking
the bytes in flight ourselves, which other code's requests share.

### 11. Review: an aborted navigation stops waiting

`prepare` races the leave wait against the navigation's abort signal: after
Stop, the abandon path and its document load are not up to 2 seconds late.
The leave handlers go on.

### 12. Review: busy mark and pending mark

A leave call's busy count is handed over to the navigation (`handOver` of
`busy.js`), which ends it when its pending mark goes on 200 ms after the
navigation began, in the same task; its owner's release ends it at the
latest. Order during a wait longer than 200 ms: nothing, then the pending
mark alone; at the swap the pending mark goes, and the busy mark never
showed. Refused: counting the call to its end, which left the busy mark on
the new page for as long as the call outlived its page.

### 13. Review: a second real click under the Navigation API

The review suspected that `stopped()`, run in a microtask after the abort,
sees no transition and ends the leave before the second `navigate` event.
An end-to-end test with real mouse input over the DevTools Protocol (Chrome
headless) shows one leave event and one save: the microtask runs while the
old transition is still set (the spec aborts the signal before it clears
the transition). `stopped` stays a microtask; the test stays.

## Risks / Trade-offs

- A leave handler that never finishes holds each navigation 2 seconds.
- The 64 KiB budget is shared by all keepalive requests in flight of the
  document; a refused call is sent again without keepalive, which a
  document load then ends.
- Under `ui.Drop` a leave call is dropped while another call of the
  procedure is under way; under `ui.Queue` one behind a redirecting call
  waits out the limit and is dropped. Documented: such a procedure takes the
  default policy and is called once.
- Under the Navigation API with a precommit handler the address changes after
  the wait; without one (traversals, Safari) it changes before.

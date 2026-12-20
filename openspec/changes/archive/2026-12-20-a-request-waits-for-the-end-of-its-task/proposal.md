# Proposal

## Why

The browser runs a microtask checkpoint between the listeners of an event it
dispatches. A field with `Bind(q)` beside `on.Change(func(){ page.Set(1) })`
therefore updated the page after the binding's write, sent a request for `q`,
ran the handler, and sent a second one for `q` and `page` that aborted the
first: two requests for one user action, and a flicker of the first answer's
effects. The same held for a resource's sets. A handler that wrote an
argument and then called a procedure that refreshes the instance (`q.Set(x);
save.Call()`) sent the call and, in the same task, a shard request that
aborted the ride.

## What Changes

- A changed argument of a shard, and a wanted set of a resource, is sent once
  the task that changed it is over (a 0 ms timer; with `ui.Debounce(d)` after
  `d`), after every listener of the event, those on ancestors included. The
  page and its effects still update after each listener; `Pending()` is true
  from the change; a change undone within the task sends nothing. `Refresh()`,
  polls, live frames, rides and first loads are unchanged, and a `Refresh()`
  beside a change in one handler makes one request. In a hidden tab the
  request leaves when the browser runs timers (up to a second).
- Optimistic layers that waited for a request whose wait ends without one (a
  covered change) end with the request under way, or at once when there is
  none (they waited up to the 30 s limit). A ride that takes over a wait takes
  over its waiters: the layer ends when the ride's entry lands.
- A ride sent with the instance's current argument values covers a change to
  exactly those values while it is under way: `q.Set(x); save.Call()` sends
  the call alone and shows the ride's render. A ride that shows nothing sends
  the covered values itself; a change to other values is sent and the ride's
  entry is not shown over it.
- Resource wants of one task leave as one batch.
- Request counts that changed on purpose: a waiting write made as a traversal
  begins no longer sends a request that was aborted at once; a shard request
  asked for in the gap between a mutation's answer and its riders leaves after
  the entry landed.

## Capabilities

### Modified Capabilities

- `shards`: "Rendering again when a signal changes"; added "A change is sent
  once its task is over".
- `resources`: "Batched resource requests".
- `single-flight`: "A handler runs before the riders land"; added "A ride
  covers a change of the values it carries".
- `browser-runtime`: "How long an optimistic value shows".
- `url-state`: "Pending writes and navigation".

## Out of scope

`Bind(q, Debounce(d))` beside `on.Debounce(d)` on one element stay two timers:
the documented way is the wait on the shard (`ui.Debounce`).

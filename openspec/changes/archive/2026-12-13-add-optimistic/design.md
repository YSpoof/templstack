# Design

## Context

A handler is a Go function literal translated to JavaScript; a procedure
call in it becomes `(await p.call(...))` and the root literal an `async`
function (`internal/transpile/proc.go`). Calls are allowed only in the root
literal of a handler or an `Effect` function. The runtime starts a handler
through `reportFailure` (`browser/handlers.js`): an element, window or
document handler from `listen`, a trigger (`on.Visible`, `on.SizeChange`,
`on.Interval`) from `bindTrigger` (`browser/triggers.js`), an `Effect`
function from `bindEffect` (`browser/runtime.js`). A rejection marked
`disposed` (released page part, a call its policy dropped or replaced) or
`redirected` stops the handler without a report. A failed call rejects, so
the statements after it never run. A redirected call rejects only after the
destination is shown (`browser/wire.js`, `await follow(...)`). A stream read
(`feed.Each(...)`, `browser/stream.js`) is awaited until the stream ends. A
call's request belongs to the page (`abortSignalOf(ctx.page ?? ctx.owner)`);
the shard names of its answer's `X-Templstack-Refresh` are queued in a
microtask after the answer, before the halt check and before the result
returns to the handler.

A signal (`browser/reactive.js`) holds one value; `set` marks readers dirty,
and effects run in a flush queued as a microtask; `afterBindings` tasks run
in the flush after the bindings. A shard binding (`bindShard`,
`browser/runtime.js`) subscribes to its signal arguments; its request is
queued as an `afterBindings` task and carries the arguments' values and the
instance's scope (`scopedSignals`). The instance is pending (`Pending()`)
from the change that queues it until the request ends; a deferred shard is
pending while it loads. `Refresh()` and the refresh header reach live
instances through the page's registry (`browser/shardRefresh.js`). New
content is morphed in, and its bindings write on their first run only where
they read a signal the visitor changed while the request was under way
(`readsKept`, `browser/wire.js`). A bound field (`browser/model.js`) writes
its signal on input, or later with `Lazy` and `Debounce` (a waiting write,
made at once by `change`, a handler of the field, a submit).

Shard options (`browser/shardTiming.js`): a debounced shard's request
waits for its delay (the instance is `waiting`, pending, meanwhile), a
polled shard asks on a timer, a lazy instance that has not loaded ignores
changes and refreshes. Whole-kept elements (`browser/keep.js`) are never
bound. The leave guard (`ConfirmLeave`, another branch) reads a signal.

## Goals / Non-Goals

**Goals:** the expected value at once, the real one afterwards without a
flash of the old one, the old one back after a failure; one method; nothing
new on the wire.

**Non-Goals:** optimistic lists or stores merged row by row, optimistic
shard content, layers outside handlers, a JavaScript API.

## Decisions

### 1. Build it

Without it, the visible value after a failure is wrong and the code cannot
fix it: a handler stops at the failed call and has no `catch`. `Pending()`
shows that something is under way, not what it will be. One method and one
lifetime rule.

### 2. Form: a method on signals

```templ
<input type="checkbox" checked?={ item.Done.Get() } { on.Click(func() {
	item.Done.SetOptimistic(!item.Done.Get())
	item.Done.Set(toggle.Call(item.ID))
})... }/>
```

`func (s Signal[T]) SetOptimistic(v T)`: one name on a type that exists.
Allowed as a statement in the root literal of an event handler, a trigger
or an `Effect` function: a root literal without a result. On the server it
panics, naming the method, as `rx.Dispatch` does.

Rejected:

- A block, `ui.Optimistic(func() { done.Set(true) }, func() { ... })`: two
  literals for one intent, and the second still needs the run.
- An option of `Call`, `toggle.Call(id, ui.Expect(done, true))`: `Call`'s
  arguments are the procedure's; an option ties the guess to one call when
  the truth may come from a refresh.
- A second signal kind: every API that takes a signal would need both.

### 3. A layer over the value, never a write

`SetOptimistic` never changes the signal's value. It adds a layer: an entry
`(run, v)` on the signal. What readers see, the shown value, is the newest
live layer, else the value. `Set` keeps writing the value, also during a
layer, where it stays hidden until the layers end.

Every reader in the browser sees the shown value: text, attributes, class
and style toggles, derived values, effects, two-way bindings, `Get` in
handlers (so two quick clicks of `count.SetOptimistic(count.Get() + 1)` show
two more) and the leave guard (`ConfirmLeave`). The exceptions are the
runtime's shard requests (decision 6).

### 4. Lifetime: the run, then the shard requests of that moment

A run is one invocation of a handler (element, window, document, trigger)
or one execution of an `Effect` function. A run's layers end, all at once,
when:

1. the run has ended: returned, or stopped at a call that failed, was
   redirected, released, dropped or replaced; and then
2. once the flush that applies the run's last writes is over, every shard
   request of the document that is pending at that moment has ended:
   answered, failed, refused, not sent (limits, released instance), or
   superseded by a newer request of the same instance.

The run's own `Set` of the result is written to the value and shows when the
layers end; a refresh named by its calls (queued before the result returns
to the handler) and a `Refresh()` it called are pending at that moment; a
shard render that brings a server value for a signal of its scope writes
that value under the layer. So the page goes from the guess straight to the
truth: the new content and the end of the layer land in the same task,
before the page is painted.

Pending means what `Pending()` means for an instance: from the change that
queues its request until that request ends. So:

- a debounced shard (`shardTiming.js`) is pending from the change on: the
  run waits for its delay and the one request that follows;
- a lazy instance that has not loaded ignores changes and is never pending:
  never waited for;
- a polling shard is waited for only when a poll is queued or under way at
  that moment; the later polls are not;
- a deferred shard's first load under way at that moment is waited for.

The runtime keeps, per instance, the promise "the request pending now has
ended", resolved when that request's send settles (a superseded request
settles once the newer one aborts it) or when the instance is released. The
snapshot is document-wide: handlers and triggers know their owner, not
their page, and a document shows one page at a time.

| Event | Effect |
| --- | --- |
| the handler writes the call's result with `Set` | the value changes under the layer; shown when the layers end |
| a shard render that carries the signal lands | it is among the requests of step 2, or writes the value under a still-live layer |
| the call fails | the run stops at the call; the layer ends after step 2; the old value shows again |
| the call redirects | the run ends only after the destination is shown, so the guess stays until the page is left |
| the policy drops the call (`Drop`) | the call rejects with `disposed`; the run ends; its guess goes, the run whose call goes on keeps its own |
| the policy replaces the call (`Latest`) | the replaced call rejects; its run ends; the newer run's layer is newer and keeps showing |
| the policy queues the call (`Queue`) | the run waits with its layer until its turn and its answer |
| the run reads a stream (`Each`) | the run ends when `Each` returns: at the stream's end, failure or stop; values the stream writes to the layered signal go under the layer until then |
| the page is left by navigation in place | layers go with the page's signals |
| the page comes back from the back-forward cache | every layer ends (`pageshow` with `persisted`) |

Step 2 waits for unrelated shard requests too (a search the visitor types
in): never for a request queued after that moment, so at most one request
per instance. Precise attribution (only the shards this run's calls
refreshed) would need every call and every `Set` to carry the run.

A run stuck on a call that never answers keeps its layer, as `Pending()`
stays true. The wait of step 2 lasts at most 30 seconds (the time after
which the runtime reports a stuck effect): a shard request that never
answers must not keep every guess of the page that ends meanwhile, with no
tie to that shard.

### 5. Overlapping runs

Each signal keeps its layers in order of their last `SetOptimistic`; a
second `SetOptimistic` of the same run replaces its entry and moves it last.
The newest entry shows. A run that ends removes only its own entries.

Click 1 sets `done` to `true` (call A), click 2 to `false` (call B). A
answers `true`: run 1 writes the value `true` and ends; the layer of run 2
still shows `false`. B answers `false`: the value is `false`, run 2 ends,
`false` shows. No flash. The rejected rule "a `Set` ends the layers" would
show `true` between the two answers.

### 6. Shard arguments: no request, values only

A layer on a signal that is an argument of a shard sends no shard request:
a shard binding subscribes to the signal's value (`value()`), not its shown
value, and the request carries values (arguments and scope signals). The
server sees exactly the requests it would see without `SetOptimistic`. When
the handler writes the result, the value changes and the shard asks as it
always does.

Why: a request with the guess would make the server render a value that may
never be true; a failure would leave content built from the guess. Bindings
inside the shard's content show the layer; structure the server rendered
(`if`, `for` over the argument) shows the value until the value changes.
Whole-kept elements (`keep.js`) are never bound: they show no layer.

The server-values-win rule (`decodeSignal`) compares values only: a layer is
not a change by the visitor.

### 7. New content during a layer

A binding that reads a signal with a live layer writes on its first run, as
one that reads a kept value does (`readsKept`), so new content never shows
the server's value of a layered signal. A layer does not count as kept: no
follow-up request. Form fields keep their live state as before.

### 8. Bound fields

The visitor's input into a field bound to a signal (`Bind`) writes the value
and ends every layer of that signal. With `Lazy` or `Debounce` the layers
end when the waiting write is made, as the value changes then; until then
the field is left alone, so a layer that ends meanwhile does not erase what
was typed. A click on
a checkbox or radio ends them once it sticks, a task after the click: a
cancelled click over a guess gives the value back and leaves the guess (the
browser puts the box back to it), and a click handler of the box reads the
guess until then. A field's
correction of its own value (a number control fitting its step) is no
input and ends nothing; a guess it corrects is shown corrected and never
written into the value.

### 9. Translation and the run

`x.SetOptimistic(v)` translates to `x.optimistic(v, run$)`, not awaited.
`run$` is one more parameter of the root literal, declared only when the
literal uses it, so other literals translate as before; `$` keeps it apart
from every Go name. Its position is fixed by what the runtime passes:

- after the literal's own parameters;
- a handler-shaped literal with no parameter (no result; no parameter or
  one `Event`) first gets the event slot, as `rx.Dispatch` gives it:
  `(e$, run$) => ...`.

The runtime passes the run after its arguments: an element, window or
document handler `(view, run)`, `on.Visible` and `on.Interval`
`(view, run)` with a view of the trigger's element (which `rx.Dispatch`
dispatches from), `on.SizeChange` `(width, height, run)`, an `Effect`
function `(value, run)`.

`SetOptimistic` has no value, so it stands only as a statement and meets no
evaluation-order rule. In a nested literal, in a root literal with a result
(a derived value's function) or outside a function literal it is refused:
"setting an optimistic value outside a handler".

### 10. Runtime

- `reactive.js`: per signal a second node and an ordered layer list; `get()`
  tracks and returns the shown value, `value()` the value;
  `optimistic(v, run)`; `createRun()`, `endRun(run)` removes the run's
  entries, `clearLayers(signal)` every entry of the signal; `readsLayered()`
  for a binding's first run; `whenFlushed(fn)` runs fn once the current or
  next flush is over.
- `optimistic.js` (new): `withRun(start)` gives a run to one handler or
  effect execution and ends it as decision 4 says; the document's registry
  of shard request lives (`requestLife(owner)`: `queued()`,
  `sent(promise)`, ended with the owner); `pageshow` with `persisted` clears every live run's
  layers.
- `handlers.js`, `triggers.js`, `bindEffect`: start each execution through
  `withRun` and pass the run.
- `model.js`: the visitor's writes end the signal's layers.
- `bindEffect` (`runtime.js`): its function runs through `withRun`; the
  wrapper of its own signal captures (`ownCapture`) passes `optimistic` on,
  counted as an own write like `set`.
- `bindShard` (`runtime.js`), hooks of a line: `requestLife(ctx.owner)`;
  `update()` reports `queued()` while the instance is `waiting` (a debounced
  change) or `queued`; the sending task reports `sent(send())`; arguments are
  subscribed with `value()`. `currentEntry` (`shardRequest.js`) sends
  `value()` for arguments and scope signals.
- `wire.js`, hooks of a line: `decodeSignal` compares with `value()`;
  `readsKept` is true also when `readsLayered()`.
- Bounds: layers per signal at most the live runs that set it; a run with
  no layer ends at once, without a snapshot.

### 11. What makes it hard, and how this avoids it

Solid 2.0's `createOptimistic` and `createOptimisticStore` have open reports
in this area: a guess over a derived value that stays when its inputs
change; a row removed by one action that comes back when another action's
refresh lands; rows that become `undefined` when adds, deletes and long
refetches interleave; a guess not shown while another action's refresh is
in flight; a refresh failure that never surfaces. The causes are guesses
that are recomputed or merged into lists, and transitions that entangle
actions. Here:

- a layer is a whole value set explicitly on one signal: nothing recomputes
  or merges it, and lists that change come from shard renders, which are
  never optimistic;
- each run owns its entries and they show at once; nothing waits for
  another run;
- a failed refresh request is an ended request: the layer ends, the failure
  shows in the shard's `Failed()` and the console;
- an outside `Set` during a layer is hidden by one stated rule (decision 3),
  except the visitor's own typing (decision 8).

## Risks / Trade-offs

- [Effects see the guess] An effect that saves a signal to the server sends
  the guessed value. → Documented: do not layer a signal an effect saves.
- [Answers out of order] Under `ui.Overlap` two toggles' answers may cross,
  and the older one, written last, leaves the page on a state the server no
  longer has; layers do not change that. → Documented: a toggle uses
  `ui.Queue` (the example does); `ui.Latest` fits calls that set a value.
- [Over-waiting] Step 2 waits for unrelated shard requests of that moment,
  a debounced shard's delay included. → At most one request per instance.
- [Streams] A stream that writes the layered signal shows its values only
  at its end. → Documented: layer a signal the stream does not write.
- [Mixed content] Bindings in a shard show the layer while the server's
  structure shows the value. → Documented, decision 6.
- [Hidden parameter] Literals that use `SetOptimistic` receive one more
  argument. → Others are unchanged, byte for byte.

## Migration Plan

Additive. Handlers that `Set` before a call may switch to `SetOptimistic`.

## Open Questions

Decided as recommended: build it; the name `SetOptimistic`; a layer ends
after the run and the shard requests pending at its end; a layer on a shard
argument sends no request; a `Set` during a layer is hidden until the
layers end; the visitor's typing ends layers; effects see layers.

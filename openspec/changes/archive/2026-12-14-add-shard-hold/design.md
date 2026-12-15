# Design

## Context

A shard answer reaches `send()` in `browser/runtime.js`: after the status,
media type and "superseded?" checks, `shardSwap` (`browser/transition.js`)
runs the swap, in a view transition when the page opted in, and the swap
calls `replace`. A view transition already makes the swap wait: until it runs
the instance stays pending (its controller is set, not settled) and a newer
request aborts the older one, whose swap then changes nothing. The hold reuses
that state.

## Goals / Non-Goals

**Goals:** a page script can delay a shard update by a promise, bounded; the
path without a hold keeps today's timing exactly.

**Non-Goals:** a hold for a page's first render or a navigation; a Go API; a
cancelable event (a held update is delayed, never refused); ignoring a click
on a control that moved under the pointer (the example shows the guard).

## Decisions

- **A small module, `browser/shardHold.js`.** `holdShard(node, name, instance,
  signal, dev)` dispatches the event and returns `null` when nothing was held,
  else a promise. `send()` awaits only a non-null result, so no microtask or
  timer is added without a hold. Alternative: a promise always awaited, simpler
  but it moves every update one microtask later, which e2e tests and view
  transitions depend on.
- **Where:** after the answer's HTML was read, the "superseded?" check and
  `responseToken`, before `shardSwap`; so before a view transition starts.
- **Changed or not:** the same test `shardSwap` uses to skip a transition: the
  answer equals the last answer the instance received (its token removed),
  exported as `sameAsShown`. A 204 never reaches it.
- **Release:** `Promise.allSettled(held)`, a 5000 ms timer, or the request's
  abort signal, whichever first. After the wait the existing check
  `controller !== mine || mine.signal.aborted` drops an answer that was
  superseded or whose instance was released (both abort the controller):
  the path a superseded answer takes today, so no error and no event.
- **Request state while held:** pending. The instance's controller is still
  the held request, so `Pending()` is true and the page's busy count runs;
  both end when the answer is applied (settled before the swap, as today) or
  dropped (the `finally` of `send()`), as they end today when an answer is put
  in place. A live frame arriving meanwhile waits for the held request and
  asks once more after it, as it does while a request is under way.
- **Late `hold()`:** ignored; in development mode reported once per document.
- **Event shape:** dispatched by `announce`, like the other framework events:
  on the document, not bubbling, not cancelable.

## Risks / Trade-offs

- [A listener holds forever] → the 5 s bound.
- [A held update of a live shard lags the server] → bounded; the next frame
  asks again after it.
- [An equal answer (200 with content equal to the last one) still morphs
  without a `templstack:beforeshard`, and still fires `templstack:shard`] →
  equal markup leaves the nodes in place; documented.

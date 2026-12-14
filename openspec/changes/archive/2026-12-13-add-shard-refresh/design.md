# Design

## Context

A shard's request is sent by `bindShard` (`browser/runtime.js`) through
`queue()`, which coalesces changes into one request per flush and aborts an
older request when a newer one goes out. Procedures are captured by name
(descriptor `p`, `render.ProcOf`, `rx/ref/captures.go`) and translated in
`internal/transpile/proc.go`; the browser resolves the name to a per-page
object (`ctx.procedures`). A procedure's answer is 200 with `[TYPE, value]`;
`add-redirects` adds a 204 with `X-Templstack-Redirect`. Navigation in place
binds a new page with a fresh `ctx`. `add-pending-state` (parallel) adds
`Pending()`/`Failed()` to `Shard0` to `Shard3`, the shard capture (descriptor
`h`, payload the name, `render.ShardOf`), its translation and the browser's
per-page shard state; this change builds on that and adds only `refresh()`.

Status: **decided**; the project owner approved the recommended answers to
the questions at the end. Built on `add-pending-state` and `add-shard-morph` as
they exist: decision 4 records where the code differs from the plan.

## Goals / Non-Goals

**Goals:** a handler or a procedure says "this shard is stale" in one call;
the first version adds no server state and no new request kind.

**Non-Goals:** single-flight answers; per-instance refresh; shard request
state in expressions (owned by `add-pending-state`).

## Decisions

### 1. API

```go
// in a handler or Effect function, translated for the browser
on.Click(func() { toggleTask.Call(item.ID); todoList.Refresh() })

// in a procedure, on the server
var addTask = ui.NewProc1("todos.add", func(cx *ui.Cx, title string) string {
	add(title)
	cx.Refresh(todoList)
	return ""
})
```

- `(Shard0..Shard3).Refresh()`: browser only; on the server it panics,
  naming `cx.Refresh`, as `Call` does.
- `(*Cx).Refresh(shards ...Shard)`; `type Shard interface{ shardName()
  string }`, sealed. One new exported name, and the compiler checks the
  argument.

### 2. Every instance on the page

`Refresh` renders every live instance of the shard on the current page. Data
changed, so every view of it is stale; an instance number is not something a
handler or a procedure can name. Each instance sends its own request through
its `queue()`, so a refresh coalesces with signal changes of the same flush
and the latest request wins, as today.

### 3. Names in a header, not single flight (first version)

The procedure's answer carries `X-Templstack-Refresh: todos.list,hello.results`
(names joined by `,`, each once, in call order). After a 200 answer the
browser queues every live instance of each name; unknown names and names
without an instance on the page are ignored. A 204 redirect answer carries no
refresh header: the page is leaving. A failed call refreshes nothing.

Reason: the server needs no knowledge of the page; the request size is that
of today's shard requests; nothing new to bound. Cost: one more round trip
per stale shard.

Rejected for now, single flight: the call's body would carry each instance
to render (name, instance, arguments, scope signals) and the answer its HTML
and token. The server cannot know a page's live instances or their browser
state, so the client must send them: a denial-of-service risk unless bounded.
Bounds it would need: at most 8 instances per call, only instances of shards
the procedure named (the server renders the intersection, never what the
client merely lists), each instance under the shard request's limits (4096
signals, 100000 elements per value), the whole body under the 1 MiB already
in force, and the shard renders after the procedure in the same request.
Worth a follow-up once the header version shows the round trip matters.

### 4. Browser: the page's registry

As built: `start` already gives the page context `ctx.shards`, the per-page
request state of `add-pending-state`, fresh per `start`. The registry lives in
its own module, `browser/shardRefresh.js`: a `WeakMap` from that per-page map
to name → the set of live instances' `queue` functions, so `start` and
`shardState` are unchanged. `bindShard` joins with `joinShard(ctx, name,
queue)` and leaves when its owner is disposed, so instances inside replaced
or updated content leave the set and their successors join it. A page reached
by navigation in place has a fresh map. The procedure request (`request` in
`wire.js`) reads the header of a 200 answer with `refreshNames`, and
`sharedProcedure` applies them in a microtask once a 200 answer arrived, before
it checks whether the handler's owner was released: the code after the
awaited call writes first and its writes join the same request, and a throw
there cannot fail the call. The call's fetch is aborted with the page's owner
(`ctx.page`), not the handler's, so an answer that names stale shards is not
lost when the handler's part of the page renders again (review findings 2
and 3). A shard's request is sent as an `afterBindings` task of the update
that queued it, so a refresh and a later signal write of one handler make one
request (review finding 1). The capture's object gets `refresh()` in `shard`
(`wire.js`).

### 5. Capture and translation

- The shard capture (descriptor `h`, payload the shard's name,
  `render.ShardOf`) is `add-pending-state`'s. This change adds `refresh()` to
  the object the browser's decoder makes for it, from the name and the page's
  registry. As with procedures, the name is trusted only because a payload
  carries the page's token.
- `x.Refresh()` with `x` a shard variable (this package or `pkg.Name`)
  translates to `x.refresh()`. It is allowed in any function literal of a
  handler or an `Effect` function, nested ones included (it is not awaited);
  anywhere else it is refused with "refreshing a shard outside a handler".
  It counts as a call with effects in the evaluation-order rules, as a
  procedure call does.
- The generator needs no change beyond passing the capture through; its
  golden tests cover a handler with `Refresh`. Reading `results.Pending()` in
  structure is `add-pending-state`'s.

### 6. Initialization cycles

`var todoList = ui.NewShard0("todos.list", TodoList)` where `TodoList`
refers to `todoList` (a `Refresh` in its own handlers) or to a procedure
whose function refers to `todoList` (`cx.Refresh`) is an initialization cycle,
which Go refuses at compile time. Such a shard is assigned in an `init`
function, which Go does not count:

```go
var todoList ui.Shard0

func init() { todoList = ui.NewShard0("todos.list", TodoList) }
```

The generator still recognizes the component (it looks at every
`ui.NewShard*` call of the package). Documented in `docs/shards.md` with the
compiler's message.

### 7. Request state

`results.Pending()` and `results.Failed()` are defined by `add-pending-state`
(its decision 6: per page and per shard name, true from the queue to the
answer). A refresh queues through the same `queue()`, so its requests count
there with no change here.

### 8. Tests

Go: `cx.Refresh` header (one name, two names, duplicates once, no header
without a call, none on a panic or a redirect); `Refresh` panics on the
server. Translator: golden output for a handler,
an effect function and a nested literal; refusals outside handlers. Node
(fake `fetch`): a handler's `Refresh` queues every instance once; coalescing
with a signal change; a call's header refreshes the named instances only
after a 200; unknown names ignored; instances of disposed content left out;
navigation resets the registry. Example: the todo list with `Refresh` and
`cx.Refresh`, end-to-end in headless Chrome.

## Risks / Trade-offs

- [Extra round trip] The header costs one request per stale instance after
  the call. → Accepted for the first version; single flight is the
  follow-up.
- [Initialization cycles] Self-refreshing shards need the `init` form. →
  Documented; the compiler names the cycle.
- [Many instances] A shard placed 50 times sends 50 requests. → As 50
  instances do today on a shared signal change.

## Migration Plan

Additive. The example moves from `version` to `Refresh`; applications may
keep `version`.

## Open Questions

All **decided** as recommended (project owner, 2026-12-12).

1. **Single flight now or later?** Decided: later; the header version
   needs no bounds and no server knowledge of the page. Affects "Procedures
   name stale shards".
2. **`Refresh` refreshes every instance, or only the instance the handler is
   in when it is inside one?** Decided: every instance; one rule for
   handlers and procedures. Affects "Rendering again on request".
3. **Initialization cycles: `init` form, or also refresh by name
   (`cx.Refresh("todos.list")`)?** Decided: `init` form only; a name
   loses the compiler's check and adds a second way. Affects no requirement.
4. **Interface name for `cx.Refresh`'s parameter: `ui.Shard` or another?**
   Decided: `ui.Shard`; short, and it is what the values are. Affects
   "Procedures name stale shards".

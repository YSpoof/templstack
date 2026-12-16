# Design

The accepted design and build handover is `.templstack/design-resources.md`
of the work tree that built this change (not committed); this file keeps its
decisions and where the build departed from it.

## Decisions

1. `ui.NewResource0..3(name, fn, opts...)`, `fn` returning `(T, error)`.
   Arguments and result pass `render.Descriptor` at declaration (panic
   naming the resource). Names share the table of procedures and streams:
   one name rule, one 404. `ui.Debounce` is the one option.
2. `Get(ctx, args...)` on the server runs the function inline. The memo of
   the render (`render.Context`) is keyed by name and the encoded argument
   array (`render.EncodeArgs`), in order of first read; a page, its
   layouts and the shards placed in it share it; a shard's render again has
   its own.
3. Placement: `checkPlacementOf(ctx, resourceEndpoint, ...)`, the same
   comparison as shards and forms (`checkPlacement`): an inline read never
   shows what the endpoint refuses, and no second chain runs in a handler.
4. Read only, through one mark on the function's context (`readOnlyKey`,
   checked by `writeRecord` in `SetCookie`, `Flash`, `StartSession`,
   `EndSession`) and a field of `Cx` (`Emit`, `Refresh`, `RefreshPage`,
   `Stay`). The function's context hides the render context; `cx.Request()`
   carries the read-only context too, so it cannot be used to write.
5. A failing read panics `stopRender`; `stoppable` around the page
   function and render (and a shard's) turns it back into the render's
   error, so the recorded `Outcome` decides as for `ui.Redirect`/`ui.Fail`.
   Other panics pass through unchanged (a panic still wins over a recorded
   redirect).
6. Order of a read's outcome: a panic, then `cx.Redirect`, then `cx.Fail`,
   then a returned error.
7. Endpoint body: an array of 1 to 32 argument arrays, each decoded strictly
   as call arguments, none twice (400 before anything runs). Answer: one item
   per set, `[TYPE, VALUE]` or `[STATUS]`; a redirect ends the request with
   the endpoint redirect answer.
8. Consumer rule, per read: a read is published only when it is made with
   a context of `ref.Consumed(ctx)` (`render.WithConsumer`), which the
   generator writes for a read in a reactive expression or a block's
   header; the table writes `r` with every such read, `[NAME, ARGS, TYPE,
   VALUE]`, once per set. A read with the plain context never is, so a
   static read of an id beside a consumer read of the same resource
   publishes nothing of it. A payload that captures the resource (type `q`)
   writes its name and options only. (The first build decided by name; the
   audit made it per read.)
9. `ui.Refreshable` (`refreshName() (kind, name)`) is what `cx.Refresh`
   takes; `ui.Shard` embeds it. Resources go in `X-Templstack-Resources`,
   filtered by the serving tree as shards are. `ui.Refreshes` stays for
   shards until resources ride in a single-flight answer.

10. Browser (`browser/resource.js`): the page's cache (`ctx.resources`,
    one per `start`, released with the page) holds one entry per name and
    `keyOf(args)` (signalTable.js: the encoded arguments, object keys
    sorted), each a cell (a signal holding the value or none), a version,
    waiting, waiters (handlers' `fetch`). Filled from `r` before the page's
    walk and before a shard answer's content binds, unless the name was
    refreshed after the shard's request was sent (`resourceStamp`, a count
    of the cache's refreshes taken at the send). A read without a value
    throws a `NotYet` (`reactive.js`): effects and computeds stop silently
    and keep their reads, so the landing runs them again; a computed
    without a value throws it to its readers; a leave guard keeps its last
    value; an Effect's first value is its start value. A handler or
    `ui.After` function stopped at one warns once and calls its `force()`,
    which asks for the set although nothing shows it. Wants go out once per
    update and name (`whenFlushed`) or after the debounce; sets nothing
    shows by then leave the cache; an answer counts only for the latest
    request of an entry still in the cache. A handler reads with
    `fetch(run$, args...)`, awaited through `awaitRun`, and waits for a set
    being asked for again. A failed set without a value is "lost": a read
    does not ask again; `Refresh()` does, and it leaves the cache after an
    update in which nothing shows it. A dropped entry's cell is set to
    "gone" so a derived value that read it reads again. A name keeps at
    most 256 sets nothing shows (`maxUnshown`).

## Departures from the handover

- Duplicate argument sets in one request are refused (400) rather than run
  once: the browser keys its entries, so it never sends one twice.
- `render.WithReadOnly` lives in `ui` (`readOnlyKey`): every check is there.
- A panic in a resource keeps its own error (stack, value) rather than being
  wrapped with the resource's name, so the log and the error hook keep
  `Panic` and `Stack`; its frames name the function.
- `recoverPanic` gains the `stopRender` case, but a render does not depend
  on it: `stoppable` returns before the `Outcome` is read.
- `ui.Invalidate` of resources: left out, as the handover says.
- Browser: a handler's read is `fetch(run$, args...)`, not `fetch(args...)`:
  every awaited browser call of a handler goes through `awaitRun` since
  handlers run to their end (`handler.pagebounds.test.mjs` pins it).
- Browser: requests go through `ctx.loadFetch` (the build check, keeping
  navigation's fetched pages), and `cache.controller` aborts them with the
  page rather than `abortSignalOf(ctx.page)`.
- Browser: a set whose request failed and that has no value is "lost": a
  read does not ask again (a binding that also reads `Pending()` would ask
  in a loop); a refresh or a handler's read asks, and it leaves the cache
  after an update that ends with nothing showing it.
- Browser: a table's results do not always win: a resource refreshed after
  a shard's request was sent keeps the refresh's value (the audit).
- Browser: a handler stopped at a waiting derived value is told once in the
  console and the value is asked for; the generator is to warn at build.
- Browser: a block's runner lets a NotYet pass silently and leaves its
  region; a marker value inside its body is read untracked, so one that
  waits is read again tracked, else a row the browser makes would never
  ask for its set.
- Generator: the consumer rule is per read, not per name: a read in a
  marker's expression, a derived value, an Effect's value or a block is
  written with `templstackref.Consumed(ctx)`; a read in a handler keeps
  `ctx` (its Go never runs on the server). A component a block calls keeps
  its Go, so its reads are not carried: the block asks on its first run.
- Generator: the warning for a derived value read in a handler fires only
  when the file reads the value nowhere else (outside handlers and outside
  derived values that are themselves unshown): a shown value is loaded.
- Single flight: resources are not carried in a mutation's answer; the
  riders would double the shard riders' code. `cx.Refresh` costs one
  request per name after the answer.

## Risks

- A page whose table carries `r` is refused whole by a browser runtime
  without the reader of `r`: nothing embeds before the generator emits
  resource captures, which lands with the runtime.
- Embedding costs bytes; return view types (docs).

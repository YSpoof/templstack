# Design

## Context

`placeShard` (`ui/shard.go`) enters the shard's scope (`render.EnterShard`,
which numbers the instance), writes the start comment
`<!--ts# TOKEN NAME INSTANCE PAYLOAD-->`, renders the component in the inner
scope and writes the end comment. A render again (`ui/shardserve.go`) renders
the component alone in `render.ShardScope(instance)` and answers with its own
token. The browser binds a shard's content under a content owner and sends
nothing on the first render; a request carries the instance's scope signals.
`boot` wraps `fetch` so every procedure call and shard request empties the
cache of fetched pages (`forgetPages`) when sent and when answered.
`add-shard-morph` makes the answer update the content in place;
`add-shard-refresh` adds `Refresh()`; `add-pending-state` (parallel) defines
request state.

Status: **decided**; the project owner approved the recommended answers to
the questions at the end. `add-shard-morph`, `add-shard-refresh`,
`add-pending-state` and `add-redirects` are built: the load's answer goes
through the morph, `Refresh()` retries, `x.Pending()`/`x.Failed()` cover the
load, and a redirect answer is followed as for any shard request. Decision 11
records how the code is laid out.

## Goals / Non-Goals

**Goals:** a slow shard costs the page nothing but its fallback; one request
kind for loads and renders again; nothing breaks without JavaScript or with
an older runtime.

**Non-Goals:** streaming, batching, retries, timeouts.

## Decisions

### 1. API

```templ
@results.Defer(query, 5, Skeleton())
@report.Defer(Spinner())       // Shard0
@report.Defer(nil)             // no fallback: nothing until it loads
```

`Defer(args..., fallback templ.Component) templ.Component` on `Shard0` to
`Shard3`: the shard's arguments, then the fallback. Same arguments as
`Component`, so moving between them is one word.

### 2. Marker and placement

The page writes `<!--ts# TOKEN NAME INSTANCE defer PAYLOAD-->`, the fallback,
and the usual end comment. The instance is numbered as for `Component`, so
identities and nested instances come out as the load's render makes them.
The component function is not called in the page's render. Both marker forms
are pinned in the shared table `browser/testdata/shards.json`, which the Go
writer and the browser reader both test against. A runtime that does not know
the word fails to parse the payload, reports the shard as skipped and binds
the fallback as ordinary content: fail closed, fallback kept.

The words between the instance and the payload are a list, so later changes
add their own (`add-shard-options`): `ts# TOKEN NAME INSTANCE WORD... PAYLOAD`,
each word a lower-case name, optionally followed by `=` and a decimal
number (`debounce=300`), the payload the first field that starts with
`[`. A word the runtime does not know makes the marker malformed (fail
closed). A marker without words is byte-identical to today's.

### 3. The fallback renders in the enclosing scope

The fallback is rendered with the context outside the shard's scope. A
`State` in the fallback therefore gets an identity of the enclosing scope,
never `INSTANCE:n`: otherwise the load would send the fallback's signal
values as the shard's own and `State` in the real content would start from
them. The fallback's bindings live under the shard's content owner and are
released when the content arrives.

### 4. Load when bound

`bindShard` reads `defer`, binds the fallback, and queues one request at
once, the ordinary shard request (instance, current arguments, the scope's
signals, which are none yet). The answer goes through the same update as a
render again (`add-shard-morph`): fallback and content share the shard's
comments, the morph turns one into the other. Signal changes before the
answer supersede the load as they supersede any request. This holds for a
loaded page and for a page shown by navigation in place, since both are bound
by `start`.

### 5. One request per deferred shard

Each deferred shard sends its own request, in document order, in the flush
after binding. Reasons: no new endpoint or body form; the server renders them
in parallel; a slow one does not hold the others (a batch answer would wait
for its slowest member unless streamed); HTTP/2 carries many requests on one
connection. Rejected: a batch request with a list of instances (a new
endpoint, a new client-supplied list to bound, and head-of-line blocking).

### 6. Inside a render again, `Defer` is `Component`

A render context gets a flag set by the shard endpoint
(`render.Context.ShardRender`). When it is set,
`Defer` renders like `Component` and writes the ordinary marker. Reasons: the
request is already off the page's critical path; a deferred nested shard would
otherwise flash its fallback over loaded content on every render of its
parent and then load again; deferred content that defers again would make a
waterfall. In a page render, `Defer` defers at any depth, inside shards
placed with `Component` too.

The fallback is still rendered in a render again, into nothing, before the
content (review finding): on the page it uses up signal identities and shard
instance numbers of the enclosing scope, so without it a signal or shard after
the deferred shard would get another identity in the enclosing shard's render
again and take a value sent for another signal. Authors keep full freedom in a
fallback; the cost is that its work runs on every render again of the
enclosing shard. Rejected: refusing state and shards in a fallback inside a
shard (a rule authors would meet only inside shards).

### 7. Failures

A failed load (network, 500, a refused 400 or 413) keeps the fallback,
reports once in the console as any shard failure, and sets the shard's
failure state as `add-pending-state` defines it (`results.Failed()`); while
the load is under way `results.Pending()` is true. There is no automatic
retry: the next change of a signal argument or a `Refresh()`
(`add-shard-refresh`) sends the request again. A redirect answer follows
`add-redirects` (the page is replaced). A status set by the component
(`ui.NotFound`) is ignored, as on every render again: the page's status was
sent with the page.

### 8. Without JavaScript

The fallback stays. The documentation asks for a fallback that stands on its
own (a short text, or a link to a page that renders the part inline).
Rejected: rendering the shard inside a `noscript` element in the page (the
server would do the slow work for everyone, defeating `Defer`); a query
parameter that turns deferring off (a second page mode to test and secure).

### 9. Navigation and the cache of fetched pages

A prefetched or cached page holds the fallback; showing it binds it and
loads the deferred shards. A deferred load is part of showing a page and
changes nothing on the server's side that a page fetch would not, so it does
not empty the cache of fetched pages; procedure calls and renders again still
do. `boot` gives `start` the unwrapped `fetch` for deferred loads
(`options.loadFetch`, `ctx.loadFetch`; without it a load uses `fetch`). A
navigation away disposes the page's owner, which aborts loads under way.

### 10. Tests

Go: the deferred marker form against the shared table; the component not
called in the page render; the fallback's `State` in the enclosing scope;
`Defer` inside a render again writes the ordinary marker and the content;
instance numbering equal to `Component`'s. Node (fake `fetch`): one request
per deferred shard after binding, in document order; content shown in place
of the fallback; fallback's bindings released; failure keeps the fallback and
reports once; a signal change during the load supersedes it; navigation in
place loads; the load does not call `forgetPages`, a render again does; an
older-runtime simulation (marker without `defer` support) keeps the fallback.
Headless Chrome: the example page shows the fallback first and the content
after; reached by navigation in place it loads too; a failing shard keeps its
fallback.

### 11. Where the code lives (as built)

`browser/runtime.js` and `browser/wire.js` are over 600 lines, so the new
browser code is in modules of its own: `browser/shardMarker.js` reads the
start comment's fields (name, instance, words, payload text) by the rule of
`browser/testdata/shards.json`, and `browser/shardSchedule.js` decides when an
instance sends (the load at binding here; debounce, polling and lazy loading
in `add-shard-options`). `bindShard` calls both. On the server `Defer` is in
`ui/sharddefer.go`; `placeShard` takes the marker's words and whether to render
the fallback, and `render.ShardComments` writes the words.

## Risks / Trade-offs

- [No content for crawlers and without JavaScript] → Documented: defer only
  what a page can be read without.
- [Many deferred shards, many requests] → One per shard, parallel; HTTP/1.1
  queues beyond six. Accepted.
- [Layout shift] The content may differ in size from the fallback. → The
  fallback is the author's; documented.
- [Older runtime] Keeps the fallback forever on a page of a newer build. →
  Navigation already loads a page of another build as a document.

## Migration Plan

Additive. Rollback: `Defer` renders like `Component`.

## Open Questions

All **decided** as recommended (project owner, 2026-12-12).

1. **Name: `Defer`, `Lazy` or `Later`?** Decided: `Defer`; it says that
   the work moves to later, and pairs with `Component`. Affects "Deferred
   placement".
2. **Fallback last, or first?** Decided: last, after the arguments, so
   `Component(q)` becomes `Defer(q, Skeleton())`. Affects "Deferred
   placement".
3. **One request each, or batched?** Decided: one each (decision 5).
   Affects "One request per deferred shard".
4. **`Defer` inside a render again: in place, or still deferred?**
   Decided: in place (decision 6). Affects "Defer inside a render again".
5. **Without JavaScript: fallback stays, or a way to the full page?**
   Decided: the fallback stays; the author may put a link in it.
   Affects "Deferred shards without JavaScript".
6. **Does a deferred load empty the cache of fetched pages?** Decided: no
   (decision 9). Affects "Requests that empty the cache of fetched pages".
7. **Retry a failed load automatically?** Decided: no; a signal change
   or `Refresh()` retries. Affects "A deferred load that fails".

# Proposal

## Why

A component that shows server data has two ways today: the page or layout
reads it in Go and passes it down, or a shard renders the markup again on the
server. Neither lets a reactive expression follow server data that depends on
browser state (a page number, a cart) without a shard per place. SvelteKit's
remote `query`, Next.js server components and Nuxt's `useFetch` give a
component a typed server read that the client follows.

## What Changes

- A **resource** is a named server function with typed arguments and a typed
  result, declared like a procedure: `ui.NewResource0..3(name, fn,
  opts...)`, `fn func(cx *ui.Cx, a A) (T, error)`. It is what SvelteKit
  calls a query (the name `Resource` avoids a clash with URL state).
- A template reads it with `q.Get(ctx, args...)`, which returns `T`. On the
  server `Get` runs the function inline, once per render for the same
  arguments, behind the placement rule of guarded shards and forms; a
  failure ends the render as `ui.Fail`/`ui.Redirect` do.
- A resource only reads: emits, refreshes, cookies, flashes and sessions
  panic in its function, inline and on the wire alike.
- `POST /_templstack/resource/NAME` answers batches of up to 32 argument
  sets, with every check of a procedure call and the resource's
  middleware; one item per set (`[TYPE, VALUE]` or `[STATUS]`).
- A page carries a result (table member `r`) only when a browser consumer (a
  marker or block payload) captures the resource; a server-only read embeds
  nothing.
- `cx.Refresh` takes shards and resources (`ui.Refreshable`); a refreshed
  resource is named in `X-Templstack-Resources`.
- Later commits of this change: the translator and generator (reactive
  reads, capture code `q`), the browser cache, batching and `notYet`, the
  example and docs, and resources in a single-flight answer.
- Test helpers: `Client.Resource`, `uitest.Embedded`, `Answer.Refreshes` of
  a resource.

## Capabilities

### New Capabilities

- `resources`: declaring and reading resources, the read-only rule, the
  endpoint, embedding, refresh, the browser's cache and the test helpers.

### Modified Capabilities

- `procedures`: names unique across procedures, streams and resources;
  `cx.Refresh` takes `ui.Refreshable` and names resources in their own
  header.

## Impact

- `ui`: `resource.go`, `resourceinline.go`, `resourceserve.go`;
  `Refreshable`; read-only checks in `cookie.go`, `flash.go`, `session.go`,
  `cx.go`, `emit.go`, `shardrefresh.go`; `checkPlacementOf`; page and shard
  renders stop at a resource's failure (`stoppable`).
- `internal/render`: `resourceresult.go` (memo, `ResourceOf`, member `r`),
  payload entry, table reader.
- Later: `internal/transpile`, `internal/templgen`, `browser/resource.js`
  and the runtime, `examples/resources`, docs.

# Proposal

## Why

A security audit found that authentication written in a page function or a
layout does not cover procedures (`POST /_templstack/call/NAME`) and shards
(`POST /_templstack/shard/NAME`): the browser reaches them directly, without
the page, its layouts or the routes. Endpoints in the same directory are not
covered either, and a path that names no page renders the directory's error
page inside its layouts without any check. An application has no one place
to say "everything below `admin/` requires a signed-in administrator".

## What Changes

- A new directive, `//templstack:middleware`, above a function
  `func Name(next http.Handler) http.Handler` in a package of the route tree.
  It applies to everything served for that directory and the directories
  below it: pages, error pages, endpoints, paths below it that name no page,
  and the procedures and shards created by code of those packages. Outer
  directories run first. One per directory. A group's middleware covers the
  group's pages without adding a URL segment.
- Procedures and shards are served behind the middleware of the directory
  whose package created them, wherever `ui.Assets()` is mounted. The
  generator registers, for each directory under a middleware, its package
  and its chain; the program finds the package of the code that created
  each procedure and shard. Two chains for one procedure or shard panic at
  start-up.
- A shard that a page places SHALL have run its middleware: a page whose
  request did not pass through the shard's middleware fails to render
  instead of showing the shard's content.
- A redirect that middleware answers (`http.Redirect`) to a procedure call, a
  shard request or a page fetched for navigation in place reaches the
  browser as the redirect answer of `add-redirects` (204 with
  `X-Templstack-Redirect`), checked by its destination rule. A signed-out
  visitor who clicks an admin button lands on the sign-in page.
- Request values: middleware passes values with `context.WithValue` on the
  request it hands on. Pages, layouts, error pages, components
  (`ctx`, `ui.Request(ctx)`), procedures (`cx.Context()`, `cx.Request()`) and
  shards rendered again all see that request. No new API.
- Order with what exists: the clean-path redirect and the browser files come
  first and are never behind middleware; an endpoint's cross-origin
  protection runs before its middleware; the request checks of procedures
  and shards run before theirs.
- A tree without the directive generates a byte-identical handler.

Not in this change: an option to put a procedure or shard declared outside a
route tree behind middleware (open question), an error hook told of every
failed render, procedure and shard (a separate change), a guard shape other
than `func(http.Handler) http.Handler`, sessions or a sign-in helper.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `routing`: the middleware directive, its form and placement, order, groups,
  endpoints, paths that name no page, the generated handler, redirects to a
  page fetched in place, request values.
- `procedures`: procedures served behind the middleware of their package,
  order with the request checks, the redirect answer, request values.
- `shards`: shards served behind the middleware of their package, placing a
  guarded shard, the redirect answer, request values.
- `page-rendering`: the request a render sees carries the values middleware
  set.

## Impact

- Code: `internal/routes` (`discover.go`, `signature.go`, a new
  `emit_middleware.go`; small hooks in `emit.go` and `emit_error.go`),
  `ui/gen/gen.go`, `ui/internal/link`, `ui` (a new `middleware.go`;
  `proc.go`, `shard.go`, `call.go`, `shardserve.go`), golden route trees,
  `examples/hello` (an `admin/` directory).
- Docs: `docs/routing.md`, `docs/server.md`, `docs/shards.md`,
  `docs/security.md`, `docs/reference.md`.
- Depends on `add-redirects` (the 204 redirect answer and the destination
  rule); builds after it.
- Compatibility: additive. Generated handlers of trees without the directive
  are unchanged; nothing changes for programs that do not use it.

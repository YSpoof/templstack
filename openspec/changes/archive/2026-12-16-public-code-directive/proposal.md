# Proposal

## Why

Middleware at the root of a tree that refuses no one (a logger, one that
resolves the visitor for public pages too, one that sets headers) puts every
package of the tree behind it: every page's code leaves the public
`exprs.js` for the root's module, and every document load of every visitor
makes a conditional request for it, which runs that middleware again. A
middleware also has no way to tell a code request from a page or call, so it
cannot skip side effects (a `Clear-Site-Data`, a token refresh, `no-store`)
for a script fetch.

## What Changes

- `//templstack:middleware publiccode` marks a middleware that guards no
  browser code. It runs where it ran before, for every request, also before
  the code modules of guarded directories below it. The code of the packages
  at or below its directory, down to a deeper directory whose middleware
  guards code, is grouped as if it had no middleware: it is in `exprs.js`,
  has no module, no page names or preloads one, and the render rule of
  guarded code does not apply to it.
- A guarded directory below a `publiccode` one is its own group; its module
  is served through the whole chain from the root, the `publiccode`
  middleware included.
- The generator refuses `publiccode` below a middleware that guards code, so
  the word can neither deceive its author nor weaken the guard above.
- The generated handler registers such a directory with
  `gen.PublicCodeChain` (the arguments of `gen.Chain`); a handler generated
  before calls only `gen.Chain` and serves as it did.
- `ui.CodeRequest(r)` reports a GET or HEAD of a code module's address, by the
  router's own test, for a middleware to skip side effects, never to decide
  access.
- `examples/middleware` marks its root logger `publiccode`: a document load
  of `/` makes no module request.

## Capabilities

### Modified Capabilities

- `guarded-code`: grouping skips `publiccode` middleware; code requests are
  recognizable.
- `routing`: the middleware directive takes the word `publiccode`, refused
  below a middleware that guards code.

## Impact

- `ui/code.go`, `ui/middleware.go`, `ui/assets.go`, `ui/gen`,
  `ui/internal/link`; `internal/routes` (discover, check, emit_middleware);
  `docs/middleware.md`; `examples/middleware`.

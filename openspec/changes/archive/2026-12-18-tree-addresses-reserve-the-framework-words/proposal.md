# Proposal

## Why

A second review of `pages-alike-in-group-directories` found that an
endpoint behind middleware was checked for the framework's words before its
chain and one behind none was not, that the endpoint's own answer got
`Cache-Control: no-store` from those checks, that `templstackAnswer` wrote
nothing when no method found a route, and missing tests and docs.

## What Changes

- Every address of a route tree reserves `_form`, `_upload` and
  `X-Templstack-Data`: a request that carries one is checked before any
  chain, at an endpoint with or without middleware too; an endpoint's own
  answer keeps its own cache headers.
- `templstackAnswer` falls back to the tree's not-found path.
- Docs: the reserved words, a wrong method's pattern, `RouteProtect` inside
  the chain, `gen.Behind` with a nil chain.

## Impact

`ui/middleware.go`, `ui/formserve.go`, `internal/routes/emit.go`, every
generated tree, `ui/gen/gen.go`, `docs/routing.md`, `docs/middleware.md`.

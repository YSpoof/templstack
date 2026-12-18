# Proposal

## Why

A security review of `pages-answer-alike-behind-a-guard` found that the
308 and the 405 of a page ran behind the chain a path that names no page
picks from its address, which is not the page's for a page of a group, and
that its middleware saw no pattern and no path values. It also found that an
endpoint's cross-origin 403 came before its guard, so a cross-site request
told an endpoint from nothing, that a body of a method a page does not take
reached its chain unbounded, and that `ui.ErrorPage` outside a tree's
`Handler()` became silent.

## What Changes

- The route handler serves the 308 of a page's other form and the 405 of a
  method a route does not take through its mux, under a method the route
  takes, marked with `gen.RouteAnswer`: the route's own chain (`Behind`, now
  around every route, with a nil chain for none) runs with the request's
  method, pattern and path values, then the answer.
- `RouteProtect` sits inside `Behind`; an endpoint behind middleware gets
  the checks of a page's `POST` before its chain, as a path that names no
  page does; a path that names no page answers as `ui.ErrorPage(w, r, 404)`
  does (the plain 404 where no page is read).
- The body of a page's request, of a path's that names no page and of a
  route handler's own answer is bounded at 1 MiB before the chain.
- `ui.ErrorPage` without a request record logs once at WARN.
- The "answers alike" material of `docs/security.md` moves to
  `docs/securityanswers.md`.

## Impact

`internal/routes/emit.go`, `emit_middleware.go`, every generated tree,
`ui/route.go`, `ui/middleware.go`, `ui/formserve.go`, `ui/errorpage.go`,
`ui/gen/gen.go`, docs.

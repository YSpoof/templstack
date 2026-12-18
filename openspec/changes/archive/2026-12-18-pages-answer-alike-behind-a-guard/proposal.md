# Proposal

## Why

An application's own test of `names-answer-alike` found one oracle left, of
pages: under a directory whose guard answers 404, a malformed or cross-site
form post, page data request or upload hook got its 415, 403, 412 or 400
before any middleware at a page, and the guard's 404 at a path that names no
page. So did a `POST` without `_form` (405 before the chain), `PUT`,
`DELETE`, `PATCH` and `OPTIONS` (the mux's 405), the other form of a page's
address (308 before the chain), and a view navigation the guard refuses with
`ui.ErrorPage` (the page in place against a plain 404): an anonymous visitor
could tell which addresses under a hidden directory are pages. Applications
also unit-test a guard on a request built by hand, where `ui.ErrorPage`
panicked.

## What Changes

- The checks of a `POST` that read no application code (form submission,
  upload hook, page data request) run before any middleware alike at a page
  and at a path that names no page; a page data request is screened by the
  tree's mode, not the route's.
- The generated handler answers the 307 to another spelling first, for every
  path; the 308 to a page's other form and the mux's 405 come behind the
  middleware of a path that names no page, through the new `gen.RouteAnswer`.
  A `POST` without `_form` gets its 405 behind the page's middleware. A
  handler generated before keeps compiling and answering as before.
- `ui.ErrorPage` answers a page data request shaped as a view navigation with
  the page in place wherever its route has no view, a path that names no page
  included; on a request the framework does not serve it answers the plain
  status instead of panicking.
- Docs: a header the application's own middleware changes on every answer
  tells a refused name from an unknown one; `PastGuards`'s end-of-test check
  never fires in a tree with root middleware.

## Impact

`ui/route.go`, `ui/middleware.go`, `ui/formserve.go`, `ui/pagedata.go`,
`ui/errorpage.go`, `ui/gen/gen.go`, `ui/internal/link/link.go`,
`internal/routes/emit.go`, every generated tree, `docs/security.md`,
`docs/middleware.md`, `docs/routing.md`, `docs/forms.md`,
`docs/testingguards.md`. `pages.js` still lists every page pattern.

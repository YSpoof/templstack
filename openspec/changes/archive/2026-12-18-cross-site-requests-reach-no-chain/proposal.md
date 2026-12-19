# Proposal

## Why

An application ran its own property test on `pages-answer-alike-behind-a-guard`
and found a side effect: the cross-origin refusal of a hand-written endpoint
had moved inside the directory's chain, so a root middleware that refreshes
session tokens ran for a cross-site `POST` before the 403, spent the refresh
token and set a cookie on the 403. It also found one pair still apart: under
a guard that redirects to its sign-in page, a view navigation to a page got
the redirect answer with `X-Templstack-Page` and `Vary`, one to a path that
names no page got neither.

## What Changes

- The cross-origin check of `http.CrossOriginProtection` runs in `behind`
  before any chain, for every address of a route tree: a page, a path that
  names no page, an endpoint. One writer answers the 403. An endpoint marked
  `open` keeps taking another site's request for a method it lists through
  its chain; `behind` knows it by the `RouteProtect` wrapper, which every
  generation puts on the endpoints not marked open, so generated code is
  unchanged and old generated code is protected alike.
- A chain's redirect to a view navigation becomes the redirect answer with
  the page header whether the address names a page or not, and an endpoint
  takes back the `Cache-Control` the screen set only for its own answer, so
  a guard's 401 or redirect answers alike everywhere.
- `docs/securityanswers.md` states the price of an open endpoint and two
  lessons on what stays the application's.

## Impact

`ui/middleware.go`, `ui/route.go`, `ui/gen/gen.go` (comments),
`internal/routes/emit.go` (a comment), the fixture `ui/uitest/internal/refresh`,
`docs/securityanswers.md`, `docs/middleware.md`, `docs/routing.md`.

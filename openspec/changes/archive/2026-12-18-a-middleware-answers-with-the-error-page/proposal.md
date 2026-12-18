# Proposal

## Why

A directory's middleware had no public way to answer with the tree's error
page. A plain `http.Error` is not a page: a navigation in place loads the
document after it, one more request, and a view navigation turns the page's
view off and sends two more. The only form that showed the error page in place
was indirect: a value in the context that a layout answers with `@ui.Fail`.

## What Changes

- `ui.ErrorPage(w, r, status)`, called by a middleware instead of `next`,
  answers with the error page of the middleware's directory, or the nearest
  above it, inside the layouts above it, as a page there failing with the
  status answers: the document, the page in place for a navigation in place
  and for a view navigation (no read runs). A request that reads no page gets
  the plain status. Never a layout or error page of a directory below the
  calling middleware's, whose middleware has not run.
- The generated handler wraps each directory's chain in
  `gen.ChainErrorPages`, with the error pages that serve the directory, and
  writes the root's in `TreeSpec.ErrorPages`. A chain of a handler generated
  before answers the plain status and logs once that the tree is to be
  generated again.

## Impact

`ui/errorpage.go`, `ui/middleware.go` (a chain's target records the chain),
`ui/internal/link` (`Middleware.ErrorPages`, `TreeSpec.ErrorPages`),
`ui/gen` (`ChainErrorPages`), `internal/routes` (the chain lines and the
TreeSpec line), every generated route handler, `docs/middleware.md`.

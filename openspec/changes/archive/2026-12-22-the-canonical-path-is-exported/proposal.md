# Proposal

## Why

A router of the application's own that matches the raw path, and has no
`http.ServeMux`, falls back to the route tree for the paths the tree owns. It
has to tell a request in its canonical spelling, which the tree answers as it
is, from one the tree redirects, or the tree's 307 answers for a path the
other router owns (`/%61ssets/x.js` to `/assets/x.js`). `ui.CanonicalPath(r)`
exports the path that the generated Handler and `ui.Rules` redirect to, so no
application keeps a copy of the rules of "Clean paths first". Its tests
(`ui/canonicalpath_test.go`) and the fallback example
(`examples/routing/legacy.go`, `TestLegacy`) were built with no change of
their own. No behaviour is changed here.

## What Changes

- `routing` ADDED "The canonical path is exported": `ui.CanonicalPath(r)`,
  its result for each spelling, for a canonical path, for the request target
  `*`, for an empty path, and for a URL a caller built; it never panics for a
  request with a URL.
- `routing` ADDED "Rules redirects to the canonical path": `ui.Rules`
  redirects exactly when the path is not empty and `ui.CanonicalPath(r)`
  differs from the escaped path.
- `routing` ADDED "The tree is the fallback of a raw-path router": `Serves(r)`
  and `ui.CanonicalPath(r)` decide which of the tree and the other handler
  gets a request (`examples/routing/legacy.go`).

## Impact

Specification only: no code, no docs, no tests are changed here.

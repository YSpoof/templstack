# Proposal

## Why

- The development check of a first load rendered a page's view with URL state
  that did not start from the page's query, so a page that binds a control to
  `Query` reported a difference (or none) that the browser would not make.
  Coherence pages did not bind every control kind to URL state, storage
  signals, a snapshot or a state from an expression.
- An application could not list its resources to assert that each refuses an
  anonymous visitor: a test knew only the ones it named.
- A page that gives `nil` to a component's optional `*string` parameter in a
  view needed its generated JavaScript pinned.

## What Changes

- The first-load check renders the view with the page's query: URL state
  starts from it, as the server's render did.
- The coherence suite has pages that bind every control kind to URL state,
  storage signals, a snapshot and states from expressions.
- `uitest.Client.Resources()` lists the resources a handler serves
  (`uitest.ResourceInfo`: `Name`, `Args`, `Live`, `ZeroArgs()`);
  `Client.ResourceByName(name, args...)` reads one by name as `Resource` does.
- `nil` given to a component's `*string` parameter in a view is `null`: stated
  already by "An optional string parameter in a view"; this change adds the
  tests that prove it.

## Impact

`browser/blockPage.js` (`checkPage`), `ui/resourcelist.go`,
`ui/uitest/resources.go`, `ui/internal/link/link.go`, `internal/templgen`
(`isOptionalString`, `blockcalls.go`). Generated files change only in tests'
goldens and the coherence pages.

# Proposal

## Why

A branch was built without a change of its own. The runtime sends a prefetch
of a view navigation ahead of the click (`X-Templstack-Prefetch: 1`), and the
server declines one that would consume a flash with a `204` that carries no
build, so the runtime drops it and the click fetches the page. `uitest` could
send none of this, and could not tell that decline from the short answer that
loads a document. Its `LoadsDocument` also took a `204` whose body leaked page
content for the short answer, which a real connection hides by dropping a
`204`'s body but the test client's recorder keeps.

## What Changes

- `test-helpers` ADDED "Prefetching a view navigation":
  `Client.PrefetchView(from, path, reads...)` sends `ViewNavigate`'s request
  plus `X-Templstack-Prefetch: 1` and consumes nothing; the answer is what
  `ViewNavigate`'s is (the frame document, `Item(i)` included);
  `Answer.NotFetchedAhead()` reports the server's decline, the `204` with no
  build, no redirect and no body, which a page that would show a flash gets,
  the flash surviving for the next real navigation; a nil `from` or a path
  that is no path fails the test.
- `test-helpers` MODIFIED "Navigating in place from a page on screen":
  `LoadsDocument()` requires the body empty (a `204` with the build and a
  body is no short answer: the leak shows), and the `204` of no page it is
  false for is the prefetch's decline, which `uitest` now can send.
- Documentation only (no requirement): `docs/securityanswers.md` gained the
  paragraph "an application's own not-found written outside the tree never
  equals a refusal inside it": the root middleware's cookie writes, the
  development-mode host refusal, the canonical-spelling redirects and the 405
  answers all happen inside and differ, so a name is hidden inside the tree
  with a guard that answers `ui.ErrorPage`.

## Impact

`ui/uitest/viewnavigate.go` (`PrefetchView`, `viewRequest`, `LoadsDocument`,
`NotFetchedAhead`), `ui/uitest/exported_test.go`, `docs/testing.md`,
`docs/securityanswers.md`. Specification only: no code is changed here.

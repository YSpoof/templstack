# Tasks

## 1. LoadsDocument

- [x] 1.1 `LoadsDocument()` is true for a `204` with the build, no redirect and an empty body only (`ui/uitest` `TestLoadsDocument`)
- [x] 1.2 A page leaked into the short answer, which the recorder keeps, does not load as a document (`ui/uitest` `TestLoadsDocumentNeedsEmptyBody`)

## 2. PrefetchView and NotFetchedAhead

- [x] 2.1 `PrefetchView` sends the view navigation plus `X-Templstack-Prefetch: 1` and answers the frame document with its items (`ui/uitest` `TestPrefetchView`)
- [x] 2.2 A nil `from` and a path that is no path fail the test (`TestPrefetchView`)
- [x] 2.3 A page that would show a flash answers `NotFetchedAhead()`, the flash survives, and the next real navigation shows the page (`TestPrefetchViewNotFetchedAhead`)
- [x] 2.4 `NotFetchedAhead()` is true for the `204` with no build, no redirect and no body only (`TestNotFetchedAhead`)
- [x] 2.5 `PrefetchView` and `NotFetchedAhead` are exported (`TestExportedNames`)

## 3. Docs

- [x] 3.1 `docs/testing.md` says the same: no test, read against the code
- [x] 3.2 `docs/securityanswers.md` (near "An application's own not-found written outside the tree") holds the paragraph that such a not-found never equals a refusal inside the tree: no requirement, no test of its own

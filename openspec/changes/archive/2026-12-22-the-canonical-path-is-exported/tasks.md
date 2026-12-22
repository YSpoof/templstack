# Tasks

## 1. The canonical path

- [x] 1.1 `ui.CanonicalPath` gives the escaped path of the 307 for each spelling of `browser/testdata/canonical.json` and the rows beside it, the query never in it, and the same path as the generated handler's `Location` (`ui` `TestCanonicalPath`)
- [x] 1.2 It gives the request's own escaped path for a canonical spelling, neither the generated handler nor `ui.Rules` redirecting it, and gives the request target `*` unchanged (`TestCanonicalPath`)
- [x] 1.3 It gives `/` for a request without a path, which `ui.Rules` hands on (`TestCanonicalPath`; `examples/routing` `TestLegacy`, the absolute-form row)
- [x] 1.4 It never panics for a request with a URL, malformed path or raw path included, reads the escaped path of the URL as left, and panics for a request without a URL (`ui` `TestCanonicalPathNoPanic`)
- [x] 1.5 It is an exported name of `ui` (`ui` `TestExportedNames`)

## 2. Rules

- [x] 2.1 `ui.Rules` answers the 307 to `ui.CanonicalPath(r)` plus the query where it differs from the escaped path, and no other 307 to another path (`TestCanonicalPath`, handler `ui.Rules`)
- [x] 2.2 `ui.Rules` hands a request without a path on untouched (`TestCanonicalPath`, handler `ui.Rules`)

## 3. The tree beside a raw-path router

- [x] 3.1 A path the tree has goes to the tree, a spelling of it that redirects gets the tree's redirect, also under the other handler's prefix (`examples/routing` `TestLegacy`)
- [x] 3.2 The other handler's own paths, in any spelling, and any method but GET or HEAD for a path neither has, go to the other handler untouched (`TestLegacy`)
- [x] 3.3 A GET or HEAD in its canonical spelling that neither has gets the tree's error page (`TestLegacy`)

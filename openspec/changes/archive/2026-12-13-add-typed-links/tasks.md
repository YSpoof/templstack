# Tasks

Every command runs through `scripts/test.sh`. Verification after each group:
`PKGS="./internal/routes/... ./internal/templgen/... ./cmd/templstack/..." scripts/test.sh -count=1`.

## 1. Discovery and checks

- [x] 1.1 Read `//templstack:links` above the package clause and refuse it with arguments, below the package clause, in the root, twice in a tree, beside a marked function or a directory parameter; verify with the error tree `internal/routes/testdata/errors/links`
- [x] 1.2 Name every link from the page's place and function, refuse collisions (naming both pages), names that are not exported identifiers and reserved names in the links package; verify with the error tree `linknames`
- [x] 1.3 Decide for each named parameter type whether the links file imports it or takes it through a type parameter, and refuse a type whose package reaches the links package through imports (tree syntax and `Config.Imports`); verify with the error tree `linkcycle` and a `Config.Imports` test in `routes_test.go`

## 2. Emission

- [x] 2.1 Write `links_templstack.go`: header, imports, one function per page and `GET` endpoint with parameters in URL order, escaping, panics with doc comments, helpers only when used, `go/format`; verify with the golden trees `linked` and `linkroot` (type-checked with the tree) and an unchanged diff of every other golden file
- [x] 2.2 Serve every link with sample values through the tree's own `Handler()` and compare the parameters that arrive, including spaces, `%`, `?`, `#` and non-ASCII letters, and test each panic; verify with `internal/routes/handlertest` `TestLinks` and `TestLinkPanics`

## 3. Command

- [x] 3.1 Return the links file from `internal/templgen` (`Links`, `LinksPackage`), with the imports of module packages outside the tree, and include it in the check of a links package with templates; verify with the `cmd/templstack` tests of 3.2, which run it (`TestLinksFreshClone`, `TestLinksInTemplate`, `TestLinksTypeWithoutMarshalText`, `TestLinksCycleOutsideTree`)
- [x] 3.2 Write the file with the tree in `templstack generate`, check importers against it on a fresh clone, remove a stale generated one and keep a hand-written one, and ignore it in `templstack dev`; verify with `cmd/templstack` tests (`links_test.go`)

## 4. Documentation

- [x] 4.1 Add the section "Typed links" to `docs/routing.md` and the directive to `docs/reference.md`; verify each example against the golden tree `linked`
- [x] 4.2 Run the full `scripts/test.sh -count=1`; verify it passes. Passed with the example on typed links (`examples/hello/links`, `links_test.go`: every link the pages render is served)

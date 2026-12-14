# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Requires the changes `add-routing` and
`add-navigation`. Implementation in `internal/routes` is in progress.

## 1. Error page

- [x] 1.1 Discover `//templstack:error` with `status int`, choose the nearest going up the tree, render it inside its layouts for 404 and for a failed render (500, no detail), fall back to the plain 500 when it fails, send the page header, and refuse `//templstack:notfound` with an error naming `//templstack:error`; verify with golden files and `httptest` tests for each scenario of "Error page", "The nearest error page", "An error page that fails" and "Not found inside a page" (`ui/route.go`, `ui/route_test.go`, `internal/routes/emit_error.go`, `testdata/errors/notfound`, `testdata/golden/errorpages`, `noerror`, `brokenerror`, `handlertest` `TestErrorPages` and `TestFailingErrorPage`)

## 2. Parameter forms

- [x] 2.1 Add rest parameters (`[]string`, last and once, segments decoded one by one) and optional parameters (last pointer, not with a rest parameter); verify with golden files, `httptest` tests and one error test per refused form (`internal/routes/testdata/errors/tails`, `testdata/golden/tails`, `handlertest` `TestTails`)
- [x] 2.2 Add typed parameters through `encoding.TextUnmarshaler`, with a refused value naming no page and no other route tried, and `int` kept canonical; verify with `httptest` tests for each scenario of "Typed parameters" (`testdata/errors/typed`, `testdata/golden/typed`, `handlertest` `TestTyped`, `routes_test.go` `TestTypeWithoutTextUnmarshaler`)

## 3. Groups and layout escapes

- [x] 3.1 Add `//templstack:group` (no URL segment, layout and error page kept, conflicts reported) and the words `root` and `bare` on `//templstack:page` and `//templstack:layout`; verify with golden files and `httptest` tests for each scenario of "Groups" and "Breaking out of layouts" (`testdata/errors/groups`, `testdata/golden/groups`, `handlertest` `TestGroups`)

- [x] 3.2 Verify `//templstack:group` in the doc comment of a package clause of a `.templ` file (unverified; the directive is tested in Go files only); verify with a generation test over a template-only group directory (`cmd/templstack/route_forms_test.go` `TestGroupInTemplate` and the `internal/routes` goldens)

## 4. Endpoints

- [x] 4.1 Add `//templstack:handler` with URL and parameters like a page's, no layouts, an optional method list with 405 and `Allow`, a plain 404 for a parameter that does not parse, never in the page list, and a conflict with a page on one path; verify with golden files and `httptest` tests for each scenario of "Endpoints" and "Endpoint methods" (`testdata/errors/handlers`, `testdata/golden/endpoints`, `handlertest` `TestEndpoints`)

## 5. Page list and browser matcher

- [x] 5.1 Register both paths of an optional parameter and `/files/{...}` for a rest parameter; verify with golden files and `ui/pages_test.go` cases (`ui/pages_test.go` `TestPagesRest`, `handlertest` `TestPageListMatchesTheHandler`)
- [x] 5.2 Match `/{...}` patterns in the browser's matcher; verify with `node --test` cases for each scenario of "Rest patterns in the page list" and a page-match case against the generated handler

- [x] 5.3 Give the typed-parameter error a better position than the generated file's, in the template or Go file that declares the page (planned); verify with an error test that names the declaring file and line (`cmd/templstack/route_forms_test.go` (a type without `UnmarshalText` on its pointer, and a value receiver, at the parameter))

- [x] 5.4 Apply the review of the route forms: cross-origin protection and `open` for endpoints, error pages that fall back up the tree with status 404 kept for unknown paths, `!` entries for handlers under page patterns, paths judged as escaped with `.` and `..` values naming no page, parameter types from packages whose name differs from the path, a conflict for directories with one URL and different chains, and the rest-with-optional error at the parameter (being implemented); verify with golden trees and `httptest` tests for each scenario of the new and changed requirements (`internal/routes/**` with the golden trees `realui`, `dotted`, `fallback` and the error trees `handlers` and `sharedurl`, `ui/route.go`, `ui/pages.go`, `handlertest` `TestCrossOrigin`, `TestErrorPageFallsBack`, `TestDottedNames`)

## 6. Example and documentation

- [x] 6.1 Add to `examples/hello` an error page, a rest parameter, an optional parameter, a typed parameter, a group with a layout, a bare page and an endpoint; verify with `httptest` tests of `Handler()` for each and an end-to-end step that follows a link into the group and one to a failing page (`examples/hello` has the error page, a rest page (`files.templ`), an optional page (`docs.templ`), a typed parameter, a group (`info`), a bare page (`print.templ`) and an endpoint (`posts/feed.go`), with `routes_test.go` and the browser test)
- [x] 6.2 Document the new forms and the removal of `//templstack:notfound` in `docs/routing.md`; verify every example matches the example application (`docs/routing.md` has the new forms and the removal of `//templstack:notfound`, checked against the golden trees, commit `de746c2`)

## 7. Integration

- [x] 7.1 Walk the spec files scenario by scenario and confirm each maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines and `openspec validate add-route-forms --strict` passes (walked: 46 scenarios, 42 proven; the clauses without a test are in task 7.2)
- [x] 7.2 Add tests for the clauses that have none: in-place navigation to a page whose render fails, the page header on the empty not-found answer, and the conflict between the root and a group; verify with a test for each (tested now: `ui/walkpage_test.go` (the page header on the empty not-found answer, a failing route page with an error page) and in-place navigation to a failing page (the `/broken` step of `examples/hello/e2e.js`); remains: the root-and-group conflict) (`internal/routes/testdata/errors/` has no root-and-group conflict: `groups` holds two groups giving one URL and `sharedurl` a group beside a directory; remains: a root page against a group page at one URL) (the root-against-group conflict is `internal/routes/testdata/errors/rootgroup`: URL /pricing of a page in the root and of one in group `marketing`)

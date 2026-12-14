# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Requires the change `use-templ`.

## 1. Status in rendering

- [x] 1.1 Add a response status to the render (`ui.NotFound(view)`, read by `ui.Page`); verify with unit tests that the status is 404 and the view is rendered (done for `ui.View`; `use-templ` task 2.1 moves it to `templ.Component`)

## 2. Route discovery and checks

- [x] 2.1 Move discovery in `internal/routes` to templ: source names `name.templ` for generated files, page and not-found signatures without context returning `templ.Component`, layouts without a view parameter, segments of directories without Go files; verify with unit tests over testdata trees covering every scenario of the `routing` spec that concerns mapping, including a page in plain Go
- [x] 2.2 Keep the route errors (two pages in one file, two layouts in one directory, URL conflict, unknown parameter, unsupported parameter type, wrong signature, unexported name below the root) and add an import of the root from a route package and reserved names in the root package; verify with one test per error

## 3. Handler generation

- [x] 3.1 Emit `Handler()` as in design decision 5: clean-path redirect first, browser files before the mux including the prefix without its slash, `ui.Page` with `func(*http.Request) templ.Component`, canonical `int` values, layouts through `ui.Wrap`, not-found page inside the root layout for every method, 405 from the mux; verify with golden files, by type-checking the generated source from memory, and with `httptest` tests of generated handlers in their own package
- [x] 3.2 Add `ui.Wrap(outer, inner templ.Component) templ.Component` rendering `outer` with `inner` as its children; verify with a unit test of nested layouts and of the not-found page inside the root layout
- [x] 3.3 Run route generation from `templstack generate` after template generation: root by `app.templ`, generated Go from memory, route errors at `.templ` positions through templ's source map; verify with command tests that the handler file is written, unchanged on a second run, not written when a route error exists, that a directive above a `templ` block is found, and that an error names the `.templ` line

- [x] 3.4 Make the command write a route tree as a whole or not at all, print each error once, regenerate a tree's routes when run on one of its subdirectories, leave nested modules out of the outer tree and skip Go files excluded by build constraints; verify with command tests for each rule

- [x] 3.5 Hold back packages outside a route tree that import it when the tree is not written, and name them once; verify with a command test for "A route tree not written holds back its importers"

- [x] 3.6 Register the tree's page patterns from the generated `Handler()` with `ui.RegisterPages`, once however often it is called, merged across trees, without the not-found page; verify with golden files and `httptest` tests of `/_templstack/pages.js` for each scenario of "Page list for client navigation"

- [x] 3.7 Add tests for the clauses that have none (being added now): an ignored directory inside a route tree, two pages in one `.templ` file (the position of the error), a nested module that holds a page, and the page list of a program that never calls `Handler()`; verify with unit and `httptest` tests for each (`internal/routes/fromtempl_test.go` (ignored directories, two pages in one template), `cmd/templstack/tree_test.go` (nested module), `handlertest` `TestPageListWithoutHandler`)

## 4. Example and documentation

- [x] 4.1 Restructure `examples/hello` into a route tree with a root layout, a nested layout, a file parameter, a directory parameter and a not-found page; verify with `httptest` tests of `Handler()` for every route, 404 and 405, and extend the end-to-end test to a second page
- [x] 4.2 Write `docs/routing.md` and update `README.md` and `docs/context.md`; verify every example matches the example application (`docs/routing.md` and `README.md` checked against the example and the golden trees, commit `de746c2`)

## 5. Integration

- [x] 5.1 Walk the spec scenario by scenario and confirm each maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines and `openspec validate add-routing --strict` passes (scenario walk done; what remains is under task 3.7)

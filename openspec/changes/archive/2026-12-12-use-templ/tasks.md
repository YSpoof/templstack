# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Never call `go test`, `go run` or `node` directly.

## 1. Dependency and vocabulary

- [x] 1.1 Add `github.com/a-h/templ` at its latest release, pinned (the spike used v0.3.1118), to `go.mod`; record the exception to "standard library only" in `docs/context.md` and `openspec/config.yaml`; verify `scripts/capped.sh go build ./...` exits 0
- [x] 1.2 Add package `github.com/yspoof/templstack/rx` with exactly the names of design decision 2 (`State`, `Signal`, `Text`, `Attr`, `Attrs`, `If`, `Format`, `Event`) and an internal package holding the machinery `rx` and `ui` share; move `Signal`, `If`, `Format` and `Event` out of `ui`; verify with unit tests that the exported set of `rx` is exactly that list and that a test package using `import . "github.com/yspoof/templstack/rx"` builds
- [x] 1.3 Carry the render context in `context.Context`: `ui.Page` stores it, `State(ctx, initial)` reads it and panics naming `ui.Page` without it; verify with unit tests for the scenarios of "State from the component context" and "State outside a page render"
- [x] 1.4 Point the translator and the coherence harness at `rx` names (`rx.Signal`, `rx.If`, `rx.Event`) in place of `ui`; verify `scripts/test.sh` passes with every existing case and rejected entry

## 2. Pages on templ

- [x] 2.1 Change `ui.Page` to take `func(*http.Request) templ.Component`, `ui.Scripts` and `ui.NotFound` to `templ.Component`, render into a buffer and write only on success; remove `ui.View`, `ui.ViewFunc`, `ui.Fail`, `ui.RenderString` and the exported `ui.Writer`; verify with `httptest` tests for "Pages are templ components", "Status from the render" and "Failed render" (error after partial output, panic, error text not sent)

## 3. Marker forms

- [x] 3.1 Add the rewritten forms of each marker (text, attribute, attributes, handler, two-way input) with expression reference and captures, the binding attribute form of design decision 6 and the static forms without binding; verify with unit tests on rendered HTML, including the hostile captured string, a static `Text` without marker and two bindings on one element
- [x] 3.2 Make every marker call that was not rewritten fail the render with a message naming `templstack generate`; verify with a unit test that renders each unrewritten marker
- [x] 3.3 Check reactive attribute names at render (invalid, `on...`, `data-ts-...`, `srcdoc`, `to`, `from`, `values`, `by`); verify with unit tests, one per refused form, that the render fails
- [x] 3.4 Confirm the browser runtime reads the binding attribute form of design decision 6 (committed on `wip/overnight` in `a757949`); verify with `node --test` cases for an SVG `viewBox` binding and a reactive `src`

- [x] 3.5 Create one unpredictable token per render, announce it on the script element, write it into every marker (text, effect and shard comments, binding and two-way attributes) and name it in the shard response header; keep it out of logs and events; verify with unit tests on rendered HTML, a shard response, and a failing render's log

- [x] 3.6 Make `{ On(event, fn)... }` the only handler form: event names checked at generation (standard names with a suggestion for an unknown one, custom names with `-`, `:` or `.`, upper case refused), `On` outside a spread refused, the attribute form and `Do`, `OnEvent`, `OnClick`, `OnInput`, `OnChange` removed with an error that shows the form to write; verify with generator and `rx` tests for each scenario of "Event handler", "Event names" and "One handler form"

- [x] 3.7 Event names by the rules of the reviews: window-only and document-only events refused on an element with the reason, a name with an upper-case letter a custom event kept as written except a standard name in another case (error suggesting the lower-case name), the standard list from the HTML standard's global event handlers including `command`; verify with generator error data for each scenario of "Event names"

- [x] 3.8 Replace `rx.On` with package `github.com/yspoof/templstack/on` (one function per standard element event generated from one list, `on.Event` for custom names with the checks of "Custom events", refused dot import, only a direct spread), move the names for generated code to `github.com/yspoof/templstack/rx/ref`, and write no `value` attribute for `Bind` on a `textarea`; verify with generator error data and goldens for each scenario of "Event handler", "One function per standard event", "Custom events", "One handler form" and "Generated-only names live apart"

- [x] 3.9 Refuse templates whose file names start with `.` or `_` with an error at the file (being implemented); verify with an error test for "Template file names the Go tool ignores" (`internal/templgen/templgen.go`, error data `hidden` and `hiddenalone`, `cmd/templstack/route_names_test.go` for the route tree)

- [x] 3.10 Move the names for generated code of `ui` to `github.com/yspoof/templstack/ui/gen`, pin the exported set of `ui`, and pin the reactive attribute names and the limits that browser and server share with one table each (`ui/gen/gen.go`, `ui/exported_test.go`, `browser/testdata/names.json` and `limits.json` read by `browser/shared.test.mjs`, `internal/render/shared_test.go` and `ui/shared_test.go`); verified by those tests

- [x] 3.11 Carry templ's nonce on the framework's script element (`ui/scripts_test.go` `TestScriptsNonce`), accept only canonical forms in the browser and pin the protocol's header and attribute names in shared tables (`browser/testdata/names.json`, `limits.json`, `protocol.json`, `pagematch.json`, read by `browser/shared.test.mjs`, `internal/render/shared_test.go`, `ui/shared_test.go`); verified by those tests

## 4. Generation

- [x] 4.1 Parse each `.templ` file with templ's parser and generate its Go in memory with the source map; verify with a test that a file without markers gives the same bytes as templ's own generator at the pinned version
- [x] 4.2 Type-check the package from memory with its `.go` files, find marker calls by the called function's package and name (prefixed and dot-imported), translate their arguments, rewrite them as in design decision 4 and append the script registration; verify with golden tests for every marker in both spellings and for a procedure of another package
- [x] 4.3 Wrap every non-constant `float64` product of a reactive expression in a conversion to its type in the emitted Go, using the translator's list of products; verify with a golden test and a test that renders `a*b - c` with `a = 0.1`, `b = 10`, `c = 1` and compares the text with the browser's
- [x] 4.4 Map every error to `file.templ:line:column` through the source map: templ syntax errors, Go type errors, translator rejections, dot-import collisions; verify with one test per scenario of "Errors point into the templ file"
- [x] 4.5 Add the checks of design decision 7 on templ's parse tree (reactive text placement, `data-ts-` attributes, reactive `on...` names, `srcdoc`, animation attributes); verify with one test per scenario of the two requirements
- [x] 4.6 Write each `name_templ.go` only when its bytes changed and nothing for a package with any error; verify with tests for "Repeatable generation" and "Nothing written for a package with an error"

## 5. Command and removal of the old path

- [x] 5.1 Switch `templstack generate [directory...]` to the new generation (directory walk over `.templ` files, exit status); keep route generation working through `internal/routes`; verify with command tests on temporary copies of testdata inside the repository, including two packages and an error in one
- [x] 5.2 Delete `internal/template` and `internal/generate` and every `.templstack` file with its generated Go; verify `scripts/test.sh` passes and `git grep -n '\.templstack\b'` finds no source reference outside `docs/context.md` and archived changes
- [x] 5.3 Generate the directories of one run in import order with an error for a cycle, honor build constraints when reading Go files, and treat a `_templ.go` file without a template beside it and without the generator's header as ordinary Go; verify with command tests for each rule

- [x] 5.4 Order generation by the module's own imports through packages without templates, replace every cached importer of a regenerated package, skip `vendor`, accept cgo packages, name dependents of a failed package once, stop on interrupt, write files through a temporary file and rename, and follow a symbolic link given on the command line but none inside a walk; verify with command tests for each scenario of the seven requirements from "Packages generated in import order" to "Symbolic links"

## 6. Example and end-to-end test

- [x] 6.1 Rewrite `examples/hello` in templ with the prefix-free vocabulary (counter, two-way input, toggle, list, component with children, an SVG `viewBox` binding, a reactive `src`); verify it builds, regenerating changes nothing, and its `httptest` tests pass
- [x] 6.2 Adapt the end-to-end test to the rewritten example and add the SVG and `src` checks; verify `scripts/e2e.sh` passes in headless Chrome

## 7. Documentation

- [x] 7.1 Rewrite `docs/templates.md` for templ with the `rx` names (`State`, `Text`, `Attr`, `on.Click`, no `ui.` prefix in template code) and update `docs/expressions.md`, `README.md` and `docs/context.md`; verify every example in `docs/templates.md` is taken from a test or the example application (`docs/templates.md`, `expressions.md`, `README.md` and `context.md` audited against the example and tests, commits `ed887c7` and `33ac4b6`)

## 8. Planning artifacts of other changes

- [x] 8.1 Withdraw the capabilities `template-language` and `code-generation` from the change `add-first-page` and reword its `page-rendering` for `templ.Component`; verify `openspec validate add-first-page --strict` passes

## 9. Integration

- [x] 9.1 Walk `specs/templ-integration/spec.md` scenario by scenario and confirm each maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines and `openspec validate use-templ --strict` passes (walked: 73 scenarios, 61 proven; the clauses without a test are in task 9.2)
- [x] 9.2 Add tests for the clauses of `templ-integration` that have none: `templ fmt` accepts the template files, one `Attrs` with several pairs rendered, a handler never runs during the server render, the functions of package `on` exclude misspelled and window-only names, a custom event fired in the browser, an import cycle writes nothing, reactive text inside a table cell, the token is absent from the server log of a failed render, and a write that fails before the rename; verify with a test for each (tested now (commit `fca180c`): template files through templ's parser and writer, since templ's formatter is internal at the pinned version, so the test parses and reprints; `Attrs` with several pairs; a handler never runs on the server; package `on` exports exactly the table; table cells; the token absent from the server log (`ui/walkpage_test.go`); remains: a custom event fired in the browser, an import cycle writes nothing, a write that fails before the rename) (remains: a custom event fired in the browser (being added now), an import cycle writes nothing and a write that fails before the rename (not assigned yet)) (all clauses tested now: a custom event fired in the browser (`browser/reactiveE2e.js`, `reactive_e2e_test.go`, commit `f63f545`), an import cycle writes nothing (`cmd/templstack/order_test.go` `TestImportCycle`), a write that fails before the rename (`cmd/templstack/write_test.go` `TestWriteFailureKeepsOldFile`))
- [x] 9.3 Add a hint for the `OnClick`-style names (the compiler's `undefined` plus the form to write, as for `On`); verify with the `oldhandlers` error data (`internal/templgen/events.go` names `on.Click`, `on.Input`, `on.Change` and `on.Event` for the old names; the `oldhandlers` error data)

# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Never call `go test`, `go run` or `node` directly.

Groups 2 and 6 and the parser and generator parts of the others built the
own template language, which the change `use-templ` removes; their
capabilities were withdrawn from this change. The remaining specs describe
pages on templ, which `use-templ` delivers.

## 1. Contracts and scaffolding

- [x] 1.1 Add `internal/template/ast.go` with the syntax tree types of design decision 3; verify the package builds
- [x] 1.2 Change `ui.NewSignal` to take `*ui.Cx`, add `ui.NewCx`, update the coherence harness and `ui` tests; verify `scripts/test.sh` passes
- [x] 1.3 Add the `ui` rendering API of design decision 5 as stubs, and `browser/embed.go` exposing the JavaScript files; verify the module builds
- [x] 1.4 Extend `scripts/test.sh` to run `node --test browser/` under the cap, add `CAP_TASKS` to `scripts/capped.sh` and add `scripts/e2e.sh`; verify `scripts/test.sh` passes

## 2. Template parser

- [x] 2.1 Implement `template.Parse` (Go lexer, markup detection, elements, attributes, text, `{expr}`, `$(expr)`, `{if}`, `{for}`, fragments, doctype, comments, raw text elements) with errors carrying byte offsets; verify with unit tests covering every scenario of the `template-language` spec that concerns syntax, plus error cases

## 3. Server rendering

- [x] 3.1 Implement `Cx`, `Writer`, `View`, `RenderString`, `Fail`, escaping and URL neutralizing; verify with unit tests for the escaping and URL scenarios
- [x] 3.2 Implement the wire format of design decision 7 (`Bind`, `BindAttr`, `On`, signal entries, comment and attribute escaping); verify with unit tests including the hostile string scenario
- [x] 3.3 Implement `RegisterScript`, `Assets` (three modules, `ETag`, 304), `Scripts` and `Page` (500 without partial output on failure or panic); verify with `httptest` unit tests

## 4. Expressions: text form and events

- [x] 4.1 Add `ui.Text` and `$.text` with the float format of the spec; extend the coherence harness to compare the text form of every scalar result and add float boundary values around `1e21` and `1e-6`; verify `scripts/test.sh` passes
- [x] 4.2 Add `ui.Event`, translate its three methods, reject it outside the root literal's parameter; add an event parameter kind to the harness with cases and rejected entries; verify `scripts/test.sh` passes

## 5. Browser runtime

- [x] 5.1 Implement signals, effects, batching and the run limit in `browser/runtime.js`; verify with `node --test` unit tests
- [x] 5.2 Implement start-up from server HTML (markers, payload decoding, signal registry), text, attribute and event bindings, URL neutralizing and failure isolation; verify with `node --test` against the fake document, covering every scenario of the `browser-runtime` spec

## 6. Generator and command

- [x] 6.1 Add in-memory file support to `internal/gosrc`; verify with a unit test that an overlay replaces a file on disk
- [x] 6.2 Implement the two-pass generator of design decision 6 with `//line` directives; verify with golden tests (template in, Go out) and by compiling and rendering generated packages in tests
- [x] 6.3 Implement error reporting with template positions for syntax errors, type errors and rejected reactive expressions; verify with tests for the three scenarios of the `code-generation` spec
- [x] 6.4 Implement `cmd/templstack generate` (directory walk, exit status, no write on error); verify with tests that run the command on temporary copies of testdata inside the repository

## 7. Example and end-to-end test

- [x] 7.1 Write `examples/hello` (counter, two-way input with byte length, toggle, list, component with children) with committed generated files; verify it builds and that regenerating changes nothing
- [x] 7.2 Add the end-to-end test of design decision 11 behind `scripts/e2e.sh`; verify it passes with Google Chrome

## 8. Documentation

- [x] 8.1 Write `docs/templates.md` (syntax, components, attributes, events, generation, serving) and update `docs/expressions.md` for the text form and events; verify every example in `docs/templates.md` is taken from a test or the example application (`docs/templates.md` and `docs/expressions.md` audited against the example and tests)
- [x] 8.2 Update `README.md` and `docs/context.md` (decisions of this change, marking the unreviewed ones) (`README.md` and `docs/context.md` keep the decisions made without the user marked, as unreviewed)

## 9. Integration

- [x] 9.1 Walk the three spec files scenario by scenario and confirm each maps to a test; add any that are missing; verify `scripts/test.sh` and `scripts/e2e.sh` pass (walked: 34 scenarios, 33 proven; partly proven: a script URL in a plain templ `href={ u }` is neutralized by templ itself, with no project test)
- [x] 9.2 Review the full diff, fix blocking findings, verify no source file exceeds 800 lines and `openspec validate add-first-page --strict` passes (every unit was reviewed on its own; a merge-readiness review then read the branch as a whole for leftovers, dead code, structure, consistency, the public surface and hygiene, and its findings were fixed or are tracked in the other changes; the largest source file has 792 lines)

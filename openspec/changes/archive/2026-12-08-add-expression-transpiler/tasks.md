# Tasks

Every command in this list runs through `scripts/test.sh` or
`scripts/capped.sh`. Never call `go test`, `go run` or `node` directly.

## 1. Scaffolding

- [x] 1.1 Create `go.mod` (`module github.com/yspoof/templstack`, `go 1.27`) and `.gitignore`; verify `scripts/capped.sh go build ./...` exits 0
- [x] 1.2 Create `scripts/test.sh` as described in design decision 9 (format check, `node --check`, build and vet under the build cap, tests under the test cap); verify it exits 0 on the empty module and exits non-zero when a deliberately unformatted Go file is added, then remove that file

## 2. Package `ui`

- [x] 2.1 Add `ui/signal.go` with `Signal[T]`, `NewSignal`, `Get`, `Set`, the 64-bit `int` compile-time guard, and doc comments (including that `NewSignal` will change when rendering is added); add `ui/signal_test.go` covering read after write and that a copied handle shares the value; verify `scripts/test.sh` passes
- [x] 2.2 Add `ui/if.go` with `If` and a doc comment stating that both values are always evaluated; add `ui/if_test.go`; verify `scripts/test.sh` passes

## 3. Source loading

- [x] 3.1 Add `internal/gosrc` with `Load(dir)` returning the file set, parsed files and `types.Info` of one package directory, using the source importer; return type errors with positions
- [x] 3.2 Add `internal/gosrc/testdata` with one valid package that imports `github.com/yspoof/templstack/ui` and one package with a type error; add tests that the valid package yields the type of a `count.Get()` call and that the broken one returns an error naming the file and line; verify `scripts/test.sh` passes

## 4. Browser helpers

- [x] 4.1 Add `browser/expr.js` exporting `Panic`, `add`, `sub`, `mul`, `div`, `rem`, `neg`, `float`, `len`, `cmp`, `cond`, with a comment on each stating the Go rule it reproduces; verify `node --check` passes through `scripts/test.sh`

## 5. Translator core and harness

- [x] 5.1 Add `internal/transpile` with `Expr`, `JS`, `Error`, the allow-list walk, capture detection and unique naming (design decisions 2, 4, 6), supporting constants, identifiers and parentheses only; everything else is rejected by the default branch
- [x] 5.2 Add `internal/transpile/transpile_test.go` and `testdata/api` covering the `expression-translation` scenarios that need no execution: capture order, a capture used twice, a constant not captured, a function capture rejected, repeatable output, two rejections with different positions; verify `scripts/test.sh` passes
- [x] 5.3 Add the rejection test runner and `internal/transpile/testdata/rejected` with `// want` comments (design decision 8), starting with one entry per item of the requirement "Everything else is rejected"; verify `scripts/test.sh` passes
- [x] 5.4 Add the coherence harness in `internal/coherence` (case discovery, key check between source and compiled maps, boundary inputs, Go side through `reflect` with panic recovery, JavaScript side through `node` on standard input, tagged outcomes, comparison, clear failure when `node` is missing) with a first case file for constants; verify `scripts/test.sh` passes
- [x] 5.5 Prove the harness detects disagreement: temporarily change one helper in `browser/expr.js` to a wrong result, verify `scripts/test.sh` fails and names the case and the input, then restore the helper

## 6. Scalar expressions

- [x] 6.1 Translate `int` arithmetic and comparison; add `cases/int.go` covering every operator over the full boundary cross product, plus the scenarios of "Integer arithmetic" and "Constant expressions"; verify `scripts/test.sh` passes
- [x] 6.2 Translate `float64` arithmetic, comparison and `float64(int)`; reject every other conversion except between types with the same underlying type; add `cases/float.go` and rejected entries for `int(f)` and `string(n)`; verify `scripts/test.sh` passes
- [x] 6.3 Translate `bool` operators, `string` concatenation, comparison and `len`; add `cases/boolean.go` and `cases/text.go` including the code-point ordering and byte-length scenarios; add rejected entries for string indexing and slicing; verify `scripts/test.sh` passes
- [x] 6.4 Translate named types by underlying type and `ui.If`; add `cases/named.go` and `cases/cond.go` including the eager-evaluation panic scenario; verify `scripts/test.sh` passes
- [x] 6.5 Add a test that translated names are safe: cases using variables named after JavaScript reserved words (`class`, `new`, `let`, `function`, `await`, `this`); verify `scripts/test.sh` passes

## 7. Signals, function literals and statements

- [x] 7.1 Translate `Get` and `Set` on `ui.Signal[T]`; extend the harness with signal parameters and final signal values; add `cases/signal.go`; reject signals of unsupported `T`; verify `scripts/test.sh` passes
- [x] 7.2 Translate function literals, `return`, call statements and calls of local function values; reject multiple results and `var` of function type without a value; add `cases/function.go` including the nested-literal scenarios; verify `scripts/test.sh` passes
- [x] 7.3 Translate declarations (`:=`, `var` with and without value), assignment forms and nested blocks; add `cases/assign.go` including zero values, the shadowing scenario and the blank identifier; verify `scripts/test.sh` passes
- [x] 7.4 Translate `if` (with initializer and `else`) and the three `for` forms with `break` and `continue`; add `cases/control.go` including the per-iteration loop variable scenario; add rejected entries for `switch`, `range`, labels, `goto`, `defer`, `go` and multiple assignment; verify `scripts/test.sh` passes

## 8. Documentation

- [x] 8.1 Write `docs/expressions.md`: the vocabulary, the JavaScript value mapping, the differences a user must know (eager `ui.If`, no `int(float)`, no string indexing, unspecified evaluation order), each with a short example; verify every Go example in it appears as a case or a rejected entry
- [x] 8.2 Write `README.md` (what the project is, status, how to run `scripts/test.sh`, that tests need `node`); update `docs/context.md`: move settled open questions to decisions and record the fused multiply-add requirement for the generator

## 9. Integration

- [x] 9.1 Walk both spec files scenario by scenario and confirm each one maps to a named case, rejected entry or unit test; add any that are missing; verify `scripts/test.sh` passes
- [x] 9.2 Verify no source file exceeds 800 lines, `openspec validate add-expression-transpiler --strict` passes, and a review of the full diff finds no blocking issue

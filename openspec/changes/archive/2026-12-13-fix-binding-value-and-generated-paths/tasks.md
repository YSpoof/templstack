# Tasks

## 1. Bind value attribute

- [x] 1.1 Add `pagetest.Fields` and `TestBindValue` (select, input with own value, input without, checkbox with value) and verify it fails before the fix: `PKGS=./internal/templgen/pagetest/ scripts/test.sh -count=1`
- [x] 1.2 Write `BindContentRef` for `Bind` on a `select` and on an `input` with its own `value` (not for a `bool` signal) in `internal/templgen/rewrite.go`, regenerate `examples/fields`, and verify `TestBindValue` and `PKGS="./internal/templgen/... ./rx/..." scripts/test.sh -count=1` pass
- [x] 1.3 Update `docs/templates.md` and the comments of `rx/ref/bind.go`, verified by reading

## 2. Generated file name

- [x] 2.1 Extend `TestSameBytesAsTempl` to a directory two levels down, against `templ generate -path <module root> -f FILE`, and verify it fails with base names
- [x] 2.2 Name the template relative to its module's root (`templName` in `internal/templgen/templgen.go`) and verify `TestSameBytesAsTempl` and `TestGenerateWritesEveryPackageOnce` pass
- [x] 2.3 Refresh golden files (`UPDATE_GOLDEN=1`) and committed generated files (`templstack generate internal/integration examples`), and verify the diff changes `FileName` lines only and `TestCommittedCodeIsCurrent` passes

## 3. Documentation gaps

- [x] 3.1 Complete the call list of `docs/expressions.md` against `internal/transpile/call.go`, verified by reading each branch of `call`
- [x] 3.2 Document `go get -tool` and `go tool templstack generate .` in README.md and `docs/dev.md`, with the Windows statement, verified by a `windows/amd64` `CGO_ENABLED=0` cross-build of an example
- [x] 3.3 Document the outer mux and the context wrapper in `docs/routing.md` and verify `Example_mount` in `ui/mount_example_test.go` passes

## 4. Routing questions

- [x] 4.1 Underscore directory: `golden/endpoints/service_orders/list.go`, verified by `TestEndpoints` (`GET /service-orders/list`)
- [x] 4.2 Handler in `index.go`: `golden/endpoints/albums/index.go`, verified by `TestEndpoints` (`GET /albums`)
- [x] 4.3 File beside a directory of the same name: `golden/beside`, verified by `TestHandlerBesideDirectory`
- [x] 4.4 `int64` sentences in `docs/routing.md`, `docs/forms.md`, `docs/server.md`, verified by reading `internal/routes/signature.go`, `internal/render/formvalues.go` and `internal/render/values.go`
- [x] 4.5 Verify `PKGS="./internal/routes/..." scripts/test.sh -count=1` passes

## 5. Scripts that write a bound field

- [x] 5.1 Add `browser/runtime.model.script.test.mjs` (a script's `input`/`change` per control kind, `Lazy`, no event on a write from the signal) and verify `PKGS="./browser/..." scripts/test.sh -count=1` passes
- [x] 5.2 Document the events and the missing hook in `docs/templates.md` ("Form fields"), verified by reading against `browser/model.js`

## 6. Review fixes

- [x] 6.1 Correct the conflict rule beside a directory in `docs/routing.md` and verify it by `TestErrors` (`besidepage`, `besidemethod`) and `TestHandlerBesideDirectory` (GET beside HEAD accepted)
- [x] 6.2 Count only unconditional own `value` and `checked`, and verify `TestBindValue` fails before and passes after (conditional value, checkbox with its own checked)
- [x] 6.3 Prove the outer wrapper against a generated handler and verify `TestOuterContext` passes (page and procedure read the value)
- [x] 6.4 Add the `Debounce` script case and the "Other directories given" assertion, and verify `PKGS="./browser/... ./cmd/templstack/..." scripts/test.sh -count=1` passes
- [x] 6.5 Simplify `templName` (no unreachable fallback) and verify `TestSameBytesAsTempl` passes

## 7. Integration

- [x] 7.1 Run `scripts/test.sh -count=1` once and verify it passes

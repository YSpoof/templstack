# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Server

- [x] 1.1 Add `rx.Ref`, `rx.ElementRef` with `Attr` and the methods, the payload entry and capture type `r` (`internal/render`, `rx/ref`); verify with `rx` tests (marker bytes, a second element fails, a ref in a shard) and `rx/exported_test.go`

## 2. Translator and generator

- [x] 2.1 Translate ref method calls in handlers and effect functions with the capture type `r`, refusing them elsewhere; verify with translator and rejected cases
- [x] 2.2 Refuse two `Attr()` spreads of a ref and an `Attr()` not spread on an element; verify with `testdata/golden/refs` and `testdata/errors/refs`

## 3. Runtime

- [x] 3.1 Add `browser/refs.js`, the marker in `bind.js` and the hook in `wire.js`; verify with node tests (methods, element gone, missing method logged once in development, shard rendered again, forged marker, second element)
- [x] 3.2 Verify in headless Chrome: focus through a ref, `showModal` (`browser/refs_e2e_test.go`)

## 4. Documentation

- [x] 4.1 Add "Element references" to `docs/reactivity.md` and `docs/templates.md`, the names to `docs/reference.md`

## 5. Integration

- [x] 5.1 Run `scripts/test.sh -count=1` and `scripts/e2e.sh`; verify both pass

## 6. Example

- [x] 6.1 Add `/refs` to `examples/hello` (Edit and ctrl+k focus and select a field, a dialog opened with `ShowModal`), linked from the home page; verify with `TestHandlerAndTriggerPages` and the Chrome steps of `TestMoreInTheBrowser`

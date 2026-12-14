# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Option rules and shared table

- [x] 1.1 Add `internal/render/options.go` (option order, key table, durations, `ValidHandlerOptions(kind, text)`, `ValidModelOptions(text)`, `CanonicalKeys`) and the keys `handlerOptions` and `modelOptions` of `browser/testdata/markers.json`; verify with a Go test of the table in `rx/ref/kinds_test.go`

## 2. Package on and rx

- [x] 2.1 Add `on.Option` with `Prevent`, `Stop`, `Once`, `Self`, `Capture`, `Passive`, `Outside`, `Debounce`, `Throttle`, `Keys`; give every generated handler and `on.Event` the parameter `options ...Option`; regenerate `on/events_gen.go`; verify with `on/on_test.go`
- [x] 2.2 Add `rx.BindOption`, `rx.Lazy`, `rx.Debounce` and pin them in `rx/exported_test.go`

## 3. Server forms

- [x] 3.1 Add `ref.HandlerRef` and `ref.Options`, writing `EVENT/OPTIONS` in canonical order and panicking on a refused form; give `ref.BindRef` and `ref.BindContentRef` options written after the payload; verify with `rx/ref` tests of the exact marker bytes, markers without options unchanged

## 4. Generator

- [x] 4.1 Read handler options in `internal/templgen` (constant, once each, durations, keys, combinations, targets, events) and write `HandlerRef` when a handler has options; check `Bind` options on `<select>`; verify with the golden `testdata/golden/handleroptions` and the expected errors `testdata/errors/handleroptions`

## 5. Runtime

- [x] 5.1 Move handlers to `browser/handlers.js` and two-way bindings to `browser/model.js`, unchanged; add both to `browser/embed.go`; verify the existing node tests pass
- [x] 5.2 Add `browser/options.js` (the grammar) and the shared-table test in `browser/shared.test.mjs`
- [x] 5.3 Apply handler options at dispatch (filters, prevent, stop, once, capture, passive, outside, debounce, throttle); verify with `browser/runtime.options.test.mjs` with fake timers
- [x] 5.4 Apply model options (lazy, debounce, flush before handlers of the element and before submit, drop on release, skip on checkbox, radio, select); verify with node tests
- [x] 5.5 Verify in headless Chrome: debounce, outside, keys (`browser/options_e2e_test.go`)

## 6. Documentation

- [x] 6.1 Add "Handler options" to `docs/reactivity.md` and `docs/templates.md`, the names to `docs/reference.md`; verify every example against the golden files

## 7. Integration

- [x] 7.1 Run `scripts/test.sh -count=1` and `scripts/e2e.sh`; verify both pass

## 8. Example

- [x] 8.1 Add `/handlers` to `examples/hello` (debounced search, Escape with `on.Keys` and `on.Prevent`, a menu closed by `on.Outside`, a submit with `on.Prevent`), linked from the home page; verify with `TestHandlerAndTriggerPages` and the Chrome steps of `TestMoreInTheBrowser`

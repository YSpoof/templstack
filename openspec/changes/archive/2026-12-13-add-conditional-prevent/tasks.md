# Tasks

## 1. Translation

- [x] 1.1 `rx.Event.PreventDefault()`, a no-op on the server (`rx/event.go`). Verify: `go vet ./rx/...` passes.
- [x] 1.2 Translate `e.PreventDefault()` to `e.preventDefault()`, set `JS.PreventsDefault`, reject it in a nested literal, after a `Call` or `Each`, and in a loop that waits (`internal/transpile/prevent.go`). Verify: `TestEventSources` and `TestRejected` pass with the new cases.
- [x] 1.3 Coherence case `eventPreventOnEnter`; the driver's event gets a `preventDefault` that does nothing, as on the server. Verify: `internal/coherence` passes.

## 2. Generation and markers

- [x] 2.1 Option word `active` in `internal/render/options.go` and `browser/options.js`, refused with `prevent`, `passive`, `outside`, `debounce`, `throttle`; rows in `browser/testdata/markers.json`. Verify: `TestSharedOptions` and `browser/shared.test.mjs` pass.
- [x] 2.2 `ref.ActiveHandlerRef` (`rx/ref/forms.go`). Verify: `TestHandlerOptionMarkers` passes with the new rows and panics.
- [x] 2.3 The generator writes `ActiveHandlerRef` for a handler that calls `PreventDefault` and refuses the five options beside it (`internal/templgen`). Verify: golden `preventdefault` and errors `preventdefault`; every other golden tree unchanged (`git status` shows no change under `testdata/golden` besides the new directory).

## 3. Runtime

- [x] 3.1 `listenerOptions` gives `passive: false` for `active`; the event view of an active handler gets the live event's `preventDefault` (`browser/handlers.js`). Verify: `browser/handlers.prevent.test.mjs` passes.
- [x] 3.2 End-to-end in headless Chrome with trusted Enter presses (`browser/prevent_e2e_test.go`). Verify: `scripts/e2e.sh -run TestConditionalPreventInTheBrowser` passes, and fails when the handler does not call `preventDefault`.

## 4. Docs and example

- [x] 4.1 `docs/reactivity.md` (Preventing only sometimes), `docs/expressions.md` (Events), `docs/reference.md`. Verify: the messages quoted match `testdata/errors/preventdefault/errors` and the translator's.
- [x] 4.2 Picker in `examples/handleroptions` with its marker and starting state in the test; `examples/README.md` row. Verify: `go test ./examples/handleroptions/` passes.
- [x] 4.3 Whole suite. Verify: `scripts/test.sh -count=1` passes.

## 5. Review findings

- [x] 5.1 Source order decides, also with the wait in another branch: rejected cases for a branch that returns, an `else` and an ended loop, an accepted case for the wait in the `else`; docs say so. Verify: `TestRejected` and `TestEventSources` pass.
- [x] 5.2 End-to-end wheel turn over a page with a window `wheel` handler, with and without the call. Verify: `scripts/e2e.sh -run TestConditionalPreventInTheBrowser -count=2` passes, and the prevent case fails when `active` does not make the listener not passive.
- [x] 5.3 The docs example and the picker use `on.Keys("enter")`, which skips the Enter of an input method's composition. Verify: the picker's marker is `e keydown/active,keys:enter` in `TestMarkers`.
- [x] 5.4 The picker's form submits to `/picked`, which shows the text. Verify: `TestPickerSubmits` passes.
- [x] 5.5 Coherence note and `e.preventDefault()` in `docs/expressions.md`; the event misuse message names every method. Verify: `TestRejected` passes with the new text.

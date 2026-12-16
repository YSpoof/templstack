# Tasks

## 1. e.Open()

- [x] 1.1 Transpile case `e.Open()` and the event-use message; refusal in a window handler in the generator's windowevents errors (tests fail first, then pass: `PKGS="./internal/transpile/... ./internal/templgen/..." scripts/test.sh`)
- [x] 1.2 `rx.Event.Open`, `eventMethod`, `readsNoElement`, `eventView.open` with Node tests for `newState` present and absent (`browser/test/handlers.test.mjs`)
- [x] 1.3 Chrome test: a popover's `on.Toggle` runs its close branch only on close (`scripts/e2e.sh -run Toggle`); docs/expressions.md events table

## 2. Scroll geometry and ScrollToChild

- [x] 2.1 Transpile cases for the six event methods and `ScrollToChild` on a ref and by id; window refusal in the generator errors
- [x] 2.2 `rx` methods, translation with ref arguments, lazy geometry in `eventView`, `scrollToChild` action in `browser/refs.js`, Node tests with fake rects (left to right, right to left, vertical, out of range, released)
- [x] 2.3 docs/expressions.md and docs/refs.md; examples/carousel with README, server test and Chrome test (track moves, page does not, dot follows a scroll)

## 3. ui.CopyText

- [x] 3.1 Transpile cases: condition and statement, refusals (nested literal, reactive value, package function), PreventDefault after it refused
- [x] 3.2 `ui/device.go`, `transpile/device.go`, `browser/device.js` `copyText`, exported in `expr.js`, embedded, imports table regenerated; Node tests (clipboard present, missing, rejecting)
- [x] 3.3 Chrome test of the branch the browser takes; docs/expressions.md "Browser calls"

## 4. ui.After

- [x] 4.1 Transpile cases: site numbers, nested literal, Effect function; refusals (constant, bounds, literal, outside a handler)
- [x] 4.2 `after` with the timer holder on runs of handlers, triggers and effects; Node tests with fake timers (fires once, cancelled on release, replaced, two sites, two bindings)
- [x] 4.3 Chrome test: a signal reverts after its time; docs/expressions.md, docs/triggers.md; examples/copy with the reverting check

## 5. ui.Vibrate

- [x] 5.1 Transpile cases and refusals (17 steps, too long, not constant, slice); Node test with `vibrate` missing and present; docs

## 6. ui.PostToWorker

- [x] 6.1 Transpile cases and refusal; Node test without `serviceWorker` and with a fake registration
- [x] 6.2 Chrome test with an own worker that answers by a broadcast; docs/serviceworker.md (`ui.PostToWorker`, "Not there")

## 7. Wrap-up

- [x] 7.1 Hot-file edits written to `.templstack/hotfile-edits.md`; `openspec validate --all --strict`; whole repository tests, race run of the touched packages, whole browser suite, new browser tests three times

# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`.

## 1. Event tables and package on

- [x] 1.1 Add the table of window and document events with their targets, the refused events with their reasons and the restricted targets of element events in `internal/templgen/events.go`; generate one function per window or document event and add `on.Window` and `on.Document`; verify with `TestEventTable`, `on/on_test.go` (`TestGeneratedFileIsCurrent`, `TestExportedFunctionsAreTheTable` with the new table) after `scripts/capped.sh go generate ./on`

## 2. Server forms and shared marker kinds

- [x] 2.1 Add `ref.OnWindowRef` and `ref.OnDocumentRef` writing the kinds `w` and `d`, and the shared table `browser/testdata/markers.json`; verify with an `rx/ref` test of the exact marker bytes (the `e` marker unchanged) and a test that the kinds every form writes are the table's

## 3. Generator

- [x] 3.1 Rewrite `on.Window(...)` and `on.Document(...)` into the new forms, refusing a window or document event outside its wrapper, a wrong target, a wrapper around anything but a handler call, `e.Value()` and `e.Checked()` inside a wrapper, and the events without a form; verify with the golden `testdata/golden/windowevents`, the expected errors `testdata/errors/windowevents` and the updated `testdata/errors/events`

## 4. Runtime

- [x] 4.1 Bind the kinds `w` and `d` in `browser/bind.js` on the window and the document, owned by the element's part of the page; verify with node tests for adding, firing with the key, removal on disposal of the page, a shard rendered again, a forged marker, and the shared kinds table (`browser/runtime.window.test.mjs`, `browser/shared.test.mjs`)
- [x] 4.2 Verify in headless Chrome that a `keydown` on the window runs the handler and that after navigation in place to another page the old page's listener is gone (`browser/reactive_e2e_test.go` `TestWindowEventsInTheBrowser`)

## 5. Documentation

- [x] 5.1 Add "Window and document events" to `docs/reactivity.md`, the names to `docs/reference.md`, update the package comment of `on`, and remove the item from the "not there yet" lists; verify every example against the golden files

## 6. Integration

- [x] 6.1 Run `scripts/test.sh -count=1` and `scripts/e2e.sh`; verify both pass (e2e passes; test.sh fails only in `cmd/templstack` TestPatternCharactersInPath and `internal/routes/handlertest` TestCrossOrigin, packages this change does not touch)

# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks follow the recommended answers of `design.md`.

## 1. Server

- [x] 1.1 Add the application event name rule, the limits and the ASCII header encoding (`internal/render/appevent.go`), and the keys `eventNames` and `eventLimits` of `browser/testdata/procedures.json`; verify with a Go test that reads the table strictly
- [x] 1.2 Add `cx.Emit` (`ui/emit.go`, one field in `ui/cx.go`) and write the header in `serveCall` (`ui/call.go`) on the 200 and 204 answers, refusing names, second details and limits with a logged 500; add the header to `browser/testdata/protocol.json`; verify with `httptest` tests for each scenario of "Emitting events from a procedure" and "Emitted events are checked"
- [x] 1.3 Add `rx.Dispatch` (`rx/dispatch.go`) and `Event.Detail` (`rx/event.go`); verify with unit tests (panic on the server, empty detail) and the exported names in `rx/exported_test.go`

## 2. Translator

- [x] 2.1 Translate `Dispatch` and `e.Detail()` (`internal/transpile/dispatch.go`, hooks in `internal/transpile/call.go`), with the implicit event parameter; verify with golden cases and rejected cases for each scenario of "Translating Dispatch and Detail"

## 3. Browser

- [x] 3.1 Add `browser/appEvents.js` (rule, header parser, `dispatch`, `emitOn`), `detail` and `target` in `eventView` (`browser/bind.js`), the re-export in `browser/expr.js`, the page's window on the context (`browser/runtime.js`), and the dispatch of emitted events in `browser/wire.js`; embed the module; verify with node tests for each scenario of "Emitted events are dispatched on the window", "The emit header is checked", "Dispatching an event from a handler" and "Reading an event's detail", and the shared table
- [x] 3.2 Headless Chrome test: a toast from `cx.Emit` shown by a window handler, and an event dispatched to a parent element (`browser/procs_e2e_test.go`, `browser/procsE2e.js`); verify with `scripts/e2e.sh`

## 4. Documentation and integration

- [x] 4.1 Document `Dispatch`, `e.Detail()` and `cx.Emit` in `docs/server.md` and `docs/reactivity.md`, the limits and what an emitted event can and cannot do in `docs/security.md`, the names and the header in `docs/reference.md`
- [x] 4.2 Walk each scenario and confirm it maps to a test; run `scripts/test.sh -count=1` and `scripts/e2e.sh`; confirm no source file exceeds 800 lines and `openspec validate add-app-events --strict` passes

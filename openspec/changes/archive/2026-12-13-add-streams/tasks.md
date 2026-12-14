# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks follow the recommended answers of `design.md`.

## 1. Server

- [x] 1.1 Add `serveChecked` (`ui/endpointcall.go`) and make `serveCall` pass its checks and read its arguments through it (`ui/call.go`); verify with the existing call tests
- [x] 1.2 Add `ui.Stream0..3`, `NewStream0..3`, `StreamOption`, `StreamLimits`, `Each`, `Pending`, `Failed` (`ui/stream.go`), sharing the procedures' table (`ui/proc.go`: `lookupProc` skips streams); verify with unit tests for each scenario of "Declaring a stream" and the exported names
- [x] 1.3 Serve `POST /_templstack/stream/NAME` (`ui/streamserve.go`, the path in `ui/assets.go`): frames, headers, flush and write deadline, limits, client gone, redirect and panic before and after the first frame, `cx.Emit` refused; verify with `httptest` tests (`testing/synctest` for the duration) for each scenario of "The stream endpoint checks requests as a call", "Stream framing", "Stream limits", "A client that went away stops the stream" and "Redirects and panics in a stream"
- [x] 1.4 Add `streamLimits` to `browser/testdata/procedures.json`; verify with the Go test of the table

## 2. Translator

- [x] 2.1 Add the stream types to the procedure types (`internal/transpile/proc.go`) and translate `Each` (`internal/transpile/stream.go`, hooks in `internal/transpile/call.go`); verify with golden and rejected cases for each scenario of "Translating Each", and a coherence case run in node (`internal/coherence`)

## 3. Browser

- [x] 3.1 Add `browser/stream.js` (`each`, the frame reader) and `each` on the procedure object (`browser/wire.js`), embed it; add `browser/fakeStream.mjs` (streamed bodies, counted reads); verify with node tests for each scenario of "Reading a stream", "Back-pressure", "Stream failures", "Streams end with their page part" and "Stream redirects and pending state", and the shared table
- [x] 3.2 Headless Chrome test: a stream that appends rows and is aborted by navigating away in place, the server seeing `send` fail (`browser/procs_e2e_test.go`, `browser/procsE2e.js` or a page of its own); verify with `scripts/e2e.sh`

## 4. Documentation and integration

- [x] 4.1 Document streams in `docs/server.md` (API, limits, `WriteTimeout`, proxies, what streams are not) and `docs/reactivity.md` (`Each`), the limits in `docs/security.md`, the names, path and limits in `docs/reference.md`
- [x] 4.2 Walk each scenario and confirm it maps to a test; run `scripts/test.sh -count=1` and `scripts/e2e.sh`; confirm no source file exceeds 800 lines and `openspec validate add-streams --strict` passes

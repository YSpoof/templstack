# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks follow the recommended answers of `design.md`.

## 1. Server

- [x] 1.1 Add `ui.CallPolicy` with `Overlap`, `Drop`, `Latest`, `Queue` and their wire names (`ui/policy.go`), take the policy as the variadic last argument of `NewProc0..3` and record it in the registry, panicking on two policies or an unknown value (`ui/proc.go`); verify with unit tests for each scenario of "Call policy at declaration" and the exported names in `ui/exported_test.go`
- [x] 1.2 Write the payload entry `[name, policy]` for a non-default policy through `render.ProcPolicy` (`internal/render/payload.go`, set in `ui/policy.go`); verify with a `ui` test of both scenarios of "The policy reaches the browser in the payload" and an `httptest` test that two concurrent calls of a `Drop` procedure both run
- [x] 1.3 Add `browser/testdata/procedures.json` (`policies`) and the Go test that reads it strictly (`ui/policy_test.go`)

## 2. Browser

- [x] 2.1 Add `browser/policy.js` (entry parser, `isPolicy`, the gate of one procedure) and use it from `sharedProcedure`, `procedure` and `decodeCaptures` (`browser/wire.js`); add the module to `browser/embed.go`; verify with node tests (fake `fetch`) for each scenario of "Overlapping calls by default", "Dropping calls", "Latest call wins", "Queued calls", "Dropped and replaced calls stop the handler quietly", "Pending under a policy" and "Procedure entries are checked", and the shared table in a node test
- [x] 2.2 Headless Chrome test: a dropped double click and a replaced search call against a real call endpoint (`browser/procs_e2e_test.go`, `browser/procsE2e.js`); verify with `scripts/e2e.sh`

## 3. Documentation and integration

- [x] 3.1 Document the policies in `docs/server.md` and `docs/reactivity.md`, the server-enforcement warning in `docs/security.md`, the names in `docs/reference.md`
- [x] 3.2 Walk each scenario and confirm it maps to a test; run `scripts/test.sh -count=1` and `scripts/e2e.sh`; confirm no source file exceeds 800 lines and `openspec validate add-proc-policy --strict` passes

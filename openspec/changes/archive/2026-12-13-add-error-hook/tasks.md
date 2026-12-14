# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The open questions of `design.md` are decided as
recommended. `add-redirects`, `add-status-flow`, `add-middleware`,
`add-streams`, `add-sessions` and `add-path-rules` are built. At each log
site only the log line changes.

## 1. The failure and the hook (`ui`)

- [x] 1.1 Add `Failure`, `OnError` (one registration, a second or nil panics, `atomic.Pointer`, an unexported reset for tests), the panic error type (value and stack kept apart, `Error` text equal to today's), its copy for `Err` that unwraps to the value, `logFailure`, `requestFailure`, `collectFailures` and the report with a recover that logs "ui: error hook panicked" and goes on (new `ui/failure.go`); make `recoverPanic` build the panic error (`ui/call.go`); verify with `ui/failure_test.go`: "Registering the error hook", "What a failure holds" at the unit level, "A failing error hook", and that the log text of a panic is unchanged

## 2. The sites and the entries

- [x] 2.1 Replace the error log line of `servePage`, `renderErrorPage`, `refuseRedirect`, `runCall`, `writeEmits`, `answerShard`, `runStream` (its `log` and each use), `outlived`, `serveTarget` and `conflicted` with `logFailure`; collect and report in `Assets`, `servePage`, `behind` and `redirectRule.ServeHTTP`
- [x] 2.2 Verify pages and error pages with `ui/failurepage_test.go`: "Page failures reach the error hook", "Answers the application chose are not failures", "What a failure holds", "The error hook runs after the answer" (complete answer, same answer, middleware values, no cookie), a page behind a middleware that hands on twice, a refused middleware redirect
- [x] 2.3 Verify procedures, shards and streams with `ui/failureendpoint_test.go`: "Procedure failures reach the error hook" (refusals and `cx.Fail(409)` report nothing, refused events), "Shard failures reach the error hook", "Shard answers that are not failures", "Stream failures reach the error hook"

## 3. Docs and example

- [x] 3.1 Write "When something fails" in `docs/server.md` (the hook, the table of what is and is not a failure, after the answer, keep it fast, concurrency, `context.WithoutCancel` for longer work) and "Work after the answer" with the helper of design decision 8; add `OnError` and `Failure` to `docs/reference.md`; add to `docs/security.md` that reports carry what the log carries; verify the helper compiles as an `Example` function in `ui/failure_example_test.go`
- [x] 3.2 Register a three-line hook that logs in `examples/hello/main.go`

## 4. Integration

- [x] 4.1 Walk each scenario of the delta specs and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-error-hook --strict` passes

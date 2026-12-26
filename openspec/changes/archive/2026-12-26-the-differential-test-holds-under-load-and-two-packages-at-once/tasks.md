# Tasks

## 1. The waits of a run

- [x] 1.1 The requests of a step are waited for until they hold the check's `GET` (`internal/differ` `TestDifferRequestsAwaitTheCheck`)
- [x] 1.2 A run waits after the first view navigation to each route, at most 5 seconds, then settles; the measured region is recorded before: no test, read against the code
- [x] 1.3 A run waits a minute for the runtime and its server lives 3 minutes: no test, read against the code
- [x] 1.4 The `refs /{$}` entry's count comes from the check's request, which is waited for: no test of the wait under load, read against `run.go` and `known.go`

## 2. Two packages at once

- [x] 2.1 Writers at once leave a combined report with every tree, never read half written (`internal/differ` `TestDifferReportsWrittenAtOnce`)
- [x] 2.2 A lock left by a killed run delays a writer and is removed (`internal/differ` `TestDifferReportStaleLock`)
- [x] 2.3 `E2E_P` in `scripts/e2e.sh`, set to 2 by the `diff` step of `scripts/gate.sh`: no test, read against the scripts

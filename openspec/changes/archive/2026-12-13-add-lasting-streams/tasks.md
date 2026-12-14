# Tasks

## 1. Server

- [x] 1.1 `ui.NoLimit` for `StreamLimits.Duration` and `Values` (`ui/stream.go`, `ui/streamserve.go`), `ValueBytes: ui.NoLimit` panics; verified by new tests in `ui/streamlasting_test.go` (ten values 50 seconds apart, 8 minutes 20 seconds in a synctest bubble, the panic) and `ui/exported_test.go`
- [x] 1.2 Streams end at shutdown (`runStream` watches `shutdownOf`); verified by a test: a real server with an open `NoLimit` stream shuts down within a second, body ends with `["fail"]`, the hook is not told
- [x] 1.3 Ping frame after 15 s idle (`streamPing`), skipped by `readFrames` (`ui/testread.go`); verified by a synctest test of the frames (`ui/streamlasting_test.go`) and `ui/uitest/idle_test.go` (fixture stream `fixture.idle`)
- [x] 1.4 `ui.Restart` option, `Queue` with it panics, payload entry `[name, policy, "restart"]` (`ui/stream.go`, `ui/policy.go`); verified by payload and panic tests

## 2. Browser

- [x] 2.1 `browser/stream.js` skips `["ping"]` and tells the caller when an answer opens; verified by node tests in `browser/test/stream.restart.test.mjs` (`browser/embed.go` embeds the new module)
- [x] 2.2 `browser/policy.js` reads `[name, policy, "restart"]`; verified by node tests
- [x] 2.3 Restart loop (`browser/streamRestart.js`, wired in `browser/procedure.js`): waits, reset, hidden document, stops, Pending, Failed, error event, busy mark; verified by node tests with fake timers, one per rule

## 3. Translator

- [x] 3.1 Golden case `internal/templgen/testdata/golden/streamtrigger` pins `Each` in `on.Visible`; verified by `PKGS=./internal/templgen/... scripts/test.sh -run TestGolden`

## 4. End-to-end and example

- [x] 4.1 `browser/e2e/lasting_e2e_test.go`: a stream started by `on.Visible` without a click, ended and failed by the test server, started again, showing values; verified by `scripts/e2e.sh -run 'TestLastingStreamInTheBrowser'`
- [x] 4.2 `examples/streams`: a clock that stays open (`ui.Restart`, `NoLimit`, started by `on.Visible`), its uitest in a synctest bubble, README; verified by `PKGS=./examples/streams/... scripts/test.sh`

## 5. Review findings

- [x] 5.1 Restart attempts whose answer has not come: "send a value at once" in `docs/streams.md` and the doc comment of `Restart`, the clock sends at once; node test of an unanswered attempt, tests send frames with the answer
- [x] 5.2 `ReadTimeout`: `ui/streamtimeout_test.go` passes without a change; `docs/server.md` (Deploying) and `docs/streams.md` name both timeouts
- [x] 5.3 Shutdown: `["shutdown"]` frame, outlived at shutdown not reported, a returned function ends as it returned, the writer closed before a panic goes on, servers registered by `Assets`; `ui/streamshutdown_test.go`, also under `-race`
- [x] 5.4 Browser: `["shutdown"]` restarts quietly after 0 to 5 s, a failure for a stream without Restart; `browser/test/stream.restart.test.mjs`
- [x] 5.5 Shared table: `streamFrames` and `restartEntries` in `browser/testdata/procedures.json`, read by Go and node tests
- [x] 5.6 Tests: 412 of another build, a rejected fetch, `Failed()` set before the event, the restart mismatch message
- [x] 5.7 `uitest.Client.StreamFirst`, `ui/uitest/idle_test.go`, `examples/streams/clock_test.go`
- [x] 5.8 Docs: `docs/security.md` (same length), `docs/reference.md`, the error table's "not told" in `docs/server.md`, `docs/testing.md`, `docs/streams.md`

## 6. Documentation and validation

- [x] 6.1 `docs/server.md` Streams: `NoLimit`, `Restart`, starting without a click, shutdown, ping, operator notes, tree isolation, not server push, live shard sentence; `docs/testing.md` pings; verified by reading against the specs
- [x] 6.2 `openspec validate add-lasting-streams --strict` passes
- [x] 6.3 `scripts/test.sh -count=1` passes once at the end; shared-state tests pass under `-count=2 -shuffle=on`

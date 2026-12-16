# Tasks

## 1. Live connection bound to its session; one frame format

- [x] 1.1 Tests first: open frame `["open", SHARDS, EVENTS, BOUND, CONN]` in the existing live tests (Go and Node), the id's form and uniqueness, the incoming session recorded (not one a chain set), sign-out on another request sends `["reconnect"]` to the other connection of that session and to no other, the live connection's own checks kick nothing; `Client.Live` shards and refresh frames. Verify they fail.
- [x] 1.2 Build: `incomingSession`, ids, `bySession`, `sessionEnded`, kick, write lock, `openFrame`, `ui/cookie.go`, `browser/live.js` open frame and id, `uitest.Client.Live`; verify with 1.1 and the live and session tests.
- [x] 1.3 Docs: `docs/liveshards.md` wire table and audiences gap; commit.

## 2. Server events

- [x] 2.1 Tests first: `ui/event_test.go` (declaration panics, misuse in test and production, detail limit and UTF-8), `ui/liveevent_test.go` (body with events, kept and refused by chain, tree, unknown; audience routing; queue overflow ends as lost; open frame; synctest), generator golden and errors, render error for an unregistered or other-tree event, marker option table, `uitest.RecordEmits` and `Client.Live` events, Node `live.events.test.mjs`. Verify they fail.
- [x] 2.2 Build: `ui/event.go`, hub events and queue, body `events`, `handsOn` generalised, `on.Event` `N ~string`, generator and `rx/ref` `server` option, option tables, browser join and dispatch, `uitest`; verify with 2.1.
- [x] 2.3 Example toast in `examples/live` with its tests, docs (`docs/serverevents.md`, `docs/liveshards.md`, `docs/reactivity.md`, `docs/testing.md`), hot-file edits; commit.

## 3. Restarting streams on the live connection

- [x] 3.1 Tests first: `ui/streamattach_test.go` (happy path, answers before start, stale, full, detach, connection end, duration and values limits, outlived, cookies after start, ValueBytes on the attached frame, shutdown, goroutine end), frame bytes 188/119, Node `stream.attach.test.mjs`, `Client.Live` attach. Verify they fail.
- [x] 3.2 Build: sink split of `ui/streamserve.go`, `ui/streamattach.go`, detach route, empty connection kept open, `browser/liveStreams.js`, `browser/live.js` routes, `procedure.js`, quiet planned restarts in `streamRestart.js`, fallback; verify with 3.1 and the stream tests.
- [x] 3.3 Chrome e2e: three pages on one HTTP/1.1 origin (live shard, restarting stream, event listener) all connect and a click's call is answered at once; hidden tab ends the stream's context and resumes quietly. Example stream in `examples/live`; docs (`docs/streams.md`, `docs/liveshards.md`, `docs/serverevents.md`, hot-file edits); commit.

## 4. Close

- [x] 4.1 Whole repository tests, race run, browser tests of what changed; `openspec validate --all --strict`; archive.

# Proposal

## Why

An application wants the server to keep sending values to a page without a
click, over a stream that stays open. Today a stream always ends after its
duration (5 minutes by default, no way to say "no limit"), the framework
never starts a stream again after it ends or fails, and a server that shuts
down waits for every open stream to reach that duration.

## What Changes

- `ui.NoLimit`, a value of `StreamLimits.Duration` and `StreamLimits.Values`
  that lifts that limit, stated by the author; zero keeps meaning the
  default. The per-write deadline, the frame size limit, the client going
  away and server shutdown still end such a stream.
- Every stream ends promptly when its server starts shutting down
  (`http.Server.Shutdown`): its function's context is cancelled and the
  answer ends with `["shutdown"]`, not reported as a failure; a restarting
  stream starts again quietly, after a wait spread over 0 to 5 seconds.
- An idle stream gets a `["ping"]` frame after 15 seconds without a frame,
  so proxies and load balancers keep the connection and a departed client
  is noticed; the browser and `uitest.Frames` ignore it. **BREAKING** (small):
  a stream idle for 15 seconds before its first value answers as a stream
  from then on, so a later `cx.Redirect` or `cx.Fail` is refused as after a
  value.
- `ui.Restart`, a stream option at the declaration: the browser starts the
  stream again after it ends or fails, with a growing wait (1 s doubled to
  30 s at most, reset after an attempt that stayed open 30 s), never after
  its page part was released, a newer `Each` replaced it, a 4xx answer other
  than 408 and 429, or a redirect, and only while the document is shown. It
  travels in the payload entry as `[name, policy, "restart"]`. `ui.Queue`
  with `ui.Restart` panics at start-up.
- Between attempts `Pending()` stays true, `Failed()` shows the last
  failure until the next answer opens, `templstack:error` is dispatched once
  per run of failures, and the page-wide busy mark counts a restarting
  stream only while it connects.
- Documentation: `Each` already runs in a trigger handler, so
  `on.Visible(func() { feed.Each(...) }, on.Once)` starts a stream without a
  click; operator notes (`WriteTimeout`, proxies, six connections per host
  over HTTP/1.1); streams belong to their tree; a stream is not server push;
  a live shard versus a stream. `examples/streams` gains a clock that stays
  open.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `procedures`: stream limits take `ui.NoLimit`; streams end at shutdown;
  idle streams send ping frames; streams declare `ui.Restart`, carried in
  the payload entry.
- `browser-runtime`: ping frames are ignored; a restarting stream is started
  again under rules for the wait, the stops, the hidden document, its
  pending and failed state, its error event and the busy mark.
- `test-helpers`: `uitest.Frames` skips ping frames and reads
  `["shutdown"]`; `Client.StreamFirst` reads the first values of a stream
  that never ends.
- `expression-translation`: `Each` is translated in a trigger handler as in
  an event handler (behaviour pinned, not changed).

## Impact

- Go: `ui/stream.go`, `ui/streamserve.go`, `ui/policy.go` (payload entry),
  `ui/testread.go`, `ui/exported_test.go`; new tests beside
  `ui/stream*_test.go`.
- Browser: `browser/stream.js`, `browser/procedure.js`, `browser/policy.js`,
  a new `browser/streamRestart.js`; new node tests and one end-to-end test.
- Translator: one new golden case (`internal/templgen/testdata/golden/streamtrigger`).
- Docs: `docs/streams.md` (new), `docs/server.md`, `docs/testing.md`,
  `docs/reference.md`, `docs/security.md`; `examples/streams`.
- `ui/uitest`: `Client.StreamFirst(n int, stream any, args ...any) *Answer`.
- No new dependency.

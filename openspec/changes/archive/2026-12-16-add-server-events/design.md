# Design

## Context

The full design, with its reasons, comparisons and measurements, is the
build handover `.templstack/design-live-connection.md` (decisions 1 to 13,
wire, server and browser touch points, limits, delivery, security, tests).
This file records the decisions as built and where the code departs from
the handover.

Today a page that shows a live shard holds `POST /_templstack/live`
(`ui/liveserve.go`, `browser/live.js`); its frames carry names and
generations only. A stream is `POST /_templstack/stream/NAME`, answered by
its own ndjson body (`ui/streamserve.go`, `browser/stream.js`); a stream
with `ui.Restart` is started again by `browser/streamRestart.js`.

## Goals / Non-Goals

**Goals:** server events with audiences over the live connection; one
lasting connection per visible page whatever it carries; the descriptor of
an attached stream sent once; no new failure mode for application code.

**Non-Goals:** live values (server-held state per audience), a page-instance
address, `cx.Emit` in a stream, tabs sharing one connection, replay of
missed events, `ui.WhileHidden` (dropped by the owner), positional structs
or ints as JSON numbers in frames.

## Decisions

1. `ui.Event` is a string type; `on.Event[H, N ~string]`, so one handler
   form takes a constant name and a declared event. A string converted by
   hand is not registered: `ui.Emit` and the render refuse it.
2. An event is guarded as a shard is: `attribute("event", name)` gives it
   the chain and the route tree of the declaring package; at connect each
   listed event passes `servedHere` and its chain for a copy request to
   `/_templstack/event/NAME` with an empty body (a path that serves
   nothing), then its audience function. `handsOn` takes the chain key,
   the path and the audience function, for shards and events alike.
3. The connection records the incoming session id (`incomingSession`: the
   cookie as it arrived, never one a chain set) and a random 16-byte id.
   `ui/cookie.go`, where an answer gets `X-Templstack-Live: reconnect`,
   calls `hub.sessionEnded(old)` for the session the request carried, unless
   the request is the live connection itself (its own checks). One process
   only; other replicas stay bounded by the maximum age.
4. One writer goroutine per connection keeps writing refresh frames; it
   also drains the event queue (bounded at 64, a full queue ends the
   connection as lost) and acts on a kick (`reconnect` after a session
   change). Stream goroutines write their frames under the writer's lock.
5. An attach is an ordinary stream request plus `X-Templstack-Attach`:
   `serveChecked` runs every check, the chain and the argument decoding;
   then the connection is found by id and session (409 `stale`), the
   stream's slot taken (409 `full`). Until the function's first frame the
   request is held and answers as a call (redirect, `cx.Fail`, 500); at
   start `["attach", ID, TYPE]` and the frame are written on the
   connection, the request answers 200 `X-Templstack-Attach: attached` and
   returns, and the function runs on with a context of the request's values
   (`context.WithoutCancel`) cancelled by the connection's end, a detach or
   its duration.
6. A connection that lists no name stays open (for attached streams); one
   that lists names and keeps none is refused, as before. A page whose
   names were refused falls back to direct streams.
7. Hidden pages: the connection closes while hidden, as before; attached
   streams end with it and attach again when shown, quietly (a failure
   marked `planned`: no `Failed()`, no `templstack:error`, no wait).
8. The browser falls back to `streamRequest` when the connection is capped
   or refused, or the attach answers `full`, or `stale` twice.
9. Test helpers: `uitest.RecordEmits(t)` records accepted emits through a
   hook in `ui`; `Client.Live(page)` opens the connection the page would
   hold (its live shards and server events read from its markers) and
   returns frames one at a time; `Live.Attach` attaches a stream to it.

## Risks / Trade-offs

- A slow page stalls every source on its connection; the 10 s write
  deadline ends it and every attached stream restarts, as a cut stream
  does today.
- The 1000-connection cap now also counts pages that hold only restarting
  streams; the direct fallback keeps them working.
- A restarting stream now stops while hidden: a page that relied on it
  running in a background tab sees it resume when shown.

## As built: departures from the handover

- The handler option table is `internal/render/options.go` and
  `browser/options.js` (pinned by `browser/testdata/markers.json`), not
  `markerparse.go`; `server` is its last option, valid on `w` only, never
  with `active` or `keys`. The generator also refuses `e.PreventDefault()`
  and `on.Keys` in a server event's handler.
- An event's `Reconnect` bound lives in its declaration, not in the shards'
  `reconnectBounds`: a shard and an event may share a name.
- An attach of a stream without `ui.Restart` is answered 400. A stream that
  begins after its connection ended, or ends before it began with its
  client gone (connection ended, detached, request gone), answers its held
  request 409 `stale`.
- The browser keeps the connection 5 s after its last attached stream let
  go of it, so a restart after a stream's end reuses it; a document without
  a window reads restarting streams directly. Waiting for the connection is
  counted in the busy mark, but an attempt reads directly at once when the
  connection waits after a loss or a full server, so the mark lasts a
  connect at most.
- A failure of an attached stream carries the attach answer's status (200),
  as a direct stream's carries its answer's.
- `uitest`: `Live.Attach(stream, args...)` returns the answer and the
  stream's id, `uitest.LiveValue[V](live, frame)` reads a value frame,
  `uitest.RecordEmits(t).Taken()` the emits.
- The example's restarting stream is the job's progress on `/inbox`
  (`examples/live/progress.go`); the e2e test of three pages is
  `examples/live/oneconn_e2e_test.go`, which has the Chrome helpers that
  hide a window (`Browser.setWindowBounds`, minimized).

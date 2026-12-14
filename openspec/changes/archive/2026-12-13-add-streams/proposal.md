# Proposal

## Why

A procedure gives one result. A search that finds rows over seconds, a long
import that reports its progress, or a feed of rows read from a slow source
must either wait for the whole answer or make the page poll. Neither shows
the first rows when they exist.

## What Changes

- `ui.NewStream0` to `ui.NewStream3` declare a stream: a server function that
  sends several values over one call, `func(cx *ui.Cx, a A, send func(V)
  error) error`. `send` reports an error when the client went away, a limit
  was reached or the stream's time is over; the request's context is
  cancelled too.
- A handler runs `feed.Each(q.Get(), func(r Row) { rows.Set(Append(rows.Get(), r)) })`:
  each value is passed to the function, in order; the statements after
  `Each` run when the stream has ended. `feed.Pending()` and `feed.Failed()`
  work as for procedures, and the call policies of `add-proc-policy` apply;
  a stream's default is `ui.Latest` (each running stream holds one of the
  browser's six HTTP/1.1 connections to the origin).
- Transport: one `POST /_templstack/stream/NAME`, with every check of a call
  (the same function, `serveChecked`), answered by newline-delimited JSON
  frames (`application/x-ndjson`): values in the typed form, and a final
  frame that says whether the stream ended or failed, without server
  details. Flushed per frame, a write deadline per frame, headers that keep
  proxies from buffering.
- Limits with defaults, set per stream with `ui.StreamLimits`: duration
  (5 minutes), values (10000), bytes per value (1 MiB, also the maximum,
  which the browser enforces from a shared table).
- A redirect before the first value answers as a call does; after it, it is
  refused, logged, and the stream ends as failed.
- The stream is aborted when the handler's part of the page is released,
  which includes navigation.

What this is not: no server push without a call from the browser, no
connection kept across pages, no WebSocket.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `procedures`: streams, the endpoint, framing, limits, failures.
- `browser-runtime`: reading a stream, order, abort, back-pressure, policies.
- `expression-translation`: `Each`, where it is allowed, its function.

## Impact

- New: `ui/stream.go`, `ui/streamserve.go`, `ui/endpointcall.go`,
  `browser/stream.js`, `browser/fakeStream.mjs`, tests.
- Changed: `ui/call.go` (`serveCall` passes its checks and reads its arguments
  through `serveChecked`), `ui/proc.go` (`lookupProc` skips streams), `ui/assets.go`
  (the stream path), `browser/wire.js` (`each` on the procedure object),
  `internal/transpile/proc.go` (the stream types beside the procedure
  types), `internal/transpile/call.go` (hooks), `internal/coherence`
  (driver), shared tables, docs.

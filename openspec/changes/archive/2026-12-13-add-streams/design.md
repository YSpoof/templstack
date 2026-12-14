# Design

## Context

Procedures (`ui/proc.go`, `ui/call.go`) answer one `POST` with one typed
value. The runtime's procedure object (`browser/wire.js`) sends the call
through the policy gate of `add-proc-policy`, keeps `Pending()` and
`Failed()`, and is aborted when its owner is released; navigation in place
releases the whole page (`runtime.js`, `boot`). A procedure capture is the
descriptor `p` with the name, or `[name, policy]`, as its payload entry.
Handlers are translated to async functions; a nested function literal may
not call a procedure.

## Goals / Non-Goals

**Goals:** several values over one call, shown as they arrive; the same
checks as a call; bounded time, count and size; failures that say nothing
of the server; abort on release; the same policies.

**Non-Goals:** server push without a call, connections across pages,
cancelling a stream from the server's side for another visitor, events in a
stream (`cx.Emit` fails a stream for now).

## Decisions

### 1. API

```go
type Stream1[A, V Value] struct{ name string }

func NewStream1[A, V Value](name string, fn func(cx *Cx, a A, send func(V) error) error, opts ...StreamOption) Stream1[A, V]
func (s Stream1[A, V]) Each(a A, fn func(V)) // browser only
func (s Stream1[A, V]) Pending() bool
func (s Stream1[A, V]) Failed() string

type StreamOption interface{ streamOption() } // CallPolicy and StreamLimits
type StreamLimits struct {
	Duration   time.Duration // default 5 minutes
	Values     int           // default 10000
	ValueBytes int           // default and maximum 1 MiB
}
```

`NewStream0` to `NewStream3`, as procedures. Names share the procedures'
table: a name is unique across both, the stream endpoint does not serve a
procedure and the call endpoint does not serve a stream (404).

`send` returns an error when the client went away, a limit was reached, the
duration is over, or the function returned already; the function stops then
(the request's context is cancelled as well). It is safe for concurrent use.
The function's error ends the stream as failed; it is logged, never sent.

Reason for `send func(V) error` rather than `func(V)`: a function that loops
over a slow source must learn that nobody listens, and an error is the Go
way; the context alone is missed by code that does not select on it.

Alternatives rejected: a channel parameter (closing and draining rules for
the application); a `Stream` result with an iterator (`iter.Seq`) (no way to
learn the client left until the next yield, no error).

### 2. The default policy is `Latest`

The policies of `add-proc-policy` apply: `Latest` aborts the earlier stream,
`Drop` refuses a new `Each` while one runs, `Queue` runs them in order,
`Overlap` runs them side by side. The default of a stream is `Latest`, unlike
a procedure's (decided question 1, after review). Reason: with `Overlap`, a
stream per keystroke, each lasting minutes, takes the browser's six HTTP/1.1
connections per origin (the development server speaks HTTP/1.1), and every
other request of the page waits behind them. `ui.Overlap` stays available by
declaration.

### 3. Transport

`POST /_templstack/stream/NAME`, body the JSON array of arguments, through
`serveChecked` in `ui/endpointcall.go`: `checkPost` (method, the custom
header, the cross-site and cross-origin rules, the JSON content type), then
the endpoint's target, a handler that reads the body with the strict
decoding of `decodeArgs` under the 1 MiB body limit and runs the function.
`serveCall` uses the same function, so the shared handling is in one place:
the middleware chain of `add-middleware` wraps the target there, between the
checks and the body, and the target is the innermost handler, which runs at
most once per request.

With middleware, for a stream:

- The chain decides before the target runs, so before the first frame. A
  middleware that refuses (401, 403) gives a failed stream in the browser
  (`Failed()` is `status 403`, reported, the handler stops at `Each`). A
  middleware's 3xx is translated by the chain's wrapper into the 204 answer
  with `X-Templstack-Redirect`, which the browser follows as a `cx.Redirect`
  before the first value: the handler stops without a report, `Pending()`
  stays until the destination shows.
- Once the target wrote a frame, the status is sent: a middleware that
  answers after `next` returned cannot be translated or change the answer.
- Flushing and the write deadline reach the connection through
  `http.ResponseController`, which unwraps writers with `Unwrap()`. A
  middleware's writer wrapper without it makes `Flush` unsupported: the
  frames then arrive at the end. `docs/server.md` says so.

The answer, once the first frame is written: status 200,
`Content-Type: application/x-ndjson`, `Cache-Control: no-store`,
`X-Accel-Buffering: no` (nginx and others buffer otherwise),
`X-Content-Type-Options: nosniff`. One frame per line, each a JSON array:

| Frame | Meaning |
| --- | --- |
| `["value", TYPE, VALUE]` | one value, in the typed form of results |
| `["end"]` | the stream ended; the last frame |
| `["fail"]` | the stream failed; the last frame, no detail |

A body that ends without a last frame is a failure in the browser. Each frame
is flushed with `http.ResponseController`, which also sets a write deadline
of 10 seconds per frame: it replaces the server's `WriteTimeout` for that
response, so a stream is not cut by it. Where `SetWriteDeadline` is not
supported, `http.Server.WriteTimeout` must exceed the stream's duration;
`docs/server.md` says so.

Alternative rejected: server-sent events framing (`data:` lines). It suits
`EventSource`, which cannot `POST`; with `fetch` it only adds parsing.

### 4. Before and after the first value

Nothing is written until the first frame. Until then a stream answers as a
call does: a panic is a 500, `cx.Redirect` gives the 204 redirect answer, a
function that returns `nil` without a value writes `["end"]`, and one that
returns an error writes `["fail"]` (200: the stream started). After the
first frame:

- `cx.Redirect` is refused: logged, the stream ends with `["fail"]`;
- a panic is logged with its stack and ends the stream with `["fail"]`;
- a limit ends it with `["fail"]`, logged, and `send` returns the error.

The status flow of `add-status-flow` (`cx.Fail`) follows the redirect's
rule: honoured before the first frame (the chosen status), refused after
(logged, `["fail"]`). `cx.Emit` and `cx.Refresh` (`add-shard-refresh`) are not
supported in a stream: either fails it, logged; a stream has no answer
header after its first frame, and its abort rule below would drop the
refresh anyway.

Cookies (`add-sessions`): the stream's writer is the framework's cookie
writer, which passes `Flush` and the write deadline through (`Unwrap`).
Cookies set before the first frame go out with its header; after it,
`ui.SetCookie` panics (the header is written), which fails the stream,
logged. A 500 before the first frame drops them, as for any answer.

### 5. Limits

The function runs in a goroutine; the handler waits for it, or for the end
of its context (duration, client gone) plus a grace of one second. Past
that, the stream is marked closed under the lock, `["fail"]` is written
(logged) and the handler returns: nothing is written after it, and the
function's later `send` calls fail. Only the goroutine of a function that
ignores its context outlives the limit; the documentation says to watch
`cx`.

Defaults: 5 minutes, 10000 values, 1 MiB per encoded frame. `StreamLimits`
lowers or raises the first two and lowers the third; a value over 1 MiB, a
zero or negative value, or two limits panic at declaration. The frame limit
is the browser's line limit too (`streamLimits.frameBytes` in
`browser/testdata/procedures.json`): the runtime never buffers a longer
line. The duration runs from the start of the function; past it, the
request's context is cancelled, `send` fails, and the stream ends failed.

### 6. Browser

`each(...args, fn)` on the procedure object, in `browser/stream.js`. It passes
the same gate and pending count as `call`. It reads the body with a reader,
splits lines, decodes each frame strictly (the frame kinds above; every value
of one TYPE, decoded like a result), and calls `fn` with each value, in
order. It reads the next chunk only after the function returned (and its
promise settled, should it return one), so a slow function slows the stream:
back-pressure by TCP flow control.

- `["end"]`: `each` resolves; the statements after `Each` run. Anything after
  the last frame is a failure.
- `["fail"]`, a malformed frame, a line over the limit, a body that ends
  early, a status other than 200 or 204: a failure (`Failed()` shows
  `stream failed`, `malformed stream`, `status N`), the handler stops and the
  failure is reported, as for a call.
- 204 with `X-Templstack-Redirect`: followed as for a call; the handler stops.
- The function throws: the request is aborted, the error stops the handler.
- Release of the handler's page part (a shard rendered again, navigation in
  place), `Latest` or `Drop`: the request is aborted and the handler stops
  without a report. Navigation needs nothing new: it disposes the page,
  whose owners abort their requests. Unlike a procedure call, whose request
  belongs to the page (`add-shard-refresh`: its answer may name stale
  shards), a stream's request also ends with the element that started it
  while the page stays: nobody reads it any more, and it holds a connection.

### 7. Translation

`s.Each(args..., func(v V) { ... })` is a statement of a handler or an
`Effect` function, as a `Call` is: translated to
`await s.each(args..., (v) => { ... });`. Its last argument must be a
function literal; it is a nested literal, so it may do what a nested literal
of a handler may (set signals, `Dispatch`, `ui.Go`), but not call a
procedure or a stream. `Each` has no result, so it cannot stand in an
expression. `NewStream0..3` in an expression is refused as `NewProc` is.

The stream types join the procedure types of the translator, so captures,
descriptors (`p`), `Pending()` and `Failed()` need nothing new.

## Risks / Trade-offs

- [Proxies that buffer] A proxy that ignores `X-Accel-Buffering` delivers
  the stream at its end. → Documented; values still arrive in order.
- [HTTP/1.1 connections] Each running stream holds one of the browser's six
  connections to the origin. → `Latest` for streams that replace each other;
  documented.
- [Write deadline unsupported] An `http.ResponseWriter` wrapper without
  `SetWriteDeadline` leaves the server's `WriteTimeout` in force. →
  Documented: set it above the stream's duration, or zero.

## Migration Plan

Additive. Nothing to regenerate.

## Open Questions

1. **Default policy of streams.** Decided after review: `Latest` (decision
   2), for the connection limit; `Overlap` by declaration.
2. **Events in a stream.** Recommendation: later, as an `["event", name,
   detail]` frame; until then `cx.Emit` in a stream fails it, logged.
3. **Limits configurable by the application at large.** Recommendation:
   per stream only, with `ui.StreamLimits`.

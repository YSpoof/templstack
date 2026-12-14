# Design

## Context

See proposal.md for the motivation. Findings in the code before the change:

- `ui/stream.go`: `StreamLimits.Duration` zero means 5 minutes; a negative
  field panics. `ui/streamserve.go` `runStream` always wraps the request's
  context in `context.WithTimeout`.
- Nothing in `browser/procedure.js` or `browser/stream.js` starts a stream
  again: `each` is one `run` with one request.
- `Each` is accepted in a trigger handler today: `internal/templgen/triggers.go`
  translates the handler with the same `translate` as an event handler, whose
  root is a function literal, so `internal/transpile/stream.go` accepts it.
  A new golden case (`streamtrigger`) pins it.
- Shutdown: `runStream` does not watch `shutdownOf` (only the development
  event channel does, `ui/dev.go`), so `http.Server.Shutdown` waits for an
  open stream until its duration ends or Shutdown's own context expires.

## Goals / Non-Goals

**Goals:** a stream an author can keep open on purpose, which ends at
shutdown, survives proxies, and is started again by the browser under rules
that do not hammer the server or hold the page busy.

**Non-Goals:** server push to other tabs; resuming from the last value (the
stream starts again with its arguments, the function decides what to send
first); configurable waits; `on.Mount` (another change).

## Decisions

### `ui.NoLimit`: an untyped constant, -1, for `Duration` and `Values`
`StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}` reads as a statement
and keeps zero meaning "the default". An untyped constant fits both an
`int` and a `time.Duration` field. `Values` takes it too, since a value a
second reaches the default 10000 in under three hours; it must be stated
separately. `ValueBytes` refuses it: the browser enforces 1 MiB per frame.
Other negative values still panic.
Refused: a `bool` field (`Unlimited`), which says nothing of which limit;
`time.Duration(math.MaxInt64)`, which hides the intent and cannot serve
`Values`; zero as "no limit", which would change every existing declaration.

### Streams end at shutdown, with `["shutdown"]`, not reported
`runStream` registers with `shutdownOf(r)` (the hook `ui/dev.go` uses) and,
when it fires, marks the writer as closing and cancels the function's
context; `send` fails. The answer ends with `["shutdown"]`, a frame of its
own, logged at debug level, not told to the error hook, also when the
function outlives the grace: it is the operator's act, not a defect. A
stream without `ui.Restart` reads it as a failure; a restarting one starts
again quietly (no `templstack:error`, `Failed()` unchanged) after a wait
spread uniformly over 0 to 5 s, so a restarted server does not get every
page back in the same second. The writer is closed as soon as the function
returns or panics: a shutdown or a ping that comes later changes nothing.
Refused: `["end"]`, which would run the statements after `Each` as if the
stream were complete; `["fail"]`, which made every open restarting stream
fire `templstack:error` at each deploy; relying on `Shutdown`'s context,
which makes every deploy wait for its whole timeout.

### Registering a server for its shutdown
`http.Server.Shutdown` runs only the hooks registered before it began, and
nothing public says it began. `Assets` registers the server at its first
request of any kind (the runtime's script comes before a page's first
stream); the channel stays closed after the shutdown, the flag a later
stream reads to end at once. A server's first request arriving during its
shutdown is the one case missed. The map keeps every server: a program has
few, living as long as it does.
Refused: a `weak.Pointer` key, which needs a cleanup to delete its entry:
more code, for tests only.

### Read and write timeouts, settled by tests
`TestStreamOutlastsReadTimeout`: a `ReadTimeout` of 200 ms does not cut a
stream that sends after a second (HTTP/1.1): the body is read before the
function runs. It passed before any change, so the read deadline is not
cleared; on HTTP/2 too, where `ReadTimeout` only closes the body.
On HTTP/2 a write deadline is a timer on the stream that resets it when it
fires, a write under way or not (Go's `internal/http2/server.go`,
`SetWriteDeadline` and `onWriteTimeout`), and `WriteTimeout` arms one when
the stream opens. So the stream clears the deadline when it starts, and
each frame sets it before its write and clears it after:
`TestStreamQuietOverHTTP2` cut a quiet stream on HTTP/2 before that, with
and without `WriteTimeout`, and passed on HTTP/1.1, where a deadline
matters only during a write. The development event channel does the same.

### "Send a value at once" rather than a header at start
The browser counts an attempt as open when the answer's header arrives,
and the server sends it with the first frame, so a function that waits
before its first value keeps the busy mark and the last failure until it
sends or pings. The documentation of `ui.Restart` says to send at once, and
the example clock does.
Refused: writing the header when the stream starts, which would make
`cx.Fail(401)` before the first value a stream that fails, restarting,
instead of a 4xx that ends the restarts.

### `uitest.Client.StreamFirst(n, stream, args...)`
A stream that never ends is read in a test up to its nth value; the
request is then cancelled, as a page that goes away, and `Frames` reads the
answer without its last frame. It counts value frames as written.
Refused: a context argument (a second way to bound the same thing); a
clock that ends itself every hour so its test can finish.

### A ping frame on every idle stream, every 15 seconds
`["ping"]` is written after 15 seconds without a frame, on every stream, from
its start. 15 s is under the idle timeouts of common proxies and load
balancers (nginx 60 s, AWS ALB 60 s, Cloudflare 100 s) and is the
development stream's interval (`devPing`). The ping goes through the same
write path, so a client that stopped reading is dropped by the write
deadline even when the function sends nothing. A ping before the first value
starts the answer as a stream (status 200): from then on `cx.Redirect` and
`cx.Fail` are refused as after a value. The browser and `uitest.Frames`
skip it.
Refused: pings only for `ui.NoLimit` streams (a 5-minute stream behind a
60-second proxy is cut as well); pings only after the first value (a stream
that waits for an event before its first value is exactly the one a proxy
cuts); a blank line (the reader would need a second framing rule); no ping
(the restart would hide the cut, at the cost of a reconnect a minute).

### `ui.Restart` at the declaration, in the payload entry
`ui.Restart` is a `StreamOption`, at most one, beside the policy and the
limits. It travels as a third member of the payload entry,
`[name, policy, "restart"]`, policy written even for `ui.Overlap`
(`overlap`), so `browser/policy.js` reads it as it reads the policy today.
`ui.Queue` with `ui.Restart` panics: a queue waits for the earlier `Each` to
end, which a restarting stream never does. `latest` (the default), `drop`
and `overlap` keep their meaning over the whole `Each`, all attempts
included: the policy's turn is held from the first attempt to the stop.
Refused: an argument of `Each` (the call site decides what the server
designed, and the translator would need a new form); a `CallPolicy` value
(the policy is about overlapping `Each`, orthogonal to starting again); a
struct with configurable waits (no application has asked; the defaults can
become a field later).

### The wait: 1 s doubled up to 30 s, plus a tenth at random; reset after 30 s open
The wait before attempt n+1 is `min(1 s × 2^n, 30 s)` plus a random part of
at most a tenth, so the tabs a deploy disconnected do not come back in step
(the polled shard's spread, `browser/shardTiming.js`). An attempt whose
answer stayed open for 30 s brings n back to 0. A wait that ends while the
document is hidden waits for `visibilitychange` to a shown document, as
polling does; an open stream is not closed when the page is hidden.
Refused: a reset on any value (a stream that fails after its first value
would restart every second forever); a fixed wait.

### What stops a restart
The owner released, the policy's turn stopped (replaced or dropped), a
redirect (followed as today), the function of `Each` throwing, and a 4xx
other than 408 and 429 (the same rule as a polled shard's `refused`, 412
of another build included). Everything else — an end, `["fail"]`, a cut
body, a malformed answer, a network error, 5xx, 408, 429 — starts again.

### Pending, Failed, the error event, the busy mark
`Pending()` stays true over the whole `Each`, waits included: the count is
the same "under way or waiting" count a queued call has. `Failed()` takes the
last attempt's text at its failure and is cleared when an answer opens as a
stream (status 200 with frames), so a page shows "reconnecting" as
`Pending() && Failed() != ""`. `templstack:error` goes out once per run of
failures (the first failure after an open answer, or of the first attempt);
a refusal that ends the run is not announced again. The busy mark counts an
attempt only while it connects: an open lasting stream is no request the
visitor waits for, and a bar that never ends would be wrong.
Refused: `Pending()` false during waits (the statements after `Each` have
not run, and a page could not tell a stopped stream from a waiting one); an
event per attempt (a listener that shows a toast would show one every 30 s).

### Starting without a click: documentation only
`on.Visible(func() { feed.Each(...) }, on.Once)` works today. The docs name
it and note that `on.Mount` is planned. A restarting stream must not be read
from `on.Interval`: its handler never ends, so the interval pauses and warns
after 30 s.

## Risks / Trade-offs

- [A stream that redirects or fails with a status after waiting 15 s for its
  first value now ends with `["fail"]`] → documented; such a stream should
  decide before it waits.
- [Each open restarting stream holds one of six HTTP/1.1 connections] →
  documented: serve over HTTP/2, keep one lasting stream per page.
- [`uitest` tests that compare a stream's body byte for byte see pings when
  the stream is idle 15 s in a synctest bubble] → `uitest.Frames` skips them;
  the docs say so.
- [A server's first request arriving during its shutdown is not registered,
  and its stream holds `Shutdown` until its context ends] → rare: the page
  loaded the runtime from that server first.

## Migration Plan

Nothing to migrate: existing declarations keep their limits; only the ping
is visible on the wire, and the browser of the same build reads it.

# Streams that stay open

A stream (`docs/server.md`, Streams) can carry values to a page for as
long as it shows, without a click (`examples/streams`, the clock):

```go
var clock = ui.NewStream0("app.clock", clockFn, ui.StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}, ui.Restart)
```

```templ
<p { on.Visible(func() { clock.Each(func(t string) { now.Set(t) }) }, on.Once)... }>{ now.Get() }</p>
```

State a stream keeps current in a layout is declared with `LiveState`, so
its value does not make the layout be rendered again on every navigation
(`docs/layouts.md`, Layouts fed by live data; `examples/live_layout`).

- `ui.NoLimit` as `Duration` lifts the time limit; as `Values`, the limit on
  values, which a value a second reaches in under three hours. `ValueBytes`
  takes no `NoLimit`; zero keeps the default. Such a stream still ends when
  the client goes away or stops reading (the write deadline of each frame),
  breaks another limit, or the server shuts down.
- `ui.Restart` has the browser start the stream again after it ends or
  fails: after 1 second, doubled per attempt up to 30 (plus at most a tenth
  at random), back to 1 after an attempt that stayed open 30 seconds. A wait
  that ends while the page is hidden lasts until it shows. The stream starts
  anew with its arguments: what it sends first is the function's choice,
  not the values the page missed.
- The restarts end, and so does the handler at `Each`, when the handler's part
  of the page is released, a newer `Each` replaces it, the answer is a
  redirect (followed, but not when another tab's session change ended the live
  connection it rode or had an `Effect` start it: `docs/sessions.md`),
  the function given to `Each` throws (an error of the handler), or the answer
  is a 4xx other than 408 and 429 (the checks refused it; a failure, with
  `templstack:error`). The statements after `Each` of such a stream never run.
- A page of another visitor than the one signed in is refused a stream without
  `ui.Restart` (412), and does not ask for it once it got the other's content; one
  with it is served and the page marked (`docs/visitorcheck.md`). So a restarting stream must not write by the ids of
  its arguments.
- Send a value at once. The answer's header leaves with the first frame,
  and until it arrives the page cannot tell an open stream from one still
  connecting: it keeps the busy mark and the last failure in `Failed()`
  until the first value, or the first ping 15 seconds later. A function
  that waits for its first event sends the current state first.
- Between attempts `Pending()` stays true and `Failed()` shows the last
  failure until an answer opens again: `clock.Pending() && clock.Failed() !=
  ""` reads "reconnecting". `templstack:error`, and with it the `on.Failure`
  handlers (`docs/triggers.md`), comes once for each run of failures, not
  for each attempt. The page's busy mark counts such a stream
  only while it connects. `ui.Queue` with `ui.Restart` panics at start-up:
  the `Each` queued behind it would never run.
- `on.Visible(..., on.Once)` starts it when its element first comes into
  view; `on.Mount` (`docs/triggers.md`) runs once when its element is
  first bound. Not `on.Interval`: the handler of a restarting stream never ends,
  so the interval would pause, and warn after 30 seconds.
- Every stream ends when its server's `Shutdown` starts: its context is
  cancelled, `send` fails and the answer ends with `["shutdown"]`, logged at
  debug level and not told to `ui.OnError`, also when the function ignores
  its context past the grace. A stream without `ui.Restart` reads it as a
  failure; a restarting one starts again quietly, without
  `templstack:error` and with `Failed()` as it was, after a wait spread over
  0 to 5 seconds, so the pages of a restarted server do not all come back
  in the same second.
- A restarting stream rides the page's live connection
  (`docs/liveshards.md`), beside its live shards and server events: its
  request carries `X-Templstack-Attach`, passes every check of a stream
  request, and answers 200 with an empty body once the function sent its
  first value (or 15 seconds passed); the values then arrive on the
  connection, `["attach", ID, TYPE]` once and `["value", ID, VALUE]` without
  the type, then `["end", ID]` or `["fail", ID]`. Until then the request is
  held and answers a redirect, `cx.Fail` or a panic as a call does. The
  function's context keeps the request's values and ends with the
  connection, a release of the handler (a detach) or its duration; a cookie
  or session call after the start panics. So a page holds one lasting
  request whatever it shows. A stream without `ui.Restart` keeps its own
  request and answer.
- An attached stream follows its connection: it stops while the page is
  hidden and starts again when it is shown, and starts again quietly (no
  `Failed()`, no `templstack:error`) at the connection's planned
  reconnect, about every 10 minutes, after a sign-in or sign-out of its
  session, and when a change of the page's live names cannot apply in
  place (the connection changes its names without ending otherwise:
  `docs/liveshards.md`), which makes the connection anew. It starts again
  at once after an
  attempt that stayed open 30 seconds, else after the growing wait, so a
  stream whose start ends its own connection does not loop.
- The attach request answers at the first frame, so the stream's
  middleware returns while its function runs on: what a middleware defers
  (a transaction's rollback, a span's end, a limiter's release) happens
  then, a limit of running streams kept by a middleware no longer counts
  it, and the request's deadline does not bound it. Bound it with its own
  `StreamLimits` (`Duration`, `Values`), and count running streams in its
  function (`examples/live/progress.go`), not in middleware. A lost connection fails it as a stream cut off.
  Its function's context therefore ends while the page is hidden: what it
  sends first when it starts again is still the function's choice.
- When the live connection cannot open (a full server, a refusal, a wait
  after a loss) or refuses the attach (32 streams, or a connection gone
  twice), the attempt reads the stream directly, as before. A page that
  only reads a restarting stream sends two requests at start: its
  connection, then the attach.
- A stream without a frame for 15 seconds is sent `["ping"]`, which the
  runtime and `uitest.Frames` skip: proxies keep the connection, and a
  client that stopped reading is dropped by the write deadline. A ping
  before the first value starts the answer, so a later `cx.Redirect` or
  `cx.Fail` is refused as after a value, and a cookie or session call
  (`ui.EndSession` too) panics, its cookie unsent: decide them before waiting.

What the operator has to know:

- `http.Server.WriteTimeout` covers a whole answer; on HTTP/2 it is a timer
  armed when the request arrives, which resets the stream even while
  nothing is written. A stream clears it when it starts and sets a deadline
  of 10 seconds around the write of each frame only, so a quiet stream is
  not cut, over HTTP/1.1 or HTTP/2 (`ui/streamh2_test.go`). A wrapper of
  the response writer that hides the deadline (`docs/server.md`, Streams)
  leaves `WriteTimeout` in force: then leave it unset.
- `http.Server.ReadTimeout` covers the reading of a request, its body
  included. A stream reads its body before its function runs, and a
  `ReadTimeout` shorter than the stream does not cut it
  (`TestStreamOutlastsReadTimeout`, over HTTP/1.1 and HTTP/2).
- A proxy or load balancer must not buffer the answer and must keep an idle
  connection for more than 15 seconds (nginx's `proxy_read_timeout` is 60 s
  by default). One that ends connections after a total time ends the
  stream; `ui.Restart` starts it again.
- Over HTTP/1.1 a browser opens six connections per host, for all tabs of
  the site together. A visible page holds one for its live connection,
  whatever rides it, a hidden page none; each stream without `ui.Restart`
  holds one more while it runs: serve over HTTP/2, or keep those short.

A stream belongs to the route tree of its package, as a procedure does: a
tree's `Handler()` serves only its own (`docs/trees.md`). Each page reads
its own stream; nothing reaches the other tabs. A page that must follow
changes on the server re-renders a shard; a stream carries values to a
handler; a server event (`docs/serverevents.md`) tells of a happening.

In a test, `c.StreamFirst(n, clock)` reads the first `n` values and then
cancels the stream, as a page that goes away does, and `Live.Attach` reads
it on a page's live connection (`docs/testingfeatures.md`).

# Streams that stay open

A stream (`docs/server.md`, Streams) can carry values to a page for as
long as it shows, without a click (`examples/streams`, the clock):

```go
var clock = ui.NewStream0("app.clock", clockFn, ui.StreamLimits{Duration: ui.NoLimit, Values: ui.NoLimit}, ui.Restart)
```

```templ
<p { on.Visible(func() { clock.Each(func(t string) { now.Set(t) }) }, on.Once)... }>{ now.Get() }</p>
```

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
- The restarts end, and so does the handler at `Each`, when the handler's
  part of the page is released, a newer `Each` replaces it, the answer is a
  redirect (followed), the function given to `Each` throws (an error of the
  handler), or the answer is a 4xx other than 408 and 429 (the checks
  refused it; a failure, with `templstack:error`). The statements after
  `Each` of such a stream never run.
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
  the site together, and each open stream holds one: serve over HTTP/2, or
  keep to one lasting stream per page.

A stream belongs to the route tree of its package, as a procedure does: a
tree's `Handler()` serves only its own (`docs/trees.md`). Each page reads
its own stream; nothing reaches the other tabs. A page that must follow
changes on the server re-renders a shard; a stream carries values to a
handler.

In a test, `c.StreamFirst(n, clock)` reads the first `n` values and then
cancels the stream, as a page that goes away does (`docs/testing.md`).

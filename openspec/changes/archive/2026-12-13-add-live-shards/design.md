# Design

## Decisions for the user

Decided by the owner: A, server push by name; B, a poll interval the render
chooses; C, an unchanged answer without a body; build B and C first, then
A; one connection per visible page in this version (decision 2); no idle
pause; no `ui.AtMost` and no configurable limits in this version.

Nothing awaits confirmation.

## Context

See `proposal.md` for the motivation. Current state, verified in the code:

- A shard request (`ui/shardserve.go:340`): `Cache-Control: no-store`, name
  lookup and tree check (`servedHere`, `ui/treeserve.go:125`, 404), then
  `checkPost` (`ui/endpoint.go:87`: method, header, cross-site, origin,
  `refuseStale`, JSON), then the middleware chain (`serveBehind`,
  `ui/middleware.go:402`), the body, the render (`:416`), the answer
  (`:399-403`). The token is random per render
  (`internal/render/token.go:36`); `browser/transition.js:193` already
  compares answers with it removed.
- A component records an outcome on the render context: `ui.Redirect`
  writes `render.Context.Outcome` (`ui/redirect.go:51`). The start comment
  of a shard is written before its content renders (`ui/shard.go:221`).
- Polling: `browser/shardTiming.js:57-93`, the interval read once from
  `every=MS`.
- The stream frame writer (`ui/streamserve.go:263`) sets a 10 s write
  deadline per frame. Streams do not end at shutdown: only the development
  event stream registers with `shutdownOf` (`ui/dev.go:99`, `:136`), so
  `http.Server.Shutdown` waits for a stream up to its `Duration`.
- `net/http` (Go 1.27, `server.go:727-738`): once a handler read the body to
  its end, the server starts its background read after clearing the
  connection's read deadline, so `ReadTimeout` no longer applies.
- Cookies a request sets are recorded by `install` (`ui/cookie.go:41`) and
  written with its answer. `render.Request.Reset`
  (`internal/render/request.go:157-166`) drops cookies set after a saved
  point but keeps a deletion of the session cookie.
- The head digest leaves out nonce values (`ui/head.go:441-448`, tests in
  `ui/headrules_test.go:87`).
- The error hook (`ui.OnError`, `ui/failure.go:77`) is told with the request
  at the place of the failure; `logFailure` needs a request.
- `browser/stream.js` `frameOf` (`:50`) knows only `value`, `end`, `fail`.

## Goals / Non-Goals

**Goals:**

- A change on the server reaches every visible page that shows it within
  one round trip; a page shown again renders exactly what changed meanwhile.
- No content and no access rule of its own in the push path.
- Every end of a connection has a named cause; refusals that will not
  change stop retrying, and a full server is retried slowly.

**Non-Goals (each can come later without changing the API or the wire):**

- A connection shared by the tabs of a browser (decision 2).
- Replaying missed frames from a mark: only names travel, and generations
  (decision 4) tell which names to render again.
- `ui.AtMost`: `ui.Live` keeps its variadic `...LiveOption` parameter, an
  interface no type implements yet, so the option can be added.
- Configurable limits (`LiveLimits`, `SetLiveLimits`, per session, per
  address): the total limit and the maximum age are constants today. A
  per-session cap is forgeable (a client mints new session tokens), and the
  per-browser count it was meant for does not exist with one connection
  per visible page.
- An idle pause; an audience key (`ui.Key`, `ui.KeyFrom`), the named
  follow-up for per-visitor live shards (decision 9); sharing the
  development event stream; ending streams at shutdown
  (`add-lasting-streams`).

## Decisions

### 1. Who may listen, and for how long

At connect, after the request checks and the total limit, the server reads
the body and, per name: drops it when unknown, not live, or not served by
the handler (`servedHere`); otherwise runs the name's own chain
(`chainOf("shard", name)`) once, with a copy of the request whose path is
`/_templstack/shard/NAME` (what `docs/shards.md` tells authors a shard's
chain sees), an empty body, and a writer that discards the answer and
records whether the chain handed the request on. A panic in a run is
recovered, logged and told to the error hook (kind `shard`, the name); the
name is dropped and the other names are served. Per-name runs cost up to 64
middleware runs per connect, which is the cost of 64 shard requests the
page could send anyway.

Kept names are listed in the first frame, `["open", [KEPT...]]`. Unknown,
not-live, other-tree and refused names are left out alike, so the frame
tells nothing the shard endpoint does not already tell the same visitor
(404 for unknown and other-tree names, the chain's answer for refused
ones), and tree isolation holds. Refused: dropping names silently. It
protects nothing and hides failures: in development mode the browser
reports each left-out name once. A page whose open frame keeps no name
closes the connection (`refused`).

Access that ends during a connection is bounded by the maximum age, 10
minutes plus up to a tenth, after which the browser reconnects and the
checks run again. Until then the visitor learns only when that shard
changes, never its content.

Cookies: the record's cookies are saved before each run and restored after
it (`render.Request.Reset`), so a renewal by one run never reaches the held
answer and one run's cookies never mix with the next. `Reset` keeps a
deletion of the session cookie, and that wins: a middleware that ends an
expired session during the checks must not have its sign-out undone. The
answer sets no other cookie. The framework renews no session by itself
(`ui/session.go`); a store that slides its expiry on every request still
slides once per connect and once per frame-caused shard request, as for
polls today: the docs tell such middleware to skip the checks, told by
their empty body (the path is the shard's).

### 2. One connection per visible page

A page holds its connection only while `document.visibilityState` is
`visible`:

- `visibilitychange` to `hidden`, and `pagehide`: close with the cause
  `hidden`. A hidden tab never renders shards on frames anyway, so
  behavior is the same, and the number of connections is the number of
  visible pages.
- `visibilitychange` to `visible`, and `pageshow` while visible: connect.
  The server sends refresh frames for the names whose generation moved
  (decision 4), so the page renders what changed while hidden, and nothing
  else.
- A page opened in a background tab connects when first shown; its live
  shards are as rendered until then, and the open renders what moved since
  the render.
- Back-forward cache: the connection is closed on `hidden` (which comes
  before `pagehide` when the page is left) and again on `pagehide`, so an
  open fetch never keeps the page out of the cache, as it does in some
  browsers. A restored page gets `pageshow` with `persisted` and connects.
  Asserted end to end (task 5.3).
- A deploy while a page is hidden does not reload it: no runtime request
  leaves a hidden page (polls wait too). When it is shown, its connect is
  answered 412 and the page reloads as for any stale runtime request
  (`staleFetch`, the leave guard and the no-reload-loop rule).

A connection shared by all tabs of a browser can be added later in the
browser alone, with no change to the API or the wire: a holder would send
the union of the tabs' `{name: generation}` and relay frames. It was left
out because of the failure modes the review found: silence during a
backoff or after a refusal looks like a frozen leader, so followers would
steal the lock from a healthy one; iOS Safari fires no `freeze` event, so a
frozen leader is noticed only by silence; Web Locks exist only in secure
contexts, so a plain HTTP LAN page could never use it; and hidden tabs
relaying a deploy's 412 would reload hidden tabs. Closing on hidden already
bounds connections to visible pages, which is what the shared connection
was for. `SharedWorker` is not used: it does not run in Chrome on Android.

### 3. Transport: a streamed fetch

`POST /_templstack/live` with `X-Templstack-Request: 1`,
`X-Templstack-Page` and a JSON body, read with a streamed `fetch`, so it
passes `checkPost`, `refuseStale` and the cross-origin checks of every
runtime request, and the browser reads the status of a refusal. Refused:
`EventSource`, which cannot send the request header or a body, reconnects on
its own schedule, hides refusal statuses and logs an error per attempt.

Server: one handler goroutine per connection; frames flushed through
`http.ResponseController` with a 10 s write deadline each
(`streamWriteTimeout`), replacing `WriteTimeout` for the answer. Headers:
`Content-Type: application/x-ndjson`, `Cache-Control: no-cache,
no-transform`, `X-Accel-Buffering: no`, `X-Content-Type-Options: nosniff`.
`["ping"]` every 15 s keeps proxies from closing an idle connection. The
body is read to its end (the decoder checks for trailing data), so the
background read of `net/http` runs without a read deadline and `ReadTimeout`
does not cancel the connection; a test with `ReadTimeout` set guards it,
and should it fail, the handler clears the read deadline with
`http.ResponseController.SetReadDeadline(time.Time{})` after the body.

### 4. Generations instead of "render everything after a gap"

Each live shard has a generation: a random epoch per process (21 bits)
times 2^32 plus a counter of the frames written for it, which starts at a
random 32-bit value per process, a whole number below 2^53 that JSON and
JavaScript hold exactly; the counter wrapping takes a new epoch. A page of
an earlier process holds the new process's generation by chance with a
probability of about 2^-53 (both random parts equal), when it would miss
the changes made meanwhile; with the counter from 0 it was 2^-21. A frame moves it whether a connection listens or not.
The start comment of a live shard carries `live=GEN`, read before the
content renders (the comment is written first), so a page holds a
generation no newer than its content. The page keeps per name the lowest
generation of its bound markers, raised by every frame. The connect body is
`{"shards": {name: generation}}`; after `["open"]`, the server writes
`["refresh", name, gen]` for each kept name whose generation differs.

Decided over "render every live shard once after any gap", because with
connections closed on hidden, every show is a gap: the common case becomes
"render what changed while hidden" instead of one render per live instance
on every tab switch. It also removes every gap rule from the browser (first
connection, reconnect, show, planned reconnect) and the overlap of old and
new connection at the maximum age: the server closes after `["reconnect"]`
and the next open catches up. Cost: one atomic counter per live shard, a
number in each marker and frame, and a parent shard's digest changes when a
nested live shard's generation moves. A restart changes every epoch, so
every page renders every live shard once after a restart: that herd is
spread by decision 6.

### 5. Frames, ends and their causes

NDJSON lines: `["open", [KEPT...]]`, `["refresh", NAME, GEN]`, `["ping"]`,
`["reconnect"]`, `["shutdown"]`. `browser/live.js` has its own line reader
(at most 4 KiB per line) rather than a new kind in `stream.js`'s `frameOf`.
Anything unexpected ends the connection as `lost`; nothing in a frame is
rendered or evaluated.

| Cause | When | Browser |
|---|---|---|
| `reconnect` | `["reconnect"]` at the maximum age | connect at once; nothing logged, no event |
| `hidden` | `hidden`, `pagehide` | connect when visible |
| `shutdown` | `["shutdown"]` | first wait uniform 0 to 5 s, then as `lost` |
| `lost` | network error, end without a frame, 45 s without a line, bad line, a status other than those below | 1 s doubling to 30 s, plus up to a tenth; back to 1 s only after a connection stayed open 30 s |
| `capped` | 429, 503 | `Retry-After` (1 s to 10 min), else 60 s doubling to 10 min |
| `refused` | 400, 403, 404, 405, 413, 415, or an open frame that keeps nothing | final for the page until its live names change |

The wait after `lost` goes back to 1 s only once a connection stayed open
30 s, the rule of restarting streams (`browser/streamRestart.js`): reset at
each open frame, a proxy that cuts each connection right after it would
bring one request a second per page for good.

412 is not an end: `staleFetch` reloads the page. 429 and 503 are not final:
a proxy answers 503 during a deploy, and an attacker who fills the total
limit (counted before any authentication) would otherwise make every
browser give up for good. The state shows as `data-templstack-live` on
`html` and in the server's debug log.

### 6. The browser on a frame, and herds

`bindShard` joins a per-document live registry when its words hold
`live=GEN` (`browser/live.js`), beside `joinShard`. A frame calls a new
`timing.pushed()` on each instance of the name: a request queued, nothing;
one under way, one more after it ends (no abort: the request under way may
already carry the change); a lazy shard not seen, nothing; else `quiet()`,
the path of polls (no busy mark, navigation's cache kept).
`templstack:shard` fires as for any replaced markup; a push request
restarts the poll timer of a polled live shard.

Herds after a restart: every page reconnects and every generation moved.
The first wait after `["shutdown"]` is uniform over 0 to 5 s, and a page has
at most 4 frame-caused shard requests under way, the rest waiting in
document order. Most answers are 204 (decision 11), but each is a render.

When the first attempt after a `lost` or `shutdown` end fails, the page
renders every live instance once, so `Failed()` reads `network` and
`templstack:error` fires: that is how a page learns the server is gone.
Console: one warning at the first failed attempt after a loss, one when
`capped`, one message when a connection opens after a warning, one report
per final refusal, nothing per attempt. The browser logs each failed
network request itself; the runtime cannot suppress that.

### 7. Server registry and `ui.Invalidate`

`ui/livehub.go`: under one mutex, a map from name to the set of
connections, the total count, and per name the generation, the time of the
last frame and a pending timer. A connection holds a set of pending names
(at most its 64) and a one-slot wake channel.

- `ui.Invalidate(s Shard)` applies the rate rule: a frame at once when the
  last one is older than 100 ms, else one timer to the end of the interval,
  which sends the last state; each frame moves the generation and marks the
  name on each connection. It never writes or blocks. From inside a
  request and from any goroutine alike. Across trees: allowed and tested;
  the call is the server's own.
- A shard never created or not live: panic in development mode
  (`render.Dev`) and when `testing.Testing()`, so the mistake shows in
  tests. Otherwise log an error once per shard and tell the error hook once
  with kind `live`, the shard's name, status 0 and a nil request: a job
  goroutine on a rarely run error path must not kill a production process.
  The hook's documentation gains the nil request for this kind. Importing
  `testing` for `testing.Testing` costs 9476 bytes of a built program
  (`examples/live`: 12685980 bytes with it, 12676504 without), so it stays.
- A procedure that calls `cx.Refresh(s)` and `ui.Invalidate(s)` makes the
  calling page ask twice; the docs say a live shard needs `Invalidate`
  only.
- Room for the audience key: `ui.Invalidate(s Shard)` can gain a variadic
  option without breaking a call; `ui.KeyFrom` becomes a `LiveOption`; the
  registry's key becomes (name, key).

### 8. Limits, dead clients and abuse

| What | Value | Over it |
|---|---|---|
| Connections in total | 1000 (constant) | 503, `Retry-After: 60`, a warning at most once a minute |
| Names per connection | 64 | 400; the browser sends at most 64 |
| Body | 64 KiB, read within 10 s | 413; late: 400 |
| Line | browser refuses over 4 KiB | `lost` |
| Maximum age | 10 min, + up to 10 % | `["reconnect"]`, close |
| Frames per shard | one per 100 ms | trailing frame |
| Frame-caused requests per page | 4 under way | the rest wait |

The total count is taken after the request checks and before the body is
read or any middleware runs, so a flood over it costs only the checks.
Counted before the body, a connection would let a client that stalls its
body hold a place for good on a server without `ReadTimeout` (the framework
does not own the server): the body gets a read deadline of 10 s through
`http.ResponseController`, kept as the server's `ReadTimeout` when that is
shorter, and cleared once the body was read, since the held answer reads
nothing. The checks that follow run each name's chain under the request's
context only; a middleware that blocks holds its place, and bounding its
waits is the application's duty. A dead peer is not found by the write deadline: a ping of a few bytes every
15 s never fills the kernel's buffers. It is found by TCP retransmission
(minutes, set by the operating system) or at the latest at the maximum age:
the `["reconnect"]` write goes into the buffer and the server closes. So a
dead connection lives at most its maximum age plus 10 s and counts toward
the total until then. The write deadline still ends a connection whose
writes block on a full buffer. Each frame clears its deadline after the
flush, so the handler sets one more as it returns: `net/http` writes the
answer's end (HTTP/1.1's last chunk) after it, and clears the deadline
itself before the connection serves another request; the stream handler
and the development event stream do the same. Behind a reverse proxy, a proxy's
per-client limit (nginx `limit_conn`) is the per-visitor defense; the docs
say so.

### 9. What name-only frames cost and tell

Frames are global per name: every listener of a name learns the timing of
every invalidation, for every visitor and every argument, and each frame
costs a render in every connected page that shows the shard. A live shard
whose content depends on the visitor (it reads the session) multiplies one
visitor's change into a render for every visitor. The docs say so
(`docs/security.md`, `docs/shards.md`); in development mode the first
render of a live shard that reads the session logs a warning naming the
shard (the render context knows its scope's shard and whether it is live;
`ui.Session` checks it). The audience key is the follow-up for such shards.

### 10. Shutdown and quitting a local tool

The live handler takes `shutdownOf(r)` before its first write and on
shutdown writes `["shutdown"]` and returns. Streams do not end at shutdown
today (`add-lasting-streams` fixes that), so `Shutdown` needs a context with
a timeout. Recipe for `docs/server.md`, built in `examples/live`:

```go
var stopping atomic.Bool

var stop = ui.NewProc0("tool.stop", func(cx *ui.Cx) error {
	stopping.Store(true)
	jobs.AbortAll()
	ui.Invalidate(cards) // each live shard of the tool's pages
	ui.Invalidate(log)
	cx.Redirect("/stopped") // this page leaves at once
	go func() {
		time.Sleep(2 * time.Second) // visible pages ask and follow
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx) // streams would hold it otherwise
	}()
	return nil
})
```

Every live shard renders `@ui.Redirect("/stopped")` while `stopping` is
set, and the recipe invalidates every live shard, since a page learns only
through a shard it shows: a page whose live shards were not invalidated
keeps its content until its connection ends with `shutdown` and its first
reconnection fails, when its live shards fail with `network`. A page with no
live shard learns at its next request. A page hidden through the grace
period learns when shown: its connect fails, its live shards fail with
`network`, `data-templstack-live` reads `shutdown`. The procedure's exact
signature is checked against `ui.NewProc0` when the example is built.

### 11. B: `ui.PollIn`

`func PollIn(d time.Duration) templ.Component` renders nothing and records
the wait on the render context for the scope it renders in, as
`ui.Redirect` records its outcome. A shard function takes no `*ui.Cx`; a
component is what a template calls where the decision is made:

```templ
templ Cards() {
	if jobs.Running() {
		@ui.PollIn(time.Second)
	} else {
		@ui.PollIn(0)
	}
	...
}
```

- Scope: the render context records the shard name and live flag with each
  scope it enters; `PollIn` counts only for the requested instance; a
  nested shard's ask is ignored.
- Bounds: rounded to milliseconds; 0 stops; below 1 s becomes 1 s, above
  24 h becomes 24 h (a computed wait should not fail a render); a negative
  wait fails the render. Several asks: the shortest positive, else 0.
- First poll: `d` from the marker. Refused: writing the first render's ask
  into the start comment, which is written before the content renders.
- Header `X-Templstack-Poll: MS` on 200 and unchanged 204; the failure
  backoff uses the current interval; zero waits for an argument change,
  `Refresh()` or a frame.

### 12. C: digest and unchanged answer

- Server: SHA-256 of the HTML after two normalizations, first 16 bytes,
  unpadded base64url (22 characters). The render's token is removed, only
  when it is not empty. Each ` nonce="N"` of the render's own nonce N
  (`templ.GetNonce`, HTML-escaped) is written as ` nonce=""`, only when N is
  not empty, as the head digest leaves nonce values out: without it, shard
  content under a per-request nonce never matches and the 204 is silently
  lost. The nonce is replaced as a whole attribute, never as bare text, so a
  short nonce cannot erase content and make two different answers equal.
  Another use of the nonce value only costs the 204. A request digest of
  another form is ignored; equality is not secret.
- Answer: 204, `X-Templstack-Digest` echoed, `Cache-Control: no-store`, the
  poll header when asked, no token, no body. Refused: `ETag` and 304.
- Browser: after applying a 200 with nothing kept, the instance stores the
  digest and the request body it would send then. A later request carries
  the digest only when its body equals that text. Refused: digesting in the
  browser (`crypto.subtle` needs a secure context).
- Documented side effect: a script's changes to text or attributes inside
  the shard survive an unchanged answer.

### 13. Files

New: `ui/live.go` (API), `ui/livehub.go` (registry, rate, generations,
count), `ui/liveserve.go` (endpoint, checks, writer), `ui/shardpoll.go`
(`PollIn`, digest), `browser/live.js` (registry, connection, frames, causes,
visibility, reconnect). Each below 800 lines; `ui/shardserve.go` (468) gains
about 30. Tests in sibling files.

## How each mistake fails closed

- **`ui.Invalidate` of a shard not live:** panic in development and tests;
  in production a logged error and the error hook, never a crash.
- **A name the visitor may not see, of another tree, unknown or not live:**
  left out of the open frame alike; no frame ever; content needs a shard
  request, which middleware checks again.
- **Access ends during a connection:** frames at most until the maximum
  age; never content.
- **Middleware that renews a session, or panics for one name:** cookies
  dropped per run (a session deletion kept); the panic drops that name only.
- **Forged or malformed frame:** the connection ends as `lost`; nothing is
  rendered from it.
- **Proxy that buffers, wrapper without `Unwrap`:** frames late; missing
  pings make the browser reconnect; documented.
- **Refusal by the checks:** final for the page, reported once.
- **Full server, proxy 503 during a deploy:** retried slowly, never given
  up.
- **Server gone:** shards show `network` once; waits capped at 30 s; no
  runtime log per attempt.
- **Flood of connections:** the total count before body and middleware;
  dead peers end at the maximum age.
- **Deploy:** hidden pages make no request; a visible page reloads once.
- **`PollIn` outside a shard, in a shard without `ui.Every`, negative:** the
  render fails, naming the reason; out-of-range values are clamped.
- **Digest of another form, or a 204 to a request without one:** full
  answer on the server, `malformed response` in the browser.

## Risks / Trade-offs

- [Visibility churn] Switching tabs closes and opens a connection, with up
  to 64 middleware runs each time. → No render unless a generation moved; a
  grace before closing can come later if measured.
- [Restart herd] Every generation moves on restart. → First wait spread over
  5 s, 4 requests per page, most answered 204.
- [Six connections] Several visible windows of one browser on plain
  HTTP/1.1 each hold one; development mode adds one per tab. → Documented;
  the shared connection can come later in the browser alone.
- [Generation in markers] A parent shard's digest changes when a nested live
  shard's generation moves. → Fewer 204s for such parents only.
- [Nil request in the error hook] A hook that dereferences `r` without a
  check panics for kind `live`. → The hook's panics are recovered and
  logged; documented.
- [Streams keep `Shutdown` waiting] → The recipe uses a timeout;
  `add-lasting-streams`.

## Migration Plan

Nothing to migrate: shards without `ui.Live` and `ui.PollIn` behave as
before; their answers gain `X-Templstack-Digest`. Rollback: revert.

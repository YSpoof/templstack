# Live shards

A live shard is rendered again when the server says so, from any goroutine,
with no request at hand: a job's progress shown in every open window, a
photo a phone uploaded shown on the desktop page, a payment's state shown
to the one account it belongs to. `docs/shards.md` covers shards in
general; `examples/live` is a whole tool built this way, with an inbox per
account on its `/inbox` page. The page's live connection also carries the
server events its handlers listen to (`docs/serverevents.md`) and the
values of its restarting streams (`docs/streams.md`), so a visible page
holds one lasting request whatever it shows.

Data the browser can render takes a live resource instead
(`docs/resources.md`, Live): `ui.Live()` given to a resource, the same
`ui.Invalidate` and `ui.InvalidateFor`, which take a shard or a resource,
and the same connection, generations, audiences, rate rule and 64-name
limit; a frame then makes the page ask again for the resource's sets, data
instead of HTML. A shard and a resource of one name are apart.

```go
var cards = ui.NewShard0("tool.cards", Cards, ui.Live())

func run(job *Job) {
	for job.Step() {
		ui.Invalidate(cards) // every visible page that shows the cards asks again
	}
}
```

## What it does

[`ui/live.go`, `ui/livehub.go`, `ui/liveserve.go`, `browser/live.js`]

- `ui.Live()` is a shard option, beside `ui.Debounce` and `ui.Every`; given
  twice it panics when the program starts. It takes `...ui.LiveOption`:
  `ui.Reconnect(d)` bounds the wait after a lost connection ("Causes and
  retries"); `ui.Audience(fn)` scopes its frames to one visitor or account
  ("Audiences").
- `ui.Invalidate(s)` tells every open page that shows `s` that it is stale,
  whatever its audience; `ui.InvalidateFor(s, audience)` tells only the
  pages of that audience.
  Both take a `ui.Refreshable`, the type of every shard and resource of any
  argument count (`cx.Refresh` and `ui.Refreshes` take it too), so a helper
  serves both:

  ```go
  func changed(it ui.Refreshable) { ui.Invalidate(it) }
  changed(cards)   // a shard
  changed(counter) // a resource
  ```

  It is safe from any goroutine, inside a request or not, and never waits for
  a connection: a client that stopped reading holds neither the call nor the
  other pages. A procedure of one route tree may invalidate a shard of
  another: the call is the server's own, and it reaches the pages of every
  handler.
- The page then renders each instance of the shard again with an ordinary
  shard request, with its own arguments, through the shard's middleware, as
  `Refresh()` and polls do: no busy mark, navigation's prefetched pages kept.
  A procedure that changed a live shard's data needs `ui.Invalidate` only;
  `cx.Refresh(s)` as well makes the calling page ask twice.
- `ui.Invalidate` of a shard registered without `ui.Live` (or never created)
  is a mistake: it panics in development mode and in a test binary, naming
  the shard and `ui.Live`; otherwise it does nothing, logs one error per
  mistake and tells the error hook once, with kind `live`, the shard's name,
  status 0 and a nil request (`docs/serveranswers.md`, `ui.OnError`).
  `ui.InvalidateFor` fails the same way for those, and for a shard without
  `ui.Audience`, an empty audience or one over 256 bytes.
- At most one frame per shard every 100 ms, and one per audience of a shard
  with `ui.InvalidateFor`: the first invalidation after a quiet interval
  goes out at once, later ones in the interval make one more frame at its
  end, so the last call is always followed by a frame. A busy audience
  delays no other; a frame for everyone starts each audience's interval. The interval runs on the caller's clock: fake time in a
  `testing/synctest` bubble (`docs/testingfeatures.md`).
- A live shard can also be polled (`ui.Every`): a request a frame causes
  restarts the poll timer.

## Visible pages only

A page holds its connection only while it is visible, also when only its
restarting streams ride it: they stop while it is hidden. It closes it when
`document.visibilityState` turns `hidden` and on `pagehide`, and connects
again when it is shown (or on `pageshow` while visible). A page opened in a
background tab connects when first shown; its live shards stay as rendered
until then. Since a page with an open fetch may be kept out of the
back-forward cache, the connection is closed before the page is left, and a
page restored from that cache connects again. A hidden page sends no
runtime request at all, so a deploy while it is hidden reloads it only when
it is shown (its connection is answered 412, as any request of an older
page).

## Generations

Each live shard has a generation, a random whole number from 1 to
2^53 - 1, drawn anew for every frame written for it; an audience
invalidated since the shard's last frame for everyone has one of its own,
drawn the same way. Generations have no order: neither a gap nor a step
between two tells how many frames were written, for that page's audience
or any other. The shard's start comment carries the generation for the
page's audience, `live=GEN`, written before the content renders, so a
rendered page never holds a generation newer than its content. A kept
layout's instance takes the generation of each page a navigation in place
shows (`docs/layouts.md`, A layout's shards); a destination fetched ahead
may carry an older one than the instance holds: it then asks once more,
needlessly, and never shows older content. The page lists each live
name with the generation its instances share, set by every frame it
receives, or 0 when they differ, which never matches; on connect the server
sends a refresh frame for each name whose generation for the connection's
audience differs, and only those. So a page shown again, a reconnection
after a loss and a planned reconnection all render exactly what changed
meanwhile, once. A restart draws every generation anew and forgets the
audiences: every page renders every live shard once (spread as below),
unless a draw matches, with a chance of about 2^-53. Missed frames are not
replayed. A navigation that keeps the layouts (`docs/layouts.md`) compares
too: a layout's live shard asks again only when the destination's start
comment names another generation than the one it holds, or its last request
failed, and then holds that one; on a page that names its visitor the
generation and the content are not part of the frame digest (`docs/layouts.md`,
"The rule"), on any other page they are.

Content that replaces content while the connection is kept (a refresh of
the page, a navigation in place, a shard's answer that holds a live shard
or reads a live resource) may have been rendered before a frame that the
content it replaces took, or one the server merged into a later frame
(it sends one frame per name with the generation current when it writes):
no frame comes for it. The connection knows the generation current of each
name it lists: the one it listed (the server compared it), then the latest
framed. A live shard or resource that joins, or whose results a render
filled, with another generation asks once, through the requests frames
cause, for every set it shows; with that one it asks nothing, and so does
one that joins while the connection is not open (the next connection lists
it). Generations have no order, so a render made after a change whose frame
is still on its way asks once needlessly; it keeps its render's generation,
and that frame, when it comes, asks nothing of it. So a page shown after
such a race ends showing the latest state, with at most one request per
live instance.

## The connection on the wire

`POST /_templstack/live`, with `X-Templstack-Request: 1`, the page's build
in `X-Templstack-Page`, `Content-Type: application/json` and the body
`{"shards": {"tool.cards": 4294967300}, "resources": {"queue.rows": 7},
"events": ["player:toast"]}`, the live resources and the events only when
the page shows or listens to one. The checks are those of a shard
request: 403 (cross-site, origin), 405, 403 (header), 412 for a page of another
build, 415. Then at most 1000 connections in the program (503,
`Retry-After: 60`, one warning a minute), counted before the body is read
and before any middleware runs; then the body, read within 10 s: at most 64
names, shards, resources and events together, each shard and resource with a generation from 0 to
2^53 - 1, at most 64 KiB; another
body, or one late, gets 400, a larger one 413.

The answer is 200 `application/x-ndjson`, `Cache-Control: no-cache,
no-transform`, `X-Accel-Buffering: no`, `X-Content-Type-Options: nosniff`,
one JSON array per line:

| Frame | When |
| --- | --- |
| `["open", ["tool.cards"], [], 30000, "k3J9…"]` | first: the shards kept, the server events kept, the bound of the wait after a loss in milliseconds (the smallest `ui.Reconnect` among them, else 30000) and the connection's id, 22 characters of base64url (16 random bytes) |
| `["refresh", "tool.cards", 4294967301]` | a name and its new generation |
| `["event", "player:toast", "Saved"]` | a server event the connection kept, and its detail (`docs/serverevents.md`) |
| `["names", ["tool.log"], [], 30000, "Zm9v…"]` | after an update of the names (below): the shards and server events kept of the new names, the bound and the update's token; every frame before it is of the old names, every one after of the new |
| `["resource", "queue.rows", 9]` | a live resource and its new generation; the open and names frames then end with the live resources kept, `[..., "k3J9…", ["queue.rows"]]`, when the body listed `resources` |
| `["attach", 3, "{Pos:i}"]`, `["value", 3, {"Pos":"1"}]`, `["end", 3]`, `["fail", 3]` | the frames of a restarting stream the page attached as id 3: its type once, then each value without it, then its end (`docs/streams.md`) |
| `["ping"]` | every 15 s, whatever other frames were written |
| `["reconnect"]` | at the maximum age, 10 min plus up to a tenth, or when the session the connection's request carried, or one its checks started, was ended (also by `ui.EndSessions` from another request) or started anew, also while its body was arriving or its checks ran (then right after the open frame); the server closes |
| `["shutdown"]` | when `http.Server.Shutdown` starts; the server closes |

Every frame is an array whose first element is its kind. A shard's frames
carry only its name and a generation; an event's detail is text, which the
page dispatches on its window. The browser renders nothing from a frame:
an unknown frame, a frame of a stream id it never gave, a malformed line, a
line over 4 KiB (a stream's value line: its frame limit, 1 MiB, and 32
bytes) or 45 s without a line ends the connection as lost, and so does an
open frame's bound outside 1000 to 30000. In development mode the browser
reports once
each listed name that the open or names frame leaves out; one that keeps
none of the names listed ends the connection as refused. A connection that
lists none, for restarting streams only, stays open.

When the page's live names change while its connection is open (a region
swapped under kept layouts, `docs/layouts.md`), the connection keeps going:
`POST /_templstack/live/names`, `{"conn": CONN, "token": TOKEN, "shards":
{...}, "events": [...]}`, with the request checks and body limits of the
connection, lists the whole new set; TOKEN is 16 random bytes in base64url
that the names frame repeats. Each name passes the tree check and its chain again, the
names kept before too, and the request must carry the connection's session,
as an attach must. 204: the connection writes the names frame; a name in
both sets keeps its frames, none lost or doubled; attached streams go on;
a shard new to the connection whose generation moved gets a refresh after
the frame. 409: a connection unknown to this process, ended, of another
session, or with an update already under way. The page sends one update at
a time and then the latest names; any answer but 204, or none within
15 s, makes the connection anew, and so does a names frame without the
token of its own update under way. A 412 is a page of another build, as for
the connection: it reloads, or, kept by the visitor, shows `refused`.

A live shard that a shard's answer brings joins the page's connection,
opening it when none is open, and leaves when it is rendered out; the
connection closes when nothing live is left. A page that shows no live shard
opens no connection: a live shard that should exist only while some content
is shown belongs inside a plain shard that renders it, not in a live shard
that renders nothing (a live shard on the page keeps the connection open
whatever it renders).

A restarting stream attaches to the connection with its ordinary stream
request and `X-Templstack-Attach: CONN.ID`, ID a number the page chose
(`docs/streams.md`); the server answers 409 `X-Templstack-Attach: stale`
for a connection unknown, ended or of another session, `full` beyond 32
streams. `POST /_templstack/live/detach`, `{"conn": CONN, "streams": [ID]}`,
with the request checks of the connection and no chain, stops streams of
that connection (204, whatever it found); the page sends it with
`keepalive` when it releases a stream's handler.

## Causes and retries

Every end has a cause, shown on the `html` element as `data-templstack-live`
(`connecting`, `open`, or the cause) and logged by the server at debug
level. The attribute is the connection's signal for styles and scripts; there
is no event for it.

| Cause | When | Next |
| --- | --- | --- |
| `reconnect` | `["reconnect"]` | at once; nothing in the console. One that ends a connection which brought no frame after its open one, right after another reconnect end, waits as `lost` (1 s doubling to the bound, plus up to a tenth), so a faulty server does not get a connection per round trip |
| `hidden` | the page is hidden or left | when it is shown |
| `shutdown` | `["shutdown"]` | after a uniform 0 to 5 s, never shortened, then as `lost` |
| `lost` | network error, end without one of the two frames above, a bad line, 45 s of silence, another status | 1 s doubling to the bound (30 s, or `ui.Reconnect`'s), plus up to a tenth, never past the bound; back to 1 s only after a connection stayed open 30 s; at once on a hint (below) |
| `capped` | 429 or 503 | `Retry-After` (1 s to 10 min), else 60 s doubling to 10 min; never shortened |
| `refused` | 400, 403, 404, 405, 413, 415, an open or names frame that keeps none of the names listed (its restarting streams then read directly); a 412 of a page the visitor kept at a leave guard's question (a reload goes otherwise) | never again from that page, also when shown again, until its live names change |

While a page waits after a `lost` end, it tries at once on a hint that
the server answers again: the window's `online` event, the page shown
(`visibilitychange`, `pageshow`), or a successful (2xx) answer of the server to
another request of the runtime (a shard, procedure or stream request); a page
of this build fetched by navigation counts too, whatever its status. Such an
answer counts only when the last attempt got no HTTP answer at all (a network
error): after an error status, or a connection cut once open, the server is
known to be reachable and the live request itself fails, as behind a proxy that
answers it 502 or cuts it, so the backoff stands. At most one such attempt a
second; one that fails continues the backoff where it was. A connection that
opens renders each live instance whose `Failed()` is set again, also with no
frame for it: a server that kept running through a network loss sends none.

`ui.Reconnect(d)`, given to `ui.Live`, bounds the wait after a loss: the page
tries again at least every `d`, so it shows the current state at most about
`d` after the server answers again. `d` is from 1 s to 30 s; another value
panics, and so does the option given twice. The first wait stays 1 s. A page
uses the smallest bound among its live shards, which the open frame names, so
a page whose very first attempt fails waits by the default, 30 s. Every open
page tries that often while the server is down: keep a low bound for tools and
dashboards, as on a public site it is a burst of connections when the server
comes back.

```go
var cards = ui.NewShard0("tool.cards", Cards, ui.Live(ui.Reconnect(5*time.Second)))
```

A banner while the page reconnects:

```css
html:is([data-templstack-live="lost"], [data-templstack-live="shutdown"]) .reconnecting { display: block; }
```

A full server or a proxy's 503 during a deploy is retried slowly, never
given up. When the first attempt after a `lost` or `shutdown` end fails,
each live instance renders once, so its `Failed()` reads `network` and
`templstack:error` fires: that is how a page learns the server is gone. The
console gets one warning when that attempt fails, one when capped, one
message when a connection opens after a warning, and one error per refusal;
nothing per attempt (the browser itself still logs each failed request).

After a restart every page reconnects and every generation moved: at most 4
frame-caused shard requests are under way per page, the others wait in
document order. An instance that applied an answer since the page loaded
sends its digest, and its answer is unchanged when its content is
(`docs/shardoptions.md`, "Unchanged answers"); one shown as the page rendered it
sends none and gets the whole content. A frame for an instance with a request under way sends
one more after it, never aborting it; one with a request queued, or a lazy
shard not seen yet, sends nothing.

## Who may listen

At connect, after the checks above, each listed name is kept only when it is
a live shard that the handler's route tree serves and its own middleware
chain hands on a request for it: the chain runs once per name on a copy of
the connection's request with the path `/_templstack/shard/NAME`, what a
shard's middleware sees for a shard request (`docs/shards.md`, Middleware),
and an empty body; its answer is discarded. A middleware that needs the
request's body or a form value refuses here. Unknown names, names of another
tree, shards that are not live and names the chain refuses are left out of
the open frame alike, with the same answer: the frame tells nothing the
shard endpoint does not tell the same visitor. A panic in one name's chain
is logged and told to the error hook (kind `shard`), that name is left out,
and the others are served.

Access that ends during a connection (a revoked role) is bounded by the
maximum age, at most 11 minutes: frames of a name kept at connect may arrive
until then. The end of a `ui.StartSession` session, by a sign-out or by
`ui.EndSessions`, ends its connections to this process at once. A frame never has
content: its shard request passes the middleware (`ui/live_test.go`, `TestLiveSignOut`).

The chain runs of one connect are the runs of one HTTP request
(`docs/middlewareruns.md`, How often a middleware runs): they share its record,
so a later run reads the cookies an earlier one set, the session it started
and the values `ui.OncePerRequest` kept, and the cookies they set, a
refusing run's included, go out with the connection's answer, before its
first frame; a run that panics or answers 5xx sends none of its own. A store that slides a
session's expiry on each request slides it once per listed name of its chain
at each connect and once per frame-caused shard request. A chain cannot skip
the checks by path, which is the shard's: it tells one by its empty body
(`r.ContentLength == 0`).

## Audiences

A live shard without an audience is for content every visitor shares: a
frame reaches every page that kept the name, and each costs a render in
every connected page that shows the shard. One whose content belongs to a
visitor or an account takes `ui.Audience`, and the code that changes it
calls `ui.InvalidateFor`:

```go
var payment = ui.NewShard1("pay.status", PaymentStatus,
	ui.Live(ui.Audience(func(ctx context.Context) string { return accountOf(ctx) })))

// in the webhook's handler, after the signature is checked and the payment stored:
ui.InvalidateFor(payment, event.AccountID)
```

- `fn` names whom a page belongs to, an account's id: it runs with the
  request's context after the shard's middleware once per name at each
  connect, and with the render's context each time the shard is placed.
  Read `ui.Session` and the application's store there, and keep it cheap.
  `""` means no audience: only `ui.Invalidate` reaches that page. The
  audience never comes from the browser, and the wire is the same: a frame
  names the shard and a generation, and each render is an ordinary shard
  request through the middleware.
- `ui.InvalidateFor(s, audience)` frames only the connections that kept `s`
  for `audience`; other pages learn nothing, not even the timing, except at
  the bound below.
  `ui.Invalidate(s)` still reaches every page and clears the audiences'
  generations. A page of the audience hidden at the call (the visitor is in
  another tab) renders the shard when it is shown, through its generation.
- An audience over 256 bytes, or a panic of `fn`, refuses that name at
  connect, logged and told to the error hook (kind `shard`) as a panicking
  middleware is; at placement it fails the render as an error of the
  shard's content does. `ui.Audience` given twice, or with a nil function,
  panics when the program starts, as `ui.Reconnect` does.
- Sign-in and sign-out: a connection keeps the audience it was made with.
  An answer whose request started a session (`ui.StartSession`, `ui.RenewSession`), or ended
  one the request carried (`ui.EndSession`), carries `X-Templstack-Live:
  reconnect`, whatever its status. On an answer to a request of the runtime
  (a procedure, a form submitted in place, a shard) or on a page fetched by
  navigation in place, the page makes its connection again, retrying names
  refused before; a document load connects anew anyway. The live
  connection's own answer carries it when its checks started or ended the
  session, and is not acted on, or the page would connect in a loop.
  After a sign-out, frames of the old audience may arrive until the page
  connects again; they only cause renders, which see the signed-out
  session. The connection records the session its answer leaves the
  browser with: the one its request's cookie carried, unless its checks
  started or ended one; such an answer, unless it is a connection's own, also ends
  every other connection of this process that carried the old session with
  `["reconnect"]`. One still sending its body or at its checks counts as
  one that carried it: it gets `["reconnect"]` right after its open frame,
  or, when its checks kept none of the names it listed, an answer that ends
  without a frame, which the page takes for a loss and connects again.
- The browser's other tabs hear of it from the tab that noticed
  (`browser/sessionNews.js`, over `BroadcastChannel`), on any replica, with a
  session or none. A tab sends news for an answer with that header, and, with
  the visitor's tag, as a document starts; it ignores only the last tag it
  knows, its page's or the last news' (none after news without one or of no
  visitor). On news a tab drops the pages it fetched ahead, makes its
  connection again and asks every live shard and resource again, moved or not,
  also when the server is full or refuses it; a hidden or back-forward cached
  tab when shown. The asks are spaced 1 s, doubling to 30 s, from 1 s again
  after a quiet minute. A redirect in the answer to one is not followed, unless
  the tab would have asked without the news (`docs/sessions.md`, What navigates
  a tab nobody touched). No such ask sends a message, nor an attach a stream's
  last one caused; a call an `Effect` or `on.Visible` in its answer makes does,
  if it changes the session: a round each where every request starts one.
- What stays the old account's until the visitor acts, in every tab: what is
  not live (ordinary shards, resources read once, the page's own markup);
  and in the tab that itself signed out, or in, and stayed in place, live parts
  whose generation did not move. No news is sent by a sign-out that lands on a
  page a shared cache may keep or without the runtime, or without `BroadcastChannel`. A
  session in the application's own cookie sends it with `ui.SessionChanged`,
  also from a page without the runtime (`docs/ownsessions.md`).
- Gaps that stay, each closed by the connection's maximum age, 11 minutes
  at most:
  - an application that starts a session on every request remakes the
    connection after every answer, and its other tabs ask again: each start
    makes a new token, so the framework cannot tell it from a sign-in;
  - when the checks of one shard end the session at connect, the shards
    checked before it keep the old audience;
  - a cookie written with `http.SetCookie` is not seen by the framework, and
    no other change of audience (a role, an account switched in the store) is
    either, unless `ui.SessionChanged` tells it (`docs/ownsessions.md`).
- A shard keeps at most 100 000 generations of its audiences. When one more
  would be added, the shard drops them all and draws a new generation of
  its own, without a frame to the others: every page of that shard renders
  once at its next connect, an extra render, never a missed change. The
  audience being invalidated still gets its frame. Other pages of that
  shard can tell that the bound was reached: at most one signal per 100 000
  fresh audiences of the same shard. Call `ui.InvalidateFor` only for
  audiences that exist, never for a string a visitor chose.
- In development mode the first render of a live shard without
  `ui.Audience` that reads the session logs a warning naming it.

Several replicas share nothing: each keeps its own generations. The
application's bus carries the invalidation to every replica, where one
goroutine listens and calls `ui.InvalidateFor`:

```go
go func() {
	for event := range bus.Subscribe(ctx, "payments") {
		ui.InvalidateFor(payment, event.AccountID)
	}
}()
```

A page that reconnects to another replica renders its live shards once, as
across a restart.

## Limits

| Limit | Value |
| --- | --- |
| live connections in a program | 1000, a page with only restarting streams included; one more gets 503 with `Retry-After: 60`, and the page's restarting streams read directly |
| names per connection | 64, shards and events together (400 beyond; the browser lists the first 64 in sorted order, shards first, and reports it once) |
| events queued per connection | 64; one more ends the connection as lost |
| attached streams per connection | 32; one more is answered 409 `X-Templstack-Attach: full`, and the page reads it directly |
| a detach | 32 ids, 1 KiB of body |
| connection body | 64 KiB (413), read within 10 s (400); an update of its names too |
| updates of a connection's names | one checked at a time (409 beyond); the page sends one at a time and waits 15 s for its answer |
| a line, as the browser reads it | 4 KiB |
| maximum age | 10 min plus up to a tenth |
| ping | every 15 s; the browser gives up after 45 s without a line |
| frames per shard | one per 100 ms, with a trailing frame; the same per audience |
| an audience | 256 bytes |
| generations of audiences per shard | 100 000; beyond, the shard drops them and renders once in every page at its next connect |
| frame-caused shard requests per page | 4 under way |
| wait after a loss | 1 s doubling to 30 s, or to `ui.Reconnect`'s bound (1 s to 30 s); never past it |
| early attempts after a loss | one per second at most |
| a frame's write deadline | 10 s |

The limits are constants. Behind a reverse proxy, a per-client limit of the
proxy (nginx `limit_conn`) is the defense per visitor: the total limit is
counted before any authentication, so one client can fill it, and a full
server answers 503, which pages retry slowly. A client that sends the
headers and stalls the body gives its place back after 10 s, also on a
server without `ReadTimeout`; one that sends its body holds its place as
long as it reads frames, as any visitor. The connect checks run each listed
name's chain, up to 64 runs, bounded only by the request's context: a
middleware that blocks holds a counted place until the client leaves, so
bounding its own waits is the application's middleware's duty.

## Servers and proxies

- Each frame is flushed through `http.ResponseController` with its own write
  deadline of 10 s, cleared again after the flush: on HTTP/2 a deadline
  left set resets the stream when it passes, though no write is pending.
  A write that blocks on a full buffer fails after it and ends the
  connection. The answer's end, which `net/http` writes after the handler
  returns (HTTP/1.1's last chunk), gets the same deadline. The server's `WriteTimeout` does not apply: the connection
  clears it before its checks, so checks slower than it (a slow
  middleware) do not reset an HTTP/2 stream before the first frame, and a
  held connection outlives it on HTTP/2 and HTTP/1.1
  (`ui/livedeadline_test.go`).
- `ReadTimeout`: the body has a read deadline of 10 s, or the server's
  `ReadTimeout` when that is shorter, and is read to its end; the deadline
  is cleared then, so a connection outlives the server's `ReadTimeout`
  (`TestLiveNetReadTimeout`, `ui/livestall_test.go`).
- A client gone without closing is not noticed by the pings, which never
  fill a buffer: TCP notices it after minutes, or the server at the maximum
  age, plus the write deadline at most. It counts toward the total until
  then.
- A response writer wrapper must have `Unwrap` for the flushes and the
  deadlines; without them, and behind a proxy that buffers, frames arrive
  late and the missing pings make the page reconnect. A wrapper that hides
  the deadlines leaves the body to the server's `ReadTimeout`: without one,
  a client that stalls its body holds its place. Proxies must pass the
  answer through unbuffered (`X-Accel-Buffering: no` does it for nginx) and
  allow an idle read of at least 15 s.
- In development mode a page also holds the development event stream: with
  plain HTTP/1.1 a browser holds at most six connections per host, which
  several windows of one browser can reach.

## Shutdown and quitting a local tool

Live connections end when `http.Server.Shutdown` starts: each gets
`["shutdown"]` and closes, so `Shutdown` does not wait for them
(`TestLiveShutdown`). A connection whose request the server reads only
after `Shutdown` began registers too late to hear it, as a stream does: it
lasts until the shutdown's context ends. Streams end at `Shutdown` too
(`docs/streams.md`); other requests may still hold it, so give `Shutdown` a
context with a timeout. A local tool that quits on a button follows this
recipe, built in `examples/live`:

```go
var (
	stopping atomic.Bool
	stopped  = make(chan struct{}) // closed once Shutdown returned
)

var stop = ui.NewProc0("tool.stop", func(cx *ui.Cx) string {
	cx.Redirect("/stopped") // this page leaves at once
	if stopping.Swap(true) {
		return "" // called again: one quit, stopped is closed once
	}
	jobs.AbortAll()
	ui.Invalidate(cards) // each live shard of the tool's pages
	ui.Invalidate(log)
	go func() {
		time.Sleep(2 * time.Second) // visible pages ask and follow
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx) // a timeout: a connection may still hold it
		close(stopped)
	}()
	return ""
})

func main() {
	// ...
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-stopped // ListenAndServe returns when Shutdown starts, not when it ends
}
```

Every live shard renders `@ui.Redirect("/stopped")` while `stopping` is set,
and the recipe invalidates every live shard, since a page learns only
through a shard it shows. A page whose live shards were not invalidated
keeps its content until its connection ends with `shutdown` and its first
reconnection fails, when its live shards fail with `network`. A page with no
live shard learns at its next request. A page hidden through the grace
period learns when it is shown: its connect fails, its live shards fail with
`network`, and `data-templstack-live` reads `lost`.

The stop procedure is called by anyone who can load the page, as any
procedure: the tool of the example listens on a loopback address behind
`ui.Hosts`. A tool reachable from other machines guards it with the
middleware of its directory (`docs/security.md`, Procedures).

## Later

Not in this version, each possible without changing the API or the wire: a
connection shared by the tabs of a browser, configurable limits, an idle
pause, sharing the connection with the development event stream.

# live-shards Specification

## Purpose

Lets the server tell open pages that a shard is stale, from any goroutine and
without a request at hand, so every visible page that shows it asks for it
again through an ordinary shard request.

## Requirements

### Requirement: Live shards at registration
`ui.Live()` SHALL be a shard option that makes the shard live. It SHALL take
a variadic list of `ui.LiveOption` values: `ui.Reconnect` and `ui.Audience`.
The start comment of a live shard SHALL carry the word `live=GEN`, GEN the
shard's generation when the comment was written. `ui.Reconnect(d)` SHALL
panic when `d`, rounded to milliseconds, is outside 1 s to 30 s, and
`ui.Live` SHALL panic when it is given twice, so both show when the program
starts.

#### Scenario: Live shard placed
- **WHEN** a program declares `ui.NewShard0("tool.cards", Cards, ui.Live())` and a page places it as instance 1 while its generation is 4294967300
- **THEN** its start comment reads `ts# TOKEN tool.cards 1 live=4294967300 []`

#### Scenario: Bound outside the range
- **WHEN** a program declares a live shard with `ui.Reconnect(500*time.Millisecond)` or `ui.Reconnect(time.Minute)`
- **THEN** the program panics when it starts, naming the range 1s to 30s

#### Scenario: Bound given twice
- **WHEN** a program declares `ui.Live(ui.Reconnect(2*time.Second), ui.Reconnect(5*time.Second))`
- **THEN** the program panics when it starts, saying the option is given twice

### Requirement: Generations of a live shard
Each live shard SHALL have a generation: a whole number from 1 to 2^53 - 1,
drawn at random when the process first uses the shard and again for every
frame written for it, so a page can tell whether frames were written since
it rendered and no two generations tell how many.

#### Scenario: Frame moves the generation
- **WHEN** a frame is written for `tool.cards`
- **THEN** a page rendered afterwards carries another generation for it than a page rendered before

#### Scenario: Restart
- **WHEN** the process restarts without any frame written
- **THEN** pages rendered by the new process carry another generation for `tool.cards` than pages of the old one

### Requirement: Invalidating a live shard
`ui.Invalidate(s)` SHALL write a frame naming `s` to every open live
connection that kept the name, whatever the audience of each. It SHALL be
safe from any goroutine, inside a request or not, and SHALL return without
waiting for any connection. With no such connection, it SHALL still move the
generation by the rate rule.

#### Scenario: Job progress
- **WHEN** a job's goroutine calls `ui.Invalidate(cards)` while two pages hold connections that kept `tool.cards`
- **THEN** both connections receive a frame for `tool.cards`

#### Scenario: Slow client
- **WHEN** one connection's client stopped reading
- **THEN** `ui.Invalidate` still returns at once and the other connections receive their frame

#### Scenario: Every audience
- **WHEN** `ui.Invalidate(payment)` is called while pages of accounts `a1` and `a2` and a signed-out page hold connections that kept `pay.status`
- **THEN** all three connections receive a frame for `pay.status`

### Requirement: Invalidate on a shard that is not live
`ui.Invalidate` of a shard never created or registered without `ui.Live`
SHALL panic in development mode and in a test binary, naming the shard and
`ui.Live`. Otherwise it SHALL do nothing, log an error once per shard, and
tell the error hook once with kind `live`, the shard's name, status 0 and a
nil request.

#### Scenario: Development mode
- **WHEN** `ui.Invalidate(results)` is called in development mode for a shard registered without `ui.Live`
- **THEN** it panics with a message naming `hello.results` and `ui.Live`

#### Scenario: Production job goroutine
- **WHEN** a job goroutine of a production build calls `ui.Invalidate(results)` twice on an error path
- **THEN** the process keeps running, one error is logged, and the hook is told once with kind `live` and a nil request

#### Scenario: A test binary
- **WHEN** `ui.Invalidate(shardNone)` is called in a test binary that is not in development mode, for a shard registered without `ui.Live`, and for one never created
- **THEN** it panics naming the shard and `ui.Live`, as it did when the test binary was told by package `testing` (`ui` `TestLiveMisuseDevelopment`)

### Requirement: Rate of frames per shard
The server SHALL write at most one frame per shard name per 100 ms. The
first invalidation after a quiet interval SHALL be written at once; later
ones within the interval SHALL make one more frame at its end, so the last
invalidation is always followed by a frame.

#### Scenario: Burst
- **WHEN** a live shard is invalidated 10000 times in one second
- **THEN** each connection receives at most 11 frames for it in that second, and one comes after the last call

### Requirement: Only names travel
A frame about a live shard SHALL carry nothing but the shard's name and its
generation. The browser SHALL fetch content with an ordinary shard request,
which passes the checks, the middleware and the render of a shard request
for that visitor. Missed frames SHALL NOT be replayed. The only content on
the connection SHALL be the details of server events and the values of
attached streams, each checked as their own requirements say.

#### Scenario: Guarded shard after sign-out
- **WHEN** a live shard behind a sign-in middleware is invalidated after the visitor's session ended, before the connection's maximum age
- **THEN** the browser's shard request is answered by the middleware and no content of the shard reaches it

### Requirement: The live connection request
A connection SHALL be `POST /_templstack/live` with the checks of a shard
request (405, 403, 412, 415) and a JSON body `{"shards": {NAME: GEN}}`,
optionally with `"resources": {NAME: GEN}` (live resources, see
`live-resources`) and `"events": [NAME...]` after it: at most 64 names of
all kinds together, GEN a whole number below 2^53, each name once, at most
64 KiB; another body SHALL get 400, a larger one 413. The answer SHALL be
200 `application/x-ndjson`, `Cache-Control: no-cache, no-transform`,
`X-Accel-Buffering: no`.

The page SHALL send this request without following an HTTP redirect
(`redirect: "manual"`). An HTTP redirect that
answers it, one of something before the framework, navigates nothing: the
connection ends as `lost` ("Causes of an end") and is tried again after 1, 2,
4, 8 s and so on. Made for another tab's news, such an attempt is no loss for
the restarting streams ("What only another tab's news makes a tab ask never
navigates it"). The update of a connection's names follows no redirect either,
and takes one for no answer.

#### Scenario: Missing header
- **WHEN** a connection request arrives without `X-Templstack-Request: 1`
- **THEN** the answer is 403 and no name is registered

#### Scenario: Too many names
- **WHEN** a connection request lists 65 names
- **THEN** the answer is 400

#### Scenario: Shards and events together
- **WHEN** a connection request lists 40 shards and 25 events
- **THEN** the answer is 400

#### Scenario: Visible page of another build
- **WHEN** a visible page of build `b1` connects to a server of build `b2`
- **THEN** the answer is 412 and the page reloads as for any stale runtime request

#### Scenario: An HTTP redirect of the live request
- **WHEN** the live request is answered with an HTTP redirect four times in a row
- **THEN** each time the page's state is `lost`, nothing navigates, and the next attempt comes after 1, 2, 4 and then 8 s (`browser/test/sessionNews.born.test.mjs`: `an HTTP redirect of the news' connection navigates nothing, and is tried again as after a loss`)

### Requirement: Frames of a live connection
The answer SHALL be one JSON array per line, its first element the kind:
`["open", SHARDS, EVENTS, BOUND, CONN]` first, `["refresh", NAME, GEN]` per
frame of a shard, `["resource", NAME, GEN]` per frame of a live resource,
`["event", NAME, DETAIL]` per server event, `["attach", ID, TYPE]`,
`["value", ID, VALUE]`, `["end", ID]` and `["fail", ID]` of an attached
stream, `["ping"]` every 15 s, `["reconnect"]` and `["shutdown"]`. When the
request body had a `resources` member, the open frame SHALL carry the kept
resources as a sixth element, `["open", SHARDS, EVENTS, BOUND, CONN,
RESOURCES]`. The browser SHALL treat a malformed line, an unknown kind, a
line over its limit or 45 s without a line as a lost connection.

#### Scenario: Idle connection
- **WHEN** a connection is open for 40 s without an invalidation
- **THEN** it has received the open frame and two `["ping"]` frames

#### Scenario: Unknown frame
- **WHEN** a line reads `["content","<p>x</p>"]`
- **THEN** the browser drops the connection as lost, and nothing is rendered from the line

#### Scenario: Open frame
- **WHEN** a page connects listing `tool.cards`, kept, and no event
- **THEN** the first line reads `["open",["tool.cards"],[],30000,CONN]` with a CONN of 22 base64url characters, another for each connection

#### Scenario: Open frame with resources
- **WHEN** a page connects listing the shard `uiLiveResTest.same` and the resources `uiLiveResConn.open` and `uiLiveResTest.same`, all kept
- **THEN** the first line reads `["open",["uiLiveResTest.same"],[],30000,CONN,["uiLiveResConn.open","uiLiveResTest.same"]]`

#### Scenario: Empty resources
- **WHEN** a page connects with `"resources":{}`
- **THEN** the open frame has a sixth element, `[]`

### Requirement: Frames for what moved
Right after the open frame, the server SHALL write `["refresh", NAME, GEN]`
for each kept name whose current generation differs from the one the request
sent, and none for the others.

#### Scenario: Shown after a change
- **WHEN** a page whose marker carries generation 7 for `tool.cards` connects after frames moved it to 9
- **THEN** the connection receives `["refresh","tool.cards",9]` after its open frame, and the card renders again once

#### Scenario: Shown with nothing changed
- **WHEN** a page connects with the current generations of all its names
- **THEN** no refresh frame follows the open frame and no shard request is sent

### Requirement: Who may listen
At connect, each listed name SHALL pass the tree check and, once per name,
the middleware chain of its shard for a request to that shard's own path,
`/_templstack/shard/NAME`, or of its server event for a request to
`/_templstack/event/NAME`, with an empty body. A name that is unknown, not
live, not an event declared with `ui.NewEvent`, of another tree, refused by
its chain, or whose chain panicked SHALL be left out of the open frame; the
middleware's answer SHALL be discarded.

#### Scenario: Signed-out visitor lists a guarded shard
- **WHEN** a signed-out visitor connects listing `admin.stats`, behind a sign-in middleware, and `tool.cards`, public
- **THEN** the open frame lists `tool.cards` only, and the connection never receives frames of `admin.stats`

#### Scenario: Middleware panics for one name
- **WHEN** the chain of `admin.stats` panics during the connect checks
- **THEN** the panic is logged and told to the error hook, `admin.stats` is left out, and the connection serves the other names

#### Scenario: Dropped names look alike
- **WHEN** one connection lists an unknown name, a shard of another tree, a shard that is not live and a shard its chain refuses
- **THEN** the four are left out of the open frame alike and the answer does not tell them apart

#### Scenario: Guarded event
- **WHEN** a signed-out visitor connects listing the event `admin:alert`, declared in a package behind a sign-in middleware, and `player:toast`, public
- **THEN** the open frame's events list `player:toast` only, and `ui.Emit(alert, "x")` writes nothing to the connection

### Requirement: Dropped names in the browser
In development mode the browser SHALL report once per name each listed name
the open frame leaves out. A page whose open frame keeps none of the names
it listed SHALL close the connection with the cause `refused`.

#### Scenario: Shard behind a middleware that needs a body
- **WHEN** a development page lists `admin.stats` and the open frame leaves it out
- **THEN** the console names `admin.stats` once

### Requirement: The connection's answer carries the cookies of its checks
The chain runs of a connect, one per live shard, live resource and server
event it lists, SHALL be runs of one HTTP request: they SHALL share the
connection's request record, so that a later run reads the cookies an earlier
one set (`ui.Cookie`), the session it started (`ui.Session`) and the values
`ui.OncePerRequest` kept. Every check SHALL run before the connection's answer
header, which SHALL carry the cookies of every run, a refusing run's included:
those set with `ui.SetCookie` or by starting or ending a session, and the
`Set-Cookie` lines the runs add to their writers, of which only the last of
each cookie, a name with its path and domain, SHALL be kept, before the
record's own cookies, so that a name set both ways ends with the record's
value. A run that panics, whose audience function fails or whose chain
answers 500 or above SHALL leave its item out and send none of its own
cookies, but a deletion of the session cookie, which SHALL be sent so a
sign-out is never undone, and the cookies set inside a `OncePerRequest`
function that returned, which stay with the kept value. A session ended by a
check SHALL leave every item on the connection, the answer deleting the
session cookie. What a chain hands on after its run ended (a
`http.TimeoutHandler` past its deadline) SHALL be ignored. Header lines of a
run other than `Set-Cookie` SHALL go nowhere, but for what a refusing live
shard's run says of the session in `X-Templstack-Session` ("The live
connection tells what a live shard's guard said of the session").

#### Scenario: Middleware renews the session
- **WHEN** a middleware calls `ui.StartSession` on every request it hands on and a page connects
- **THEN** the connection's answer sets the new session cookie, once (`ui` `TestLiveServeCookies`, `TestLiveConnectionSession`)

#### Scenario: Middleware ends the session
- **WHEN** a middleware calls `ui.EndSession` for an expired session during the connect checks
- **THEN** the connection's answer deletes the session cookie (`ui` `TestLiveServeCookies`)

#### Scenario: Runs share the record
- **WHEN** the first run of a connect sets the cookie `seen` and starts a session, and the second run reads them
- **THEN** the second run is on the same record, `ui.Cookie` reads `seen`, `r.Cookie` has none and `ui.Session` is the session started, and the answer sets the cookie and the session once each (`ui` `TestLiveConnectSharesTheRecord`, `TestMiddlewareRunsShareTheRecord`)

#### Scenario: A refusing run and a run that panics
- **WHEN** one item's chain sets a cookie, adds a `Set-Cookie` line and a `WWW-Authenticate` line, ends the session and answers 401, and another's chain sets a cookie, adds a `Set-Cookie` line and panics
- **THEN** both items are left out of the open frame, the answer carries the refusing run's cookies and its `Set-Cookie` line, then the deletion of the session cookie, and nothing of the other run nor the `WWW-Authenticate` line (`ui` `TestLiveConnectRefusedItemCookies`)

#### Scenario: A token refresh at a connect
- **WHEN** a root middleware refreshes an expired access token at a provider that revokes a used refresh token, and a page lists two live shards and two live resources, with and without `OncePerRequest`
- **THEN** with it the provider is asked once, every run hands on the refreshed identity and the answer sets the two new cookies once each; without it the provider is asked once per run, the later runs fail, and every cookie set goes out, each line once (`ui` `TestLiveConnectTokenRefresh`)

#### Scenario: A run that fails after a refresh
- **WHEN** the first listed item's audience function panics, or its chain panics, after the refresh was kept
- **THEN** the item is left out, the other items are on the connection, the provider was asked once and the answer sets the refresh's two cookies once each (`ui` `TestLiveConnectFailedRunKeepsTheRefresh`: `audience panics`, `chain panics`)

#### Scenario: A chain that answers 5xx
- **WHEN** a chain sets a cookie, ends the session, adds a `Set-Cookie` line and answers 502
- **THEN** its item is left out and the answer carries only the deletion of the session cookie (`ui` `TestLiveConnectServerErrorRun`)

#### Scenario: One line per cookie
- **WHEN** a middleware sets a fresh value on every run with `ui.SetCookie` and as `Set-Cookie` lines of two paths, and a page lists the most names
- **THEN** the answer carries one line per cookie, the value of the last run, in the order of their last runs (`ui` `TestLiveConnectOneLinePerCookie`)

#### Scenario: Session ended at connect
- **WHEN** the chain of the second of three live shards, whose audience is the session, ends a carried session
- **THEN** the three shards stay on the connection, the first keeps the audience of the ended session, the others have none, the connection belongs to no session and the answer deletes the session cookie (`ui` `TestLiveConnectSessionEnded`)

#### Scenario: A late hand-on
- **WHEN** a chain hands the check on from a goroutine of its own after its handler returned
- **THEN** its item is left out, the other items stay and the late run's result is ignored (`ui` `TestLiveConnectLateHandOn`)

### Requirement: Session reads in a live shard are reported
In development mode, a render of a live shard without `ui.Audience` that
reads the session SHALL log a warning once per shard: frames reach every
listener of the name, and each frame costs a render in every connected page.
The warning SHALL end with: give it ui.Audience, or every ui.Invalidate
renders it for every visitor. A live shard with `ui.Audience` SHALL NOT be
reported.

#### Scenario: Per-visitor live shard
- **WHEN** a live shard's component calls `ui.Session(ctx)` in development mode
- **THEN** one warning names the shard

#### Scenario: Per-visitor live shard with an audience
- **WHEN** a live shard registered with `ui.Audience` calls `ui.Session(ctx)` in development mode
- **THEN** no warning is logged

### Requirement: Maximum connection age
After 10 minutes plus a random part of up to a tenth, the server SHALL write
`["reconnect"]` and close the connection. The browser SHALL connect again at
once, so the checks of "Who may listen" run again; frames written in between
SHALL reach the page through "Frames for what moved".

#### Scenario: Session ended during a connection
- **WHEN** a visitor's session ends while their connection kept `admin.stats`
- **THEN** after at most 11 minutes the browser's new connection no longer receives frames of `admin.stats`

### Requirement: Planned reconnects are not failures
A reconnect after `["reconnect"]` SHALL start without a wait and SHALL
write nothing to the console and dispatch no failure event. Only when the new
connection fails SHALL it count as a lost connection. A `["reconnect"]` that
ends a connection right after another reconnect end, with no other end and no
frame after the open one between, SHALL wait as after a loss (1 s doubling to
the bound, plus up to a tenth), so that a server that answers every
connection with it does not get a connection per round trip; any other frame
after the open one (a ping included) or any other end SHALL make the next
reconnect immediate again.

#### Scenario: Maximum age reached
- **WHEN** a connection receives `["reconnect"]`, a frame is written for one of its names, and the new connection opens
- **THEN** the console holds nothing new, and exactly that shard renders again once

#### Scenario: Reconnect frames in a row
- **WHEN** each new connection receives `["reconnect"]` right after its open frame
- **THEN** the first reconnect connects at once and the following ones wait 1, 2, 4, 8, 16, 30 and 30 s (`browser` `live.reconnectLoop.test.mjs`: `consecutive reconnect frames wait doubling to the bound, the first at once`)

#### Scenario: No connection per round trip
- **WHEN** a server sends `["reconnect"]` right after every open frame, ten times
- **THEN** at most three connections are made without a wait (`browser` `live.reconnectLoop.test.mjs`: `reconnect frames right after each open do not make a connection per round trip`)

#### Scenario: Another frame resets the wait
- **WHEN** a connection receives a `["ping"]` or a refresh frame after its open frame and then `["reconnect"]`, after a reconnect that waited
- **THEN** the next connection is made at once (`browser` `live.reconnectLoop.test.mjs`: `a frame after the open one makes the next reconnect frame immediate again`)

### Requirement: Total connection limit
At most 1000 connections SHALL be open in a program, whatever they carry.
One more SHALL be answered 503 with `Retry-After: 60` after the request
checks and before the body is read or any middleware runs; the first
refusal in a minute SHALL be logged as a warning.

#### Scenario: Limit reached
- **WHEN** the program holds 1000 connections and another arrives
- **THEN** the answer is 503 with `Retry-After: 60`, its body is not read and no middleware runs

### Requirement: Dead clients
A connection whose client is gone without closing SHALL end at the latest at
its maximum age plus 10 s, and SHALL count toward the total limit until it
ends. A frame write that blocks SHALL fail after 10 s, a deadline that
replaces the server's `WriteTimeout`, and end the connection. The answer's
end, written after the handler returns, SHALL have the same deadline.

#### Scenario: Client vanished
- **WHEN** a client's machine leaves the network without closing its connection
- **THEN** the server ends that connection within its maximum age plus 10 s, and it counts toward the limit until then

#### Scenario: Client stops reading before the answer's end
- **WHEN** a connection's handler returns and its client no longer reads
- **THEN** the write of the answer's end fails after at most 10 s

### Requirement: Connections survive the read timeout
A connection SHALL stay open past the server's `ReadTimeout` once its body
was read.

#### Scenario: Server with a read timeout
- **WHEN** the server sets `ReadTimeout` to 1 s and a page holds a connection for 5 s
- **THEN** the connection is still open and receives frames

### Requirement: The body is read within a deadline
A connection's body SHALL be read within 10 s, or the server's `ReadTimeout`
when that is shorter, also on a server without `ReadTimeout`, over HTTP/1.1
and HTTP/2. A body that does not arrive in time SHALL end the request and
give back its place in the total count. The deadline SHALL be cleared once
the body was read.

#### Scenario: Stalled body
- **WHEN** a client sends a connection's headers and half its body, then nothing, to a server without `ReadTimeout`
- **THEN** the request ends within 10 s and the connection no longer counts toward the total limit

### Requirement: Shutdown ends live connections
When `http.Server.Shutdown` starts, every live connection of that server
SHALL receive `["shutdown"]` and close, so `Shutdown` does not wait for
them.

#### Scenario: Server stopping
- **WHEN** a program calls `server.Shutdown(ctx)` while three pages are connected
- **THEN** each connection ends at once and `Shutdown` does not wait for them

### Requirement: Causes of an end
Every end of a connection SHALL have one cause of a closed list: `reconnect`,
`capped`, `refused`, `shutdown`, `lost`, `hidden`. The `html` element SHALL
carry `data-templstack-live` with `connecting`, `open` or the cause, also
across a navigation in place, which SHALL neither copy nor remove it, and
the server SHALL log each end with its cause at debug level.

#### Scenario: Server shutting down
- **WHEN** the server stops while a page is connected
- **THEN** the page's `html` element carries `data-templstack-live="shutdown"` until a connection opens again, and the server's log names the cause `shutdown`

#### Scenario: Navigation in place keeps the state
- **WHEN** a connected page navigates in place to a page with the same live names
- **THEN** its `html` element still carries `data-templstack-live="open"`

### Requirement: Refusals by the checks are final
A connection answered 400, 403, 404, 405, 413 or 415, or whose open frame
keeps none of the names it listed, SHALL NOT be retried by that page, also
when it is shown again, and SHALL be reported once in the console. The page
SHALL connect again only when its live names change.

#### Scenario: Refused by a proxy rule
- **WHEN** a connection is answered 403 and the page is later hidden and shown
- **THEN** no further connection is attempted from that page and the console reports it once

### Requirement: A full server is retried slowly
A connection answered 429 or 503 SHALL end with the cause `capped` and SHALL
be tried again after the `Retry-After` seconds, bounded to 1 s and 10
minutes, or without that header after 60 s doubling up to 10 minutes.
Nothing that shortens a wait after a loss SHALL shorten this wait, and
`ui.Reconnect` SHALL NOT bound it.

#### Scenario: Proxy answers 503 during a deploy
- **WHEN** a connection is answered 503 without `Retry-After`, three times in a row
- **THEN** the attempts come after about 60, 120 and 240 s, and the page connects when the server accepts

#### Scenario: Back online while capped
- **WHEN** a connection was answered 503 with `Retry-After: 60` and the window fires `online` 5 s later
- **THEN** the next attempt still comes 60 s after the answer

### Requirement: Visible pages only
A page SHALL hold its connection only while `document.visibilityState` is
`visible`. When it turns `hidden`, and on `pagehide`, the page SHALL close
its connection with the cause `hidden`, which ends its attached streams;
when it turns `visible`, or on a `pageshow` while visible, it SHALL connect
again. Server events emitted while it is hidden SHALL NOT reach it.

#### Scenario: Tab hidden and shown
- **WHEN** a connected page is hidden for a minute while its shard is invalidated, and then shown
- **THEN** no connection is open while it is hidden, a connection opens when it is shown, and the shard renders again once

#### Scenario: Opened in a background tab
- **WHEN** a page with live shards is opened in a background tab
- **THEN** it opens no connection and its shards stay as rendered until it is first shown, when it connects

#### Scenario: Deploy while hidden
- **WHEN** the server is deployed with a new build while a page is hidden
- **THEN** the page does not reload until it is shown

#### Scenario: Restarting stream while hidden
- **WHEN** a page with an attached restarting stream is hidden
- **THEN** the stream's function's context is cancelled, and when the page is shown the stream attaches again without `templstack:error`

### Requirement: Back-forward cache
A page left for another document SHALL hold no live connection, so the
connection does not keep it out of the back-forward cache; a page restored
from it SHALL connect again. It heard no news of a session change while it
was cached, and no document may have started since the change's mark was left,
so with a `BroadcastChannel` it SHALL first take a mark there is ("A page that
finds the mark tells the other tabs") and then act as on news ("What a tab
does with another tab's news"): every live shard and live resource it shows
asks again, moved or not. Without one it SHALL render what moved.

#### Scenario: Restored page
- **WHEN** a connected page is hidden into the back-forward cache and shown again from it, with no mark of a session change
- **THEN** a connection opens that lists every name with 0, so each live shard renders again, and the tab sends no news (`browser/test/sessionNews.test.mjs`: `a page shown from the back-forward cache acts as on news: it heard none`)

#### Scenario: Restored page in Chrome
- **WHEN** a connected page is left for another site and restored with the back button
- **THEN** `pageshow` reports it as persisted and a connection opens (`examples/live` `TestLiveInTheBrowser`)

#### Scenario: Restored page without a BroadcastChannel
- **WHEN** a page of a browser without `BroadcastChannel` is restored from the cache
- **THEN** a connection opens and only the shards whose generation moved render again

### Requirement: Live names of a page
A page SHALL list a live shard's name while it has a bound instance of it,
a deferred or lazy one that has not loaded included, with the generation its
instances share, set by every frame received, or 0 when its instances carry
different generations. After another tab's news of a session change the name
SHALL be listed with 0 until its next frame. More than 64 names SHALL be cut to the first 64 in
sorted order, reported once. A page with no live name SHALL open no
connection unless it listens to a server event or runs a restarting stream.

#### Scenario: No live shard
- **WHEN** a page without live shards, server event handlers or restarting streams loads
- **THEN** no request to `/_templstack/live` is sent

#### Scenario: New name after navigation
- **WHEN** a connected page navigates in place to a page with a live shard it did not list
- **THEN** the open connection changes its names in place to the new page's, and no new connection is made

#### Scenario: Instances that differ
- **WHEN** a page holds two instances of `tool.cards` whose markers carry generations 7 and 9
- **THEN** the connection lists `tool.cards` with 0, and the server answers with a refresh frame for it

#### Scenario: Only a restarting stream
- **WHEN** a page without live shards runs `Each` of a stream declared with `ui.Restart`
- **THEN** the page connects with `{"shards":{}}` and the stream attaches to that connection

### Requirement: Refresh on a frame
A frame SHALL render every live instance of the named shard on the page again,
as `Refresh()` does, as polls do: without counting toward the busy mark and
without emptying navigation's cache. An instance with a request under way, one
whose answer is held included, SHALL NOT abort it for a frame. When that
request ends, the instance SHALL ask once more through the same queue,
whatever the number of frames, unless a newer request (a wait's, a refresh's,
another frame's) carried them or the instance was released. When it ends
during a debounced wait, the wait's request SHALL carry the frames, and they
are owed to the wait. An instance with a request queued SHALL send nothing
more. An instance whose last try got no answer and whose retry waits SHALL
send the frame's request at once, in the retry's place: the retry is dropped,
and no console line or failure results; a debounced shard sends it without the
delay. When a frame arrived during the try that failed and rests, the frame's
request in its place covers the one more that frame asked for: nothing follows
it. One whose retry is in flight counts as a request under way. An instance
that waits out a debounce SHALL send nothing for a frame, the wait's request
carrying it, and the frame is owed to the wait when no request is in flight
(under way and not waiting between two tries) as its turn comes: when the wait
ends without a request because the argument came back to the values of the
request last sent, the waiting request SHALL be sent after all, for the frame
is owed. With a request in flight the frame SHALL be followed once after that
request, as without the wait: a change back to the covered values sends
nothing and aborts nothing, and the follow-up is asked for at the request's
end. A wait's request that replaces the request in flight, or the one that
rests, SHALL carry the frame that was to follow the replaced request: nothing
is sent after it for that frame. Each frame's completion SHALL be reported
exactly once: that of a frame whose own request is sent when that request ends
or its answer is held, that of any other at once (requirement "Requests caused
by frames are bounded").

#### Scenario: Two instances
- **WHEN** a page places `cards` twice with different arguments and a frame for `tool.cards` arrives
- **THEN** each instance sends one request with its own arguments

#### Scenario: Frame during a request
- **WHEN** three frames arrive while a request of the instance is under way
- **THEN** that request is not aborted and exactly one more request follows it

#### Scenario: Lazy shard not seen
- **WHEN** a frame names a live shard placed with `Lazy` that has not loaded
- **THEN** no request is sent for it

#### Scenario: Frame while a retry waits
- **WHEN** a frame's request fails without an answer and another frame arrives 50 ms later
- **THEN** that frame's request is sent at once, the retry is never sent, the new content shows, the connection stays open and the console is silent (`browser` `retryTurn.ride.test.mjs`: `E: a live frame while a retry waits sends at once; the retry is dropped`)

#### Scenario: Frame while a retry is under way
- **WHEN** two frames arrive while a retry is in flight
- **THEN** the retry is not aborted, exactly one request follows it, and the content shows with the console silent (`browser` `retryTurn.ride.test.mjs`: `E: a live frame while a retry is under way follows it, once`)

#### Scenario: Frame during a try that rests
- **WHEN** two frames arrive while a request is in flight, the request fails without an answer, and a third frame arrives while its retry waits
- **THEN** the third frame's request is sent at once, in the retry's place, and no request follows it for the earlier frames; the content shows, the connection stays open and the console is silent (`browser/test/coveredOwed.test.mjs`: `4: a frame sent in a resting retry's place takes the follow-up an earlier frame asked for`)

#### Scenario: Frame while a debounced shard's retry waits
- **WHEN** a debounced live shard's frame request fails without an answer and another frame arrives 50 ms later
- **THEN** that frame's request is sent at once, without the delay, the retry is never sent, and the new content shows with the connection open and the console silent (`browser/test/coveredOwed.test.mjs`: `a frame while a debounced shard's retry waits is sent at once, without the debounce`)

#### Scenario: Frame during a debounced wait
- **WHEN** a frame arrives while a change of an argument of the shard waits out its debounce, and the argument then changes back to the values of the request last sent
- **THEN** the waiting request is sent after all, 200 ms after the frame's first request, its answer shows, no more requests follow and the connection stays open (`browser/test/coveredOwed.test.mjs`: `2: a live frame skipped for a debounced wait is sent when the change is undone`)

#### Scenario: Frame during a debounced wait while a request is in flight
- **WHEN** a frame's request for `a` is in flight, the argument changes to `b`, another frame arrives during the wait, and the argument changes back to `a`
- **THEN** nothing is sent and nothing is aborted by the change back; the frame's follow-up is sent at the request's end, 250 ms after the first, its answer shows, no more requests follow and the connection stays open (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame while a request is in flight during a wait is followed once after it when the change is undone`)

#### Scenario: Frame carried by the wait's request
- **WHEN** a frame's request for `a` is in flight, the argument changes to `b`, another frame arrives during the wait, and the argument stays `b`
- **THEN** the request for `a` is aborted when the wait ends, the wait's request for `b` is sent at 300 ms and carries the frame, nothing follows it, and the connection stays open with the console silent (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame while a request is in flight during a wait is carried by the wait's request`)

#### Scenario: Frame carried by the wait's request that rests
- **WHEN** the same frame arrives during the wait, the request for `a` in flight fails without an answer and rests, and the wait ends
- **THEN** the wait's request replaces the resting retry and carries the frame: nothing is sent after it, the content shows, the connection stays open and the console is silent (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame while a request is in flight during a wait moves to the wait's request when that one rests`)

#### Scenario: Two frames carried by one request
- **WHEN** a frame's request is in flight, a change of an argument waits, another frame arrives during the wait, and the wait's request replaces the request in flight
- **THEN** the second frame is done as it arrives and holds no place, one place among the connection's requests is held, the first frame's, while the wait's request is under way, and the first frame is done once, when that request ends (`browser/test/coveredOwed.inFlight.test.mjs`: `a frame's follow-up moved to a wait's request leaves one place held with it`)

### Requirement: Requests caused by frames are bounded
A page SHALL have at most 4 requests caused by frames, of live shards and live
resources together, holding a place at once; further ones SHALL wait, in
document order, a resource's first. A frame's request SHALL hold its place
from its sending until it ends or its answer is held; a wait's request or a
refresh that replaces it before then SHALL keep that place until it ends or
its own answer is held. A frame that arrives while the instance's request is
under way (not waiting to be sent again) or its answer is held SHALL hold
none. A live resource's answer is not held: the request that follows one of
its requests for a frame that arrived meanwhile SHALL take over that request's
place.

#### Scenario: Restart with many shards
- **WHEN** a page with ten live instances reconnects to a restarted server and every generation moved
- **THEN** at most 4 of their requests are under way at any time and all ten are sent

#### Scenario: Held answers hold no place
- **WHEN** four live shards above a pressed button each hold the answer to a frame's request, three more frames arrive for each, and frames then name a fifth shard after the button and a live resource
- **THEN** the fifth shard's request and the resource's are sent at once; on the release the four held answers show and their follow-ups are sent as places are free, two at once, one follow-up each whatever the number of frames, and the newest content shows (`browser/test/runtime.livePlaces.test.mjs`: `held answers and the frames behind them hold no place; the release sends one follow-up each, four at a time`)

#### Scenario: Frames behind requests under way hold no place
- **WHEN** two shards have a frame's request under way, three more frames arrive for each, and frames then name three more shards
- **THEN** two of the three are sent at once and the third waits; it is sent when the first request ends, ahead of that shard's follow-up, which takes its turn in the queue as any other request, and each of the two shards asks once more (`browser/test/runtime.livePlaces.test.mjs`: `two requests under way with frames behind them leave two places`)

#### Scenario: Followed and waiting for its turn
- **WHEN** a second frame arrives while a shard's request is under way, frames for three other shards fill the places, and a third frame for the first shard then arrives
- **THEN** when the first shard's request ends it sends one request, not two (`browser/test/runtime.livePlaces.test.mjs`: `an instance that waits for its turn while its request is under way asks once more, not twice`)

#### Scenario: A click changes an argument or refreshes while the answer is held
- **WHEN** a live shard holds the answer to a frame's request for a press on a button, three more frames arrive, and the button's click changes an argument of the shard, or calls its `Refresh()`
- **THEN** the click's request drops the held answer and carries the frames: nothing follows it, all four places are free for other shards, and its answer shows (`browser/test/runtime.livePlaces.test.mjs`: `a click that changes an argument carries the frames of the held answer: no follow-up, every place free`, `a click that refreshes the shard carries the frames of the held answer: no follow-up, every place free`)

#### Scenario: Page released while its answers are held
- **WHEN** a page with four held answers and frames behind them is released, the press then ends, and the next page of the document opens its connection and gets a frame for five shards
- **THEN** the released page sends no follow-up, and the next page sends four requests at once (`browser/test/runtime.livePlaces.test.mjs`: `a page released while its answers are held sends no follow-up and leaves every place free`)

### Requirement: Reconnecting after a lost connection
After an end with the cause `lost`, the browser SHALL connect again after
1 s, doubling up to its bound (30 s by default), each plus a random part of
up to a tenth. After `shutdown`, the first wait SHALL be uniform from 0 to
5 s, the later ones as after `lost`. The wait SHALL go back to 1 s only
after a connection stayed open 30 s; a connection that opens and is cut
sooner SHALL NOT reset it.

#### Scenario: Server down
- **WHEN** the server stays unreachable after a lost connection
- **THEN** the attempts come after about 1, 2, 4, 8, 16, 30, 30 s

#### Scenario: Cut after the open frame
- **WHEN** a proxy cuts each connection right after its open frame, ten times
- **THEN** the attempts come after about 1, 2, 4, 8, 16 s and then every 30 s

#### Scenario: A lasting connection resets the wait
- **WHEN** a connection stays open 30 s after earlier cuts and is then lost
- **THEN** the next attempt comes after about 1 s

#### Scenario: Restart
- **WHEN** a thousand pages receive `["shutdown"]` at once
- **THEN** their first attempts spread over 5 s

### Requirement: A server that does not come back
When the first attempt after a `lost` or `shutdown` end fails, the browser
SHALL render every live instance again once, so each shard's `Failed()` and
`templstack:error` show the failure. When a connection opens, every live
instance whose shard's `Failed()` is set to a failure that asking again may
change (`network`, or a status that is not final) SHALL render again once,
also when no frame names it; one refused with a final status SHALL NOT.

#### Scenario: Tool stopped
- **WHEN** the server process ended and a visible page's first reconnection fails
- **THEN** each live shard sends one request, its `Failed()` reads `network`, and a `templstack:error` is dispatched

#### Scenario: Network back, nothing moved
- **WHEN** a page lost its connection to a server that kept running, its first attempt failed so each live shard's `Failed()` reads `network`, and a later connection opens with no refresh frame
- **THEN** each live shard sends one request and its `Failed()` reads empty after the answer

#### Scenario: Reopened with a member refused for good
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and the connection drops and opens again
- **THEN** only the first shard asks again (`browser` `live.askAgain.test.mjs`)

### Requirement: The console during reconnection
The runtime SHALL write one warning when the first attempt after a `lost` or
`shutdown` end fails, one when a connection is `capped`, and one message
when a connection opens after a warning, and nothing per attempt.

#### Scenario: Ten failed attempts
- **WHEN** ten attempts in a row fail
- **THEN** the runtime wrote one warning

### Requirement: Live shards that are polled
A shard registered with both `ui.Live` and `ui.Every` SHALL be polled and
refreshed on frames; a request caused by a frame SHALL count as the
instance's last request for the poll timer.

#### Scenario: Frame resets the poll timer
- **WHEN** a live shard with `ui.Every(10*time.Second)` renders again because of a frame 4 s after its last poll
- **THEN** the next poll comes about 10 s after that request ended

### Requirement: The bound in the open frame
The open frame's BOUND SHALL be the smallest `ui.Reconnect` bound among the
kept shards and events, in milliseconds, or 30000 when none has one. The
browser SHALL treat a BOUND outside 1000 to 30000 as a lost connection.

#### Scenario: Two bounds on a page
- **WHEN** a page lists `tool.cards` registered with `ui.Reconnect(5*time.Second)` and `tool.log` with `ui.Reconnect(10*time.Second)`, and both are kept
- **THEN** the open frame reads `["open",["tool.cards","tool.log"],[],5000,CONN]`

#### Scenario: No bound
- **WHEN** no kept shard or event was registered with `ui.Reconnect`
- **THEN** the open frame's BOUND is 30000

### Requirement: Bound of the wait after a loss
The bound of the wait after a loss SHALL be the one the last open frame
named, or 30 s. No wait after a loss SHALL pass it: a wait whose random
part would pass it SHALL be the bound minus that random part instead.

#### Scenario: Bound of five seconds
- **WHEN** a page whose open frame named 5000 loses its connection and the server stays unreachable
- **THEN** the attempts come after about 1, 2, 4 s and then every 5 s, none later than 5 s after the one before

#### Scenario: Default bound
- **WHEN** a page whose open frame named no bound waits after a loss with the largest random part
- **THEN** no wait is longer than 30 s

### Requirement: Early attempts after a loss
While the wait after a `lost` end is pending, the browser SHALL connect at
once when the window fires `online`, when the page becomes visible
(`visibilitychange`, `pageshow`), or when a request of the runtime gets a
successful (2xx) answer of the server (a shard, procedure or stream
request, or a navigation fetch answered as a page of this build). The
spread after `shutdown` SHALL NOT be shortened.

#### Scenario: Back online
- **WHEN** a page waits 16 s after a loss and the window fires `online`
- **THEN** the page connects at once

### Requirement: An answer of the server hurries only after a network error
A successful answer of the server to another request SHALL start an early
attempt only when the last live attempt got no HTTP answer at all (a
network error). After an attempt answered with any status, or cut after it
opened, such an answer SHALL leave the wait as it is.

#### Scenario: A request answered during the wait
- **WHEN** a page waits after a live attempt that failed with a network error, and a procedure call of the page gets a 200 answer
- **THEN** the page connects at once

#### Scenario: Live endpoint failing while the server answers
- **WHEN** a proxy answers each live attempt with 502, or cuts it right after the open frame, while the page's polled shard gets 200 answers every second
- **THEN** the attempts come after about 1, 2, 4, 8 s, as without the answers

### Requirement: Early attempts are limited
The browser SHALL make at most one early attempt per second; evidence
within a second of the last one SHALL leave the pending wait as it is. A
failed early attempt SHALL continue the backoff where it was.

#### Scenario: Two online events
- **WHEN** the window fires `online` twice within a second during a wait after a loss, and the first attempt fails
- **THEN** one attempt is made at once and the second event changes nothing

#### Scenario: Early attempt fails
- **WHEN** an early attempt fails after waits of 1, 2 and 4 s
- **THEN** the next wait is about 8 s

### Requirement: Audience of a live shard
`ui.Audience(fn)` SHALL be a `ui.LiveOption`: `fn(ctx)` names whom a page of
the shard belongs to. It SHALL run with the request's context after the
shard's middleware, once per name at connect, and with the render's context
at each placement. `""` SHALL mean no audience. The audience SHALL never come
from the browser, and frames SHALL keep their form.

#### Scenario: Audience at connect
- **WHEN** a page of account `a1` connects listing `pay.status`, registered with `ui.Audience`
- **THEN** the connection keeps `pay.status` for the audience `a1`, and its open frame is `["open",["pay.status"]]`

### Requirement: Invalidating for an audience
`ui.InvalidateFor(s, audience)` SHALL write a frame naming `s` only to the
connections that kept `s` for `audience`; pages of other audiences and pages
without one SHALL receive nothing. It SHALL have the guarantees of
`ui.Invalidate`: any goroutine, no wait, before the first connection.

#### Scenario: Webhook for one account
- **WHEN** a webhook's handler calls `ui.InvalidateFor(payment, "a1")` while pages of `a1`, of `a2` and a signed-out page hold connections that kept `pay.status`
- **THEN** only the connection of `a1` receives a frame, and the others make no shard request

### Requirement: Generations per audience
Each audience invalidated since a name's last frame for everyone SHALL have a
generation of its own, drawn as the shard's, used in place of the name's
for pages of that audience: in the marker and in frames. A frame for
everyone SHALL clear them. Generations SHALL be compared for equality only.

#### Scenario: Hidden during the invalidation
- **WHEN** the page of `a1` is hidden while `ui.InvalidateFor(payment, "a1")` is called, and then shown
- **THEN** its new connection receives a refresh frame for `pay.status` and the shard renders again once, while a page of `a2` shown again receives none

#### Scenario: Placement follows the audience
- **WHEN** `pay.status` was invalidated for `a1` and pages of `a1` and `a2` render it
- **THEN** the marker of `a1` carries the generation of the frame `a1` received, and that of `a2` the shard's shared one

### Requirement: Bound of the generations per audience
A live shard SHALL hold at most 100 000 generations of its audiences. When
one more would be added, the shard SHALL drop them all and draw a new
generation of its own without a frame to the others, so each of its pages
renders once at its next connect; the connections of the invalidated
audience SHALL still receive their frame. The bound of one shard SHALL
NOT change another's generation.

#### Scenario: Bound reached
- **WHEN** `pay.status` holds the most generations of its audiences and `ui.InvalidateFor(payment, "a9")` is called
- **THEN** the connection of `a9` receives a frame, no other connection receives one, and every page of `pay.status` that connects later renders it once

#### Scenario: Another shard full
- **WHEN** another shard holds the most generations of its audiences and `ui.InvalidateFor(payment, "a1")` is called
- **THEN** the generation of `pay.status` for its other pages stays as it was

### Requirement: Rate of frames per audience
The rate rule SHALL hold per shard and audience: at most one frame per 100
ms for each pair, the first at once, later ones within the interval making
one trailing frame at its end. A busy audience SHALL NOT delay another. A
frame for everyone SHALL count as a frame of each audience.

#### Scenario: Busy audience
- **WHEN** `ui.InvalidateFor(payment, "a1")` is called twice within 10 ms, then `ui.InvalidateFor(payment, "a2")` once
- **THEN** the connection of `a2` receives its frame at once, and that of `a1` one frame at once and one at the end of its interval

#### Scenario: After a frame for everyone
- **WHEN** `ui.Invalidate(payment)` is called, then `ui.InvalidateFor(payment, "a1")` 10 ms later
- **THEN** the connection of `a1` receives one frame at once and one at the end of the interval

### Requirement: Misuse of an audience
`ui.InvalidateFor` of a shard without `ui.Audience`, with an empty audience or
one over 256 bytes SHALL fail as `ui.Invalidate` of a shard that is not live
does. `ui.Live` SHALL panic when `ui.Audience` is given twice, and
`ui.Audience` with a nil function, so both show when the program starts.

#### Scenario: Shard without an audience
- **WHEN** `ui.InvalidateFor(cards, "a1")` is called in development mode for a live shard without `ui.Audience`
- **THEN** it panics with a message naming the shard and `ui.Audience`

#### Scenario: Audience given twice
- **WHEN** a program declares a shard with `ui.Live(ui.Audience(f), ui.Audience(g))`
- **THEN** the program panics when it starts, saying the option is given twice

### Requirement: Audience failures
An audience function that panics or returns more than 256 bytes at connect
SHALL be logged and told to the error hook, and its name SHALL be left out of
the open frame as a refused name; the other names SHALL be served. At
placement such a failure SHALL fail the render as an error of the shard's
content does.

#### Scenario: Panic at connect
- **WHEN** the audience function of `pay.status` panics while a page connects listing it and `tool.cards`
- **THEN** the panic is logged, the open frame lists `tool.cards` only, and frames of `tool.cards` reach the page

### Requirement: A changed session remakes the connection
An answer whose request started a session, or ended one the request carried,
SHALL carry `X-Templstack-Live: reconnect`, whatever its status. A page that
receives it on the answer of a runtime request, or of a page fetched in
place, SHALL close its live connection and connect again once, also when
its names did not change, and SHALL retry names refused before. The live
connection's own answer SHALL NOT make it again.

#### Scenario: Sign-in by a form in place
- **WHEN** a signed-out page with `pay.status` signs in as `a1` through a form the runtime submits, and `ui.InvalidateFor(payment, "a1")` is called afterwards
- **THEN** the form's answer carries `X-Templstack-Live: reconnect`, the page connects again, and the frame for `a1` reaches it

#### Scenario: Sign-out by a navigation in place
- **WHEN** a page of `a1` follows a link whose page ends the session and redirects in place to a page with the same live names
- **THEN** the page connects again, and a frame for `a1` no longer reaches it

#### Scenario: Session ended by the connect checks
- **WHEN** a chain ends a carried session while a page connects
- **THEN** the connection's answer carries the header and the page does not connect again for it

#### Scenario: A connect that starts a session
- **WHEN** a connect's chain starts a session, ends a session its request carried, ends none, or only reads the session
- **THEN** the first two answer with `X-Templstack-Live: reconnect` in the header before the open frame, the first with the session's cookie (`Max-Age=3600`), and the last two carry no such header (`ui` `TestLiveConnectSessionHeader`)

### Requirement: A connection bound to its session
A connection SHALL record the id of the session its answer leaves the browser
with: the one the cookie of its request carried when it arrived, unless a
chain of its checks started a session, which SHALL be the new one, or ended
it, which SHALL leave none; none when the cookie carried none that is valid.
Its id SHALL be drawn from 16 random bytes for each connection and SHALL
NOT be derived from the session.

#### Scenario: Carried, started and invalid
- **WHEN** a page connects with a session cookie, a page without one connects through a chain that starts a session, and a page connects with a cookie that is not a token
- **THEN** the connections are recorded with the carried session, the session the answer sets and no session (`ui` `TestLiveConnectionSession`)

#### Scenario: Chain that starts a session
- **WHEN** a chain starts a session during the connect checks of a request without a session cookie, and the page updates the connection's names with the cookie the answer set
- **THEN** the update is taken, answered 204 (`ui` `TestLiveConnectSharesTheRecord`)

#### Scenario: Session ended at connect
- **WHEN** a chain ends a carried session during the connect checks
- **THEN** the connection is recorded without a session (`ui` `TestLiveConnectSessionEnded`)

### Requirement: Events queued per connection
At most 64 frames of server events SHALL wait for the writer of one
connection; one more SHALL end the connection as lost, the events queued
dropped, and the page connects again by the rule after a loss. Queuing SHALL
never wait for the connection.

#### Scenario: Page that stops reading
- **WHEN** 65 events are emitted to a connection whose writer is blocked
- **THEN** the connection ends with the cause `lost` and `ui.Emit` returned at once each time

### Requirement: Other connections of a changed session
An answer whose request started a session, or ended one the request carried
("A changed session remakes the connection"), unless it is a live
connection's own, SHALL write `["reconnect"]` to every open connection of
this process whose connect carried the session the request carried, and
end it. The server SHALL tell no other
process: a connection there stays bounded by the maximum connection age,
unless a tab of the same browser that noticed the change tells its tab
("News of a session change between a browser's tabs"). The header an
application sets for a session of its own ("An application tells of its own
session change", capability `sessions`) SHALL end no connection of the
server, which knows no such session: the tab that gets the answer makes its
connection again and tells the others.

A connection SHALL count as one of the session its request's cookie carried
from the request's arrival, before its body is read. When such an answer ends
that session or starts it anew before the connection's checks end, the server
SHALL write `["reconnect"]` right after the open frame and end it. When such a
connection kept none of the names it listed, the server SHALL instead end the
answer without any frame: the page takes that for a lost connection and
connects again, where an open frame without names would refuse it for good.

#### Scenario: Sign-out in another tab
- **WHEN** two tabs of one session hold connections and a third request of that session ends it
- **THEN** both connections receive `["reconnect"]` and end, and a connection of another session receives nothing

#### Scenario: Session ended during the checks
- **WHEN** another request ends the session while a connection that carried it is at its checks
- **THEN** the connection receives `["reconnect"]` right after its open frame and ends, and a connection made after that stays open (`ui` `TestLiveSessionEndedDuringChecks`)

#### Scenario: Session ended while the body arrives
- **WHEN** a connect request's body has not arrived, another request ends the session its cookie carried, and the body then arrives
- **THEN** the connection receives its open frame and then `["reconnect"]` (`ui` `TestLiveSessionEndedDuringBody`)

#### Scenario: A session ended and no name kept
- **WHEN** another request replaces the session while a connection is at its checks, which then keep none of its names, and the page connects again
- **THEN** the first answer is 200 without any frame and the next one is the open frame that keeps nothing (`ui` `TestLiveSessionEndedDuringChecksKeepsNothing`)

#### Scenario: An answer without a frame is a loss
- **WHEN** the answer of a page's connection ends before any frame
- **THEN** the page's live state is `lost` (`browser/test/live.test.mjs`: `a line over 4 KiB without its end, a bad first frame or 45 s of silence end the connection as lost`)

### Requirement: Lines the browser reads
The browser SHALL read a `value` line of an attached stream up to the
stream frame limit plus 32 bytes and every other line up to 4 KiB. CONN
SHALL be 22 characters of base64url.

#### Scenario: Large value
- **WHEN** an attached stream's value line is 100 KiB
- **THEN** the browser hands the value to the stream's function

### Requirement: A connection that carries nothing ends
At each ping tick, a connection that kept no name and holds no attached
stream SHALL write `["reconnect"]` and end, giving its place in the total
count back.

#### Scenario: Empty body
- **WHEN** a connection lists no name and no stream attaches to it
- **THEN** it ends with `["reconnect"]` at its first ping tick and no longer counts toward the limit

#### Scenario: Restarting streams only
- **WHEN** a connection lists no name and holds an attached stream
- **THEN** it stays open and pings

### Requirement: Names changed in place
When an open connection's names change, the page SHALL send `POST
/_templstack/live/names` with the connection's id and the whole new set,
one at a time, then the latest. The server SHALL check it as a connection,
bound to its session, and SHALL swap the names between two frames, writing
`["names", SHARDS, EVENTS, BOUND, TOKEN]` there, TOKEN the update's.

#### Scenario: Region swap with other names
- **WHEN** a region swap under kept layouts replaces a live shard by another
- **THEN** one update is sent, answered 204, the names frame follows, and the connection, its state `open` and its attached streams stay

#### Scenario: Update re-checked
- **WHEN** an update lists a name whose chain refuses the visitor
- **THEN** the names frame leaves that name out, and every name's chain ran again

#### Scenario: Update refused
- **WHEN** an update names an unknown connection, one of another session, or one with an update under way
- **THEN** it is answered 409, the connection's names stay, and the page makes its connection anew

#### Scenario: Rapid changes
- **WHEN** the names change three times while an update is under way
- **THEN** one more update follows the names frame, with the last names

#### Scenario: Exact cut
- **WHEN** events and invalidations of old-only, new-only and shared names race an update
- **THEN** nothing of an old-only name follows the names frame, nothing of a new-only name precedes it, and each shared event arrives once

#### Scenario: Frame not asked for
- **WHEN** a names frame arrives while the page has no update under way
- **THEN** the page makes the connection anew with its own names

#### Scenario: Update without an answer
- **WHEN** an update gets no answer within 15 s
- **THEN** the page aborts it and makes the connection anew with its names of the moment

#### Scenario: Stale page's update
- **WHEN** an update of a page the visitor kept at a stale build's reload is answered 412
- **THEN** the connection ends as refused, without another request

#### Scenario: Update token
- **WHEN** another holder of the connection's id updates its names while the page's own update is under way
- **THEN** the other update's frame lacks the page's token, and the page makes the connection anew with its own names

### Requirement: The checks of a names update send their cookies
An update of a connection's names, a request of its own whose chain runs are
those of one HTTP request as at a connect, SHALL answer with the cookies its
chains set, as the connect's answer does. When its checks start a session, or
end one, so that the session its answer leaves the browser with differs from
the connection's, it SHALL be answered 409 with the session's cookie and
leave the connection unchanged, its names and its session, so that the page
connects again with the session the answer leaves it. An answer that ends a
session SHALL carry `X-Templstack-Live: reconnect`.

#### Scenario: Cookie of an update's chain
- **WHEN** an update adds a live shard whose chain sets the cookie `later`
- **THEN** the update is answered 204 with that cookie, and the connect's answer, which listed the first shard only, set none (`ui` `TestLiveNamesUpdateCookies`)

#### Scenario: Update whose checks start a session
- **WHEN** an update adds a live shard whose chain starts a session
- **THEN** it is answered 409 with the session cookie, the connection keeps its names and has no session, and ending that session leaves no connection of it (`ui` `TestLiveNamesUpdateStartsASession`)

#### Scenario: Update whose checks end a session
- **WHEN** an update adds a name whose chain ends the session the connection carried
- **THEN** the answer carries `X-Templstack-Live: reconnect` and the connection ends with `["reconnect"]` (`ui` `TestLiveNamesSessionEnded`)

#### Scenario: Update whose checks end a session: the status
- **WHEN** an update names an event whose chain ends the session the connection carried
- **THEN** it is answered 409 with `X-Templstack-Live: reconnect`, and the connection writes `["reconnect"]` (`ui` `TestLiveNamesSessionEndedStatus`)

### Requirement: Failed live members ask again when online
When the browser reports `online` while the live connection is open, each
member of the connection whose last request failed SHALL ask again only if
asking may change the outcome: its request got no answer (`network`), or a
status that is not final. A member refused with a final status (a 4xx other
than 408 and 429: 403, a stale page's 412) SHALL NOT ask again, and neither
SHALL a member whose request did not fail. This is in addition to hurrying a
wait after a loss. A live refresh whose request fails without an answer SHALL
be sent again as any shard request is, with the live connection left
untouched.

#### Scenario: Healed by the retry
- **WHEN** a live shard's refresh request fails without an answer and its retry answers
- **THEN** the content shows, the connection is the same open connection, and the console is silent (`browser` `networkChange.live.test.mjs`)

#### Scenario: Online after the retries
- **WHEN** a live shard's request and its five retries failed without an answer, and the window fires `online`
- **THEN** the member asks again once and its answer shows; a second `online` asks nothing (`browser` `networkChange.live.test.mjs`)

#### Scenario: Online with a member refused for good
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and the window fires `online`
- **THEN** only the first shard asks again (`browser` `networkChange.live.test.mjs`)

### Requirement: A connection remade for another session asks every failed member
The first open of a connection remade because an answer of the tab's own
said the session changed (`X-Templstack-Live: reconnect`: a sign-in or
sign-out) SHALL render again every live instance whose `Failed()` is set, a
final status too: the visitor is someone else now. These requests SHALL be
flagged ("Requests whose answers are no news"). When the answer that says so
is one to a flagged request, the open connection SHALL be made again too, but
at its first open only the members whose request got no answer (`network`)
SHALL ask, none that got an answer: that answer may be the one that told, and
asking again would loop. When that connection ends or is refused before it
opens, a later one follows the rule of any open. A connection remade for another tab's news asks
every live part instead ("Asking every live part after news"). Later opens, and `online`, follow the
rule of a connection that drops and comes back again.

#### Scenario: Remade for another session
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and an answer carries `X-Templstack-Live: reconnect`
- **THEN** both shards ask again when the new connection opens (`browser` `live.askAgain.test.mjs`)

#### Scenario: A later reopen
- **WHEN** the remade connection opened, the shard is answered 403 again, and the connection drops and opens again
- **THEN** that shard does not ask again (`browser` `live.askAgain.test.mjs`)

#### Scenario: A part always refused with the header
- **WHEN** a shard's every answer is 403, or 500, and says the session changed, and a tab asks it for news
- **THEN** it is asked once for the change and sends no news, and a frame of the server's own later is news once, after which it is asked once more (`browser/test/sessionNews.test.mjs`: `a live part that is always refused, with the header, is asked again once for a change, and sends no news`)

#### Scenario: Refused before it opens
- **WHEN** the connection made again for the answer to a flagged request is answered 403, and new names then connect
- **THEN** what failed asks again at that open, unflagged (`browser/test/sessionNews.merge.test.mjs`: `a connection refused after an answer by news leaves nothing to the next one`)

### Requirement: A live shard that joins behind the known generation asks once
The live connection SHALL know, of each name it lists, the generation current:
the one it listed at connect (the server compared it), at a change of its
names only for the names it did not know, then the latest a frame of the name
told. A name listed with 0 SHALL stay unknown until its frame. A live shard
instance that joins the connection (a page refresh, a navigation in place
that keeps the connection, a parent shard's answer that holds a nested live
shard, a block rendered in the browser) with another generation than the one
known SHALL ask once for its content, through the path a frame uses, so the
limit of requests caused by frames applies. It SHALL keep its render's
generation, so a late frame of that generation asks nothing; a frame whose
generation an instance already holds asks nothing of it, unless it is the
first frame of the name since another tab's news of a session change ("Asking
every live part after news"). A join with the
known generation SHALL ask nothing. Nothing SHALL be asked while the
connection is down or the generation is unknown: the next connection lists
the generation and the server compares it. The answer to such an ask replaces
the content of the instance, not the instance, so no join follows it. Each
instance SHALL ask at most once per task.

#### Scenario: A refresh overtaken by a frame
- **WHEN** a frame of generation 8 arrives after a page refresh rendered `tool.cards` at 7, and the refresh swaps in
- **THEN** the old instance's request is cancelled, the new instance asks once, shows the answer, and the connection and its names stay (`browser/test/live.refreshRace.test.mjs`: `a refresh rendered before a frame asks once for the frame's generation`)

#### Scenario: An update held by the old instance
- **WHEN** the old instance's update is held by `detail.hold` of `templstack:beforeshard` while the swap happens
- **THEN** the new instance asks once and shows the answer (`live.refreshRace.test.mjs`: `a refresh rendered before a frame whose update the old instance held asks once`)

#### Scenario: A nested live shard
- **WHEN** a parent shard's answer holds a live shard rendered at 7 and a frame of 8 arrived after that render
- **THEN** the inner instance asks once with its own instance address and the page ends showing its answer (`live.refreshRace.test.mjs`: `a live shard in a parent's answer rendered before a frame asks once`)

#### Scenario: Joins with the generation known
- **WHEN** an instance joins with the generation listed at connect, or with the latest one framed
- **THEN** nothing is asked (`live.refreshRace.test.mjs`: `an instance that joins with the latest generation asks nothing`)

#### Scenario: A render ahead of its frame
- **WHEN** an instance joins with generation 9 while the known one is 8, and a frame of 9 arrives, then one of 10
- **THEN** the join asks once, the frame of 9 asks nothing, the frame of 10 asks, and a later join with 8 asks (`live.refreshRace.test.mjs`: `an instance rendered ahead of its frame asks once, and the late frame nothing`)

#### Scenario: A load and a rename
- **WHEN** a page loads, then a navigation lists a name new to the connection with its generation, then an instance joins with the generation a frame told
- **THEN** none of them asks, and the names update lists each name's generation (`live.refreshRaceKnown.test.mjs`: `a page load, a navigation to other names and a join at the known generation ask nothing`)

#### Scenario: A merged frame
- **WHEN** the server sent one frame of generation 9 for a name whose generation 8 was never framed, and an instance rendered at 8 joins
- **THEN** it asks once (`live.refreshRaceKnown.test.mjs`: `a render at a generation whose frame the server merged into a later one asks once`)

#### Scenario: A page fetched ahead
- **WHEN** 600 frames of a name arrive and a page fetched ahead 25 s earlier is then shown
- **THEN** its instance asks once (`live.refreshRaceKnown.test.mjs`: `a page fetched ahead and shown after 600 frames of its name asks once`)

#### Scenario: An answer that beats its frame
- **WHEN** a `RefreshPage` answer holds two instances at 8 before the frame of 8, then a frame of 9 arrives
- **THEN** each instance asks once at the join, the frame of 8 asks nothing, the frame of 9 asks one request per instance (`live.refreshRaceKnown.test.mjs`: `a refresh whose answer beat its frame asks once per instance; the frame asks nothing`)

#### Scenario: A frame that beats its answer
- **WHEN** a frame of 8 arrives, two instances send their requests, and the answer then swaps in at 8
- **THEN** nothing more is asked (`live.refreshRaceKnown.test.mjs`: `a refresh whose frame beat its answer, the answer current, asks nothing`)

#### Scenario: No loop
- **WHEN** the ask of a live parent shard is answered with content holding a live shard that joins anew
- **THEN** each instance asks once, the inner one again inside its parent's answer, and late frames of their generations ask nothing (`live.refreshRaceKnown.test.mjs`: `asks that joins cause end: a live parent and a live shard inside it`)

#### Scenario: A navigation in place
- **WHEN** a region swap keeps the connection and the destination's live shard was rendered at 7 after a frame of 8 the old region took, or at 8
- **THEN** it asks once at 7 and nothing at 8, and the connection and its names stay (`browser/test/live.refreshRaceRegion.test.mjs`: `a region rendered at 7 after a frame of 8 the old region took asks 1 more`, `a region rendered at 8 after a frame of 8 the old region took asks 0 more`)

#### Scenario: A render of an outage that joins before the connection is made again
- **WHEN** the connection is lost and a render made meanwhile joins before the connection is made again
- **THEN** nothing is asked, the new connection lists its generation, and a frame of another generation asks once (`browser/test/live.refreshRaceOutage.test.mjs`: `a render of the outage that joins before the connection is made again is listed with its generation`)

#### Scenario: A render of an outage that joins after
- **WHEN** a render made during the outage joins after the connection was made again and listed its names
- **THEN** it asks once, and shows the answer (`live.refreshRaceOutage.test.mjs`: `a render of the outage that joins after the connection was made again asks once`)

### Requirement: A live shard that a shard's answer brings joins the connection
A live shard that a plain shard's answer brings SHALL be listed by the page
as any bound instance is: it SHALL open the connection when the page holds
none, with that name and the generation of its render, and it SHALL be added
to the names by an update, with no new connection, when one is open. It SHALL
leave the names when a later answer renders it out. When no live name is left
and the page listens to no server event and runs no restarting stream
("Live names of a page"), the connection SHALL close, with no update of zero
names and no attempt to connect again; a later answer that brings a live
shard again SHALL open a connection again, once. A frame of the arrived shard
SHALL render its instance again as for any live instance, and one that
arrives while the update dropping the name is under way SHALL be ignored with
no request and no error. A page whose shards are all plain SHALL open no
connection. A live shard that renders nothing is a bound instance and SHALL
hold the connection open: content shown only for a while belongs inside a
plain shard that renders it.

#### Scenario: Only a plain shard
- **WHEN** a page whose only shard is a plain one loads and a minute passes
- **THEN** no request to `/_templstack/live` is sent and the page's connection state is none (`browser` `live.arrives.test.mjs`: `a page whose only shard is a plain one opens no live connection`)

#### Scenario: The answer brings the live shard
- **WHEN** the plain shard `tool.dialog` is rendered again and its answer holds the live shard `tool.log` at generation 3
- **THEN** one connection is made with `{"shards":{"tool.log":3}}`, in state `connecting` and then `open`, and 25 s later it is still the only live request, with no update (`live.arrives.test.mjs`: `an answer that brings a live shard opens the connection once, listing it`)

#### Scenario: The next answer renders it out
- **WHEN** the next answer of `tool.dialog` holds no live shard
- **THEN** the connection is aborted and its state is none, no update of zero names is sent, and after four minutes no connection is made again (`live.arrives.test.mjs`: `the next answer without the live shard closes the connection and leaves nothing pending`)

#### Scenario: It arrives again
- **WHEN** an answer brings `tool.log`, the next one renders it out, and a third brings it again
- **THEN** a second connection is made with `{"shards":{"tool.log":3}}`, opens, and 25 s later two connections were made in all and the state is `open` (`live.arrives.test.mjs`: `an answer that brings it again opens a connection again, once`)

#### Scenario: Another live shard on the page
- **WHEN** a page with the open connection of `tool.cards` at 7 is given an answer that brings `tool.log` at 3, and then one that renders it out
- **THEN** the first sends one update of `{"tool.cards":7,"tool.log":3}` and the second one of `{"tool.cards":7}`, no connection is made again, and the connection stays open and unaborted (`live.arrives.test.mjs`: `with another live shard on the page the arrival and the leaving are names updates`)

#### Scenario: Frames of the arrived shard
- **WHEN** a frame `["refresh","tool.log",4]` arrives after the update that added `tool.log`, and after an answer that rendered it out, while the update that drops the name is under way, a frame `["refresh","tool.log",5]` arrives
- **THEN** the first sends a request for `tool.log`'s instance `1.1`, the second sends none, and the connection stays `open` (`live.arrives.test.mjs`: `a frame of the arrived shard asks again; a frame after it left is ignored`)

#### Scenario: A live shard with nothing to show
- **WHEN** a page loads with the live shard `tool.log` rendering nothing
- **THEN** a connection is made with `{"shards":{"tool.log":3}}`, opens, and 25 s later it is still the only one and its state is `open` (`live.arrives.test.mjs`: `a live shard with empty content holds the connection open`)

### Requirement: News of a session change between a browser's tabs
The runtime of a page SHALL open the channel `templstack:session` between the
tabs as it starts ("Messages between the tabs", capability `browser-tabs`).
A message of it SHALL be `[1, "session", {id, tag}]`: `id` 32 lower-case
hexadecimal digits of 16 random bytes, new for each message; `tag` null, or
the visitor's tag of a page: 16 lower-case hexadecimal digits, or `""` for a
page that names no visitor. A tab SHALL send news with the tag null for each
answer of the server that carries `X-Templstack-Live: reconnect`, whatever
its status, be it the answer to a request of the runtime or a page of its
build fetched in place. It SHALL NOT send for the answer of
`POST /_templstack/live`, nor for the answer to a flagged request ("Requests
whose answers are no news").
A tab SHALL also send news as its document starts, with the tag of the
visitor the page was rendered for ("Pages name their visitor", capability
`snapshots`), since no script sees the answer of a document load; a page a
shared cache may keep (tag `?`) SHALL send none then. A document that finds
the mark of a session change SHALL send news with the tag null instead,
whatever tag its page names ("A page that finds the mark tells the other
tabs"). A page without live
parts sends as any other.

#### Scenario: A sign-in by an answer
- **WHEN** one of three tabs gets an answer that says the session changed
- **THEN** the two others take it as news, and nothing comes back to the sender (`browser/test/sessionNews.test.mjs`: `an answer saying the session changed makes the other tabs connect again and ask every live part`)

#### Scenario: A document starts
- **WHEN** the runtime boots on a page rendered for a visitor, with no live part on it, and then gets an answer that says the session changed
- **THEN** it sent the page's tag and then a null one (`sessionNews.test.mjs`: `boot tells the other tabs the page's visitor, with no live part on it`)

#### Scenario: A page of a shared cache
- **WHEN** a tab starts on a page of tag `?`, and another on a page of a visitor
- **THEN** the first sends nothing and the second one message, `[1, "session", {id, tag}]` with an id of 32 hexadecimal digits (`sessionNews.test.mjs`: `a page from a shared cache sends no tag, and knows none`)

#### Scenario: The live connection's own answer
- **WHEN** the answer of `POST /_templstack/live` says the session changed
- **THEN** nothing is sent (`sessionNews.test.mjs`: `a tab never sends for a message, nor for its live connection's own answer`)

#### Scenario: A page without live parts
- **WHEN** a page with no live shard gets an answer that says the session changed
- **THEN** it sends news that another tab acts on (`sessionNews.test.mjs`: `a page without live parts sends, and does nothing for news`)

### Requirement: Requests whose answers are no news
A request of the runtime SHALL be flagged when a change of the session that
every tab is told of, by news or by an answer of its own, is all that causes
it, so that its answer sends no news: the ask of a live shard or live resource
for news; what a member asks as a connection made again for that change opens,
also one made again because the server no longer knew the connection a stream
attached to; in the content of an answer to a flagged shard request, the first
load of a deferred or lazy shard, the ask of a live shard or resource that
joins or is filled with another generation than known, or that had failed, and
the first frame of the name of such a part until the next `ping`; a resource
set first read while an answer to a flagged request, a shard's or a live
resource's, is put in place, or in the update its values cause, one read with
a value such an answer brought included; what an `Effect` refreshes, fetches
or gives a shard as argument then; the attach of a restarting stream
that its own last attach caused (capability `browser-runtime`, "Planned ends
restart quietly"); and an update of the connection's names,
unless a change of the page's own shares it. The flag is one of the two bits
of a request's cause ("What only another tab's news makes a tab ask never navigates it"). A retry SHALL keep the flag. A
request that several causes share SHALL be flagged only when every one of them
is, whatever their order, so a change the tab's own request notices first is
always told. A read by the page of a set already queued, outside such an
answer, is one more cause of its request. A cause SHALL end with the request it asked for, or with the
answer that settled it. Any other request SHALL NOT be flagged: a mutation and
what it carries, a procedure call or a stream's first attach whoever makes
it, and the request of a shard whose argument a handler, or an `Effect` of its
own run, changed, among them.

#### Scenario: A nested live shard
- **WHEN** a re-asked shard's answer holds a live shard of another generation than the connection's, and a later frame of that shard comes
- **THEN** the ask it joins with sends no news, and the later frame's answer does (`browser/test/sessionNews.causes.test.mjs`: `a live shard in a re-asked shard's answer asks for its generation without news`)

#### Scenario: A live resource the answer fills
- **WHEN** a re-asked shard's answer fills a live resource with another generation, or one that had failed
- **THEN** it asks, and sends no news (`sessionNews.causes.test.mjs`: `a live resource a re-asked shard's answer fills asks for its generation without news`, `a live resource that failed and that a re-asked shard's answer fills asks again without news`)

#### Scenario: A resource read anew
- **WHEN** the content of a re-asked shard reads a set its answer does not carry, with new arguments or one that failed before
- **THEN** it asks, and sends no news (`browser/test/sessionNews.causes.test.mjs`: `a resource the content of a re-asked shard reads anew is asked without news`)

#### Scenario: A resource read with what a re-asked one brought
- **WHEN** another resource is asked for with the value that a re-asked live resource brought
- **THEN** it asks, and sends no news (`sessionNews.causes.test.mjs`: `a resource read with what a re-asked one brought is asked without news`)

#### Scenario: A mutation after a re-ask
- **WHEN** a mutation carries a shard that news had asked for before, and its answer brings a deferred shard
- **THEN** neither the mutation nor that shard's load is flagged (`browser/test/sessionNews.merge.test.mjs`: `a mutation's ride after a request by news is the page's own: so are its content's requests`)

#### Scenario: A frame a mutation settled
- **WHEN** a frame of the server's own is settled by a mutation's answer, and news asks later
- **THEN** the later request is flagged (`sessionNews.merge.test.mjs`: `a frame a mutation's answer settled leaves nothing to the next request by news`)

#### Scenario: A queued set that the page reads of its own
- **WHEN** the content of a re-asked shard queues a set of a debounced resource, and the visitor's click reads that set before the request leaves
- **THEN** the request is not flagged, and without the click it is (`browser/test/sessionNews.merge.test.mjs`: `a set queued by news that the page reads of its own is asked for by both`)

#### Scenario: A frame after a ping
- **WHEN** a frame comes later for a live shard that news brought
- **THEN** its answer is news (`sessionNews.causes.test.mjs`: `a frame that comes later for a live shard news brought is the server's own: its answer is news`)

#### Scenario: Names that news changes
- **WHEN** the content news brought changes the names of the connection
- **THEN** the updates, answered with the header, send no news (`sessionNews.causes.test.mjs`: `an update of the live names that news caused sends none`)

#### Scenario: Names that the page changes too
- **WHEN** one update is of a change of the page's own, one of news alone, and one of both
- **THEN** only the second is flagged (`sessionNews.causes.test.mjs`: `an update of the live names that the page's own change shares with news is news`)

#### Scenario: A member waiting for its turn
- **WHEN** a member that waits for a place is pushed for news and for a frame of the server's own, in either order
- **THEN** it asks unflagged, and flagged only when both were for news (`browser/test/sessionNews.merge.test.mjs`: `a member waiting for its turn asks for what all causes of its pushes have`)

#### Scenario: A shard's request queued, under way or waiting to be sent again
- **WHEN** frames for news and of the server's own find a shard's request not sent yet, follow the one under way, or replace one that waits for its retry
- **THEN** the request that stands for them is flagged only when every cause was (`sessionNews.merge.test.mjs`: `a frame of the server's own that finds the request by news not sent yet makes it the page's own`, `the request that follows a shard's one under way is by news only when every frame meanwhile was`, `a frame that replaces a shard's request waiting to be sent again keeps its cause`)

#### Scenario: A live resource's request
- **WHEN** such causes meet in the request that follows a live resource's one under way, in the one a mutation held back, or in the sets queued for one request
- **THEN** it is flagged only when every cause was (`sessionNews.merge.test.mjs`: `the request that follows a live resource's one under way is by news only when every frame meanwhile was`, `the request a mutation held back is by news only when every frame held was`, `sets of a live resource queued for one request ask by news only when every cause was`)

### Requirement: What a tab does with another tab's news
A tab SHALL ignore a message of another kind or shape, an id it has heard (it
remembers the last 64 of the well-formed ones) and a tag equal to the one it
knows, but for the first such tag after its document found the mark of a session
change ("A page that finds the mark tells the other tabs"). It knows at first its page's tag, `""` for a page that names no
visitor, and none on a page a shared cache may keep. A document that found the
mark of a session change knows its page's tag too, but none when its page names
no visitor ("A page that finds the mark tells the other tabs"). News it takes
with a visitor's tag makes that the known one. After taking news with the tag
null or `""`, after a change the tab noticed itself and after a restore from the
back-forward cache it knows none: every later tag is news, `""` too, until it
takes a visitor's. A tab whose page names no visitor and that took no news
knows `""` and ignores another such page. On news it takes, a tab SHALL drop
at once the pages it fetched ahead, also one with no live part or hidden, and
SHALL ask its live parts again ("Asking every live part after news"); a
hidden tab only when it is shown. A page shown again from the back-forward
cache SHALL act as on news: it knows no tag then, since a sign-in whose news
it missed may lie in the gap. The accepted cost is that on a site without
sessions such a tab acts on every later document start of another tab, spaced
as any news is. What the news alone makes a tab ask does not navigate it
("What only another tab's news makes a tab ask never navigates it"). Without a `BroadcastChannel`, or when the browser
refuses one, a tab SHALL learn of a change from its own answers alone.

#### Scenario: Malformed or heard before
- **WHEN** a tab gets payloads of other shapes, ids and tags, a message of another kind, and twice the same well-formed news
- **THEN** it acts once, on the first well-formed one (`browser/test/sessionNews.test.mjs`: `malformed news and news heard before are ignored`)

#### Scenario: Sixty-four ids
- **WHEN** a tab heard 63 other news after one, and then 64
- **THEN** the first one's id is still known after 63 and taken again after 64 (`sessionNews.test.mjs`: `a tab remembers the last 64 ids of the news it heard`)

#### Scenario: The tag of a document that starts
- **WHEN** tabs start on pages of the same visitor, of another one, of that one again and of none
- **THEN** a tab that knows the first acts for another and for none, not for the one it knows (`sessionNews.test.mjs`: `the tag of a document that starts makes a tab act only when it is another than the last one known`)

#### Scenario: After a change without a tag
- **WHEN** tabs took news of an answer's header, and then a page of no visitor starts
- **THEN** they act again, the tab that sent the news too (`sessionNews.test.mjs`: `after news without a tag any tag is another one`)

#### Scenario: A second page of no visitor is news too
- **WHEN** a tab that knows a visitor takes another's tag, then `""`, and hears `""` again
- **THEN** it acts again: a sign-out may lie between (`sessionNews.test.mjs`: `a second document of no visitor is news too: a sign-out may lie between`)

#### Scenario: The pages fetched ahead
- **WHEN** a tab hears a known tag and a malformed message, then three news in a row, then is restored from the cache
- **THEN** it drops its fetched pages for none of the first two, at once for each of the three, with or without a live part, and at the restore (`sessionNews.test.mjs`: `each news taken drops the pages fetched ahead at once, however the asks are spaced`)

#### Scenario: News before navigation loaded
- **WHEN** news arrive while the runtime boots, before its navigation module loaded, and after it
- **THEN** the boot takes them, and navigation's pages are dropped for the later one (`sessionNews.test.mjs`: `boot drops the pages navigation fetched ahead for news, and takes news before navigation loaded`)

#### Scenario: A hidden tab
- **WHEN** a hidden tab hears five news and is then shown
- **THEN** it holds no connection while hidden, then connects once, listing every name with 0 (`sessionNews.test.mjs`: `a hidden tab connects once when shown, and asks every live part then`)

#### Scenario: Without a BroadcastChannel
- **WHEN** `BroadcastChannel` is absent or throws, and one tab gets an answer that says the session changed
- **THEN** only that tab connects again (`sessionNews.test.mjs`: `without BroadcastChannel a tab is told by its own answers alone`)

#### Scenario: The other window of a browser
- **WHEN** two windows of one browser show the inbox with no session, and one signs in by the form
- **THEN** the other, which nobody touched, shows the account's inbox (`examples/live` `TestSessionNewsReachesTheOtherTab`)

#### Scenario: A sign-in missed in the back-forward cache
- **WHEN** a tab on a page of no visitor is in the back-forward cache while another tab signs in, is restored, and after its ask another tab starts on a page of no visitor
- **THEN** it acts at the restore and again for the `""` of that page (`browser/test/sessionNews.test.mjs`: `a page of no visitor that missed a sign-in in the back-forward cache acts on the sign-out after it`)

#### Scenario: A site without sessions
- **WHEN** a restored tab of a page of no visitor then gets three document starts of other tabs, each of no visitor
- **THEN** it takes each as news and asks once more for the three, after the wait (`sessionNews.test.mjs`: `accepted cost: on a site without sessions a page shown from the back-forward cache acts on every later document of another tab, paced`)

#### Scenario: A session known before the back-forward cache
- **WHEN** a tab of a page of no visitor knew of a session, from news or from an answer of its own, is restored from the cache and then hears `""`
- **THEN** it acts on it (`sessionNews.test.mjs`: `a page of no visitor that knew of a session before the back-forward cache acts on the sign-out after it`)

### Requirement: Asking every live part after news
For news a tab takes, and whatever replica it is connected to, a page with
live parts SHALL make its live connection again, names refused before
included, and SHALL have every live shard and live resource it shows ask
again, as a frame of its name makes it, though its generation did not move.
The connection SHALL list each of those names with 0, and until a name's
first frame a frame of it SHALL make its members ask whatever generation they
hold, so an answer from before the change that lands late does not keep a
part from asking. Members that no connection will frame soon SHALL ask on
their own: those of a name the new connection does not keep, all of them when
it is refused, and all while the server is full (`capped`), once for each
news, the wait for the next attempt unchanged. These requests SHALL take the
places of requests caused by frames, at most 4 at a time. A live resource
whose frame for news waits for a mutation that rides it SHALL be asked after
the mutation's answer, whatever generation that answer brings ("A frame waits
for the mutation that rides its resource", capability `live-resources`).

#### Scenario: Another tab signed in
- **WHEN** two tabs hear of a sign-in and their new connections frame the names at the generations they held
- **THEN** each had listed every name with 0, and each live shard asks once (`browser/test/sessionNews.test.mjs`: `an answer saying the session changed makes the other tabs connect again and ask every live part`)

#### Scenario: A live resource
- **WHEN** a tab with a live resource hears news and the new connection frames the resource at the same generation
- **THEN** it was listed with 0 and is asked once (`sessionNews.test.mjs`: `a live resource is asked again as a live shard is`)

#### Scenario: A name not kept
- **WHEN** the new connection keeps one of two names, none, or is answered 403
- **THEN** the parts it will not frame ask at once on their own (`sessionNews.test.mjs`: `a live part the new session's connection does not keep is asked again too`)

#### Scenario: The server is full
- **WHEN** a page of five live shards hears news, its new connection is answered 503, and more news follows during the wait
- **THEN** the shards ask on their own, four first and then the fifth, once for each news, and no further attempt or request is made meanwhile (`sessionNews.test.mjs`: `while the server is full the live parts ask on their own, once per news, four at a time`)

#### Scenario: A late answer from before the change
- **WHEN** a shard's request sent before the news is answered after it, with a new live instance and a resource of the old generations, before the connection opens or while the tab is hidden
- **THEN** the new connection lists every name with 0 and every part asks, and after the name's frame a frame of a held generation asks nothing again (`sessionNews.test.mjs`: `an answer from before the change that lands late does not keep a live part from asking`)

#### Scenario: News during a mutation
- **WHEN** a tab hears news while a call that rides a live resource is under way, the new connection frames the resource, and the call's riders carry that generation
- **THEN** the riders, read under the old session, land, and the page then asks every set shown once (`browser/test/live.resource.test.mjs`: `another tab's news during a mutation: its riders, read under the old session, land, then the page asks`)

### Requirement: News is spaced and causes no news
A tab SHALL ask its live parts for the first news at once, then no sooner
than 1 s after the last such ask, the wait doubling up to 30 s and starting
from 1 s again once a minute passed without one; news heard while an ask
waits SHALL join it. An ask that comes due while the tab is hidden SHALL wait
until it is shown. No wait SHALL be longer than the current one, also when
the clock was set back. Dropping the fetched pages SHALL NOT wait. A message
SHALL NOT itself cause a message, and neither does the answer to a flagged
request ("Requests whose answers are no news"), so the tabs of an application
that starts a session on every request do not call each other in a loop. Two
cases stay there, in which a request the ask leads to is not flagged, so the
tabs answer each other once at each spaced ask: an `Effect` that calls a
procedure or attaches a stream with what an ask brought, and `on.Visible` in a
live shard's content that does.

#### Scenario: News after news
- **WHEN** news arrive without pause for two minutes, stop for long, and come again
- **THEN** the connection is made again after 1, 2, 4, 8, 16, 30, 30 and 30 s, and after the quiet at once and then after 1 s (`browser/test/sessionNews.test.mjs`: `news after news acts after a second, doubling to thirty, and at once after a quiet minute`)

#### Scenario: Due while hidden
- **WHEN** an ask held back comes due while the tab is hidden
- **THEN** nothing is sent until it is shown, then the connection and the parts once (`sessionNews.test.mjs`: `an ask held back that comes due while the tab is hidden waits until it is shown`)

#### Scenario: Every answer starts a session
- **WHEN** every shard and resource answer says the session changed, and one tab gets such an answer of its own
- **THEN** one message is sent, the other tab asks its parts once, the deferred shard their new content holds included, and both go quiet; a later frame's answer is news again (`sessionNews.test.mjs`: `the answers to what news made a tab ask send no news: two tabs go quiet after one round`)

#### Scenario: Both tabs get the header
- **WHEN** two tabs each get an answer that says the session changed
- **THEN** two messages are sent, each tab connects once for its own and once for the other's, and then nothing more (`sessionNews.test.mjs`: `two tabs that both get the header connect once more each for the other's news, then are quiet`)

#### Scenario: Asks of the tabs' own merged with those of news
- **WHEN** each of two tabs has requests of its own under way or queued as the news comes, and every answer says the session changed
- **THEN** the tabs' own requests send news, and the two go quiet (`browser/test/sessionNews.merge.test.mjs`: `two tabs whose own asks merge with those by news go quiet`)

### Requirement: What only another tab's news makes a tab ask never navigates it
A request whose only reason to exist is another tab's news of a session change
SHALL NOT have its redirect followed, so that a guard answering an anonymous
visitor leaves a tab nobody touched where it is. Every other request,
whatever a tab asked before it heard other tabs, SHALL have its redirect
followed. The cause of a request SHALL be two bits that stand only when every
cause of the request has them (`browser/stale.js`): do not follow the
redirect, and do not tell the other tabs ("Requests whose answers are no
news").

A connection is made for the news when another tab's news, or an answer that
says the session changed to a request whose redirect is not followed, cuts an
open one or revives a refused one. So is the one made again for an attach of a
stream whose redirect is not followed, that of a stream news cut included,
that the server calls stale, and the one made again because the server
answered below 500, with another status than 204 and 412, an update of the
connection's names whose causes, with those of the names changed while it was
under way, are all of requests whose redirect is not followed; the streams
such an update's connection held are cut by news. An update with no answer, or
answered 5xx, tells of a loss of the server: the connection made again for it SHALL
NOT be made for the news, as SHALL NOT the one made for an attach, or a
refused update, of a followed cause.

It stays so until a connection opens: a remake for an attach the server calls
stale keeps it. An attempt made for the news that the server answers below 500
without opening a connection (an answer of something before the framework, an
HTTP redirect included, or a body that is read to its end or is no connection)
is no loss: it keeps the mark, and a restarting stream that news cut stays
cut by news. The mark ends when the tab's session changes by a request that is
followed or the server refuses the connection for good; for one that cut an
open connection also when it is lost (no answer, a 5xx but 503, an answer that
breaks off), shut down or hidden before it opens, not when the server is full
(429, 503); and for a revived one when the page's live names change. A revived
connection stays one made for the news through a loss and a hidden page.

Not followed SHALL be the redirect of:
- every ask made because of news while the connection is refused or the server
  full;
- an ask after news of a part whose name the new connection does not keep,
  unless it had failed and the connection was not made for the news;
- an ask that news alone makes of a part whose generation did not move;
- where a connection is made for the news, everything the news makes the page
  ask until it opens and at its open, moved and failed parts included, and the
  first frame on it of each part the page then holds, moved or not, until the
  connection's first `ping`;
- an ask made again for a failure, at a connection's open, at `online` or by a
  frame of the generation held, when the failures of that shard or resource
  name since its last success are all of requests whose redirect is not
  followed;
- what is asked for while the answer to a request that is itself not followed
  is put in place: a deferred or lazy shard (a lazy one however late it loads),
  a nested live part or a resource in its content, and what an `Effect` its
  values run calls, fetches, refreshes, starts or gives a shard as argument,
  with the shards that such a call names;
- after a restore from the back-forward cache, the asks of parts that neither
  moved nor failed so that they would ask again;
- the attach, or the direct read, of a restarting stream whose live connection
  news ended, also one whose attach had no answer yet, unless the connection
  was lost, shut down or hidden since.

Followed SHALL be the redirect of: a request the visitor's act causes; a
part's own poll; a restarting stream's attempt after its own end or failure; a
frame the server sends for a part, but for the first ones above; the asks a
lost live connection makes, news heard during the loss or not, unless news
revived it; the asks of parts that failed, as a connection opens that was not
made for the news, and at `online`, but for the failures above; a restarting
stream's attempt after a loss, a shutdown, a hidden page or the server's
`["reconnect"]`; what this tab's own session change makes it ask, although
their answers are no news, but for the failures above; and a request that any
of these causes shares. When news came while the connection was lost, was not
yet made, or the page was in the back-forward cache, the asks at the open of
parts that had failed and would have asked anyway, and of parts whose
generation moved, SHALL be followed. When the connection that news cut is
then lost, shut down or hidden, the later asks SHALL be judged the same way.

A part whose redirect is not followed SHALL end as after a redirect whose
destination the navigation refused: its content, a fallback included, and
`Failed()` stay, it is not pending, no `templstack:error` is dispatched, and
the next request the visitor's act causes has its redirect followed. The sets
of a resource request SHALL end without a value, silently; a resource
request SHALL be followed when a handler of a followed cause waits for one of
its current sets. A call or a stream SHALL stop its caller without a report,
its events not emitted; a restarting stream SHALL stop until a new `Each`
starts it.

The live request follows no HTTP redirect ("The live connection request"): one
that answers an attempt, made for the news or not, navigates nothing.

In development mode the runtime SHALL write one console error per shard,
resource, procedure and stream name whose redirect it did not follow, naming
it and the destination; outside development mode none.

The first frame of a part on a connection made for the news costs this: a
`ui.Invalidate` of the server's own that arrives there, before that frame and
the first `ping`, is asked and its redirect not followed.

Limits, followed, and so able to lead a tab nobody touched to the login: the
asks and attaches after a lost connection, the server's `["reconnect"]` or
this tab's own session change, so also after a server restart or a sign-out in
the same process; what a later trigger or later code asks (`on.Visible`, an
interval, a timer, an `Effect` after its first `await`); polls and the
server's other frames; and the page fetched again for a procedure's
`cx.RefreshPage`.

#### Scenario: A name the news' connection does not keep
- **WHEN** news makes the connection again and it is answered 403 or keeps no name, on an open connection or after a loss
- **THEN** each part, none of which had failed, asks and nothing navigates (`sessionNews.follow.test.mjs`: `news, the name refused (G1): every part asks, not followed`, `news during a loss, the name refused: every part asks, not followed`)

#### Scenario: A generation that did not move
- **WHEN** news cuts an open connection, or comes during a loss, and the new one frames the name at the generation held
- **THEN** the part is asked again and its redirect is not followed; a later frame of the server's own is followed (`sessionNews.follow.test.mjs`: `news cuts an open connection: its frame is not followed, a later one is`, `news during a loss: a moved generation is followed, one listed as 0 alone is not`)

#### Scenario: The server is full
- **WHEN** news cuts an open connection, the new one is answered 503, and the server has room later
- **THEN** neither the asks made at once nor those at the open, the failed part and a moved generation among them, are followed (`sessionNews.follow.test.mjs`: `news cuts an open connection, the server is full: neither its asks nor those at the open are followed`)

#### Scenario: News revives a refused connection
- **WHEN** a page whose connection was refused hears news, and the attempt is refused again, fails, opens with a moved generation, or fails and a later one does so
- **THEN** nothing it asks is followed (`sessionNews.follow.test.mjs`: `news revives a refused connection: nothing it asks is followed`)

#### Scenario: What a news answer brings
- **WHEN** a re-asked shard's answer brings a deferred shard, a lazy shard, a live shard or live resource of another generation, or a resource read first, and its request is redirected
- **THEN** the new content shows and nothing navigates (`sessionNews.redirect.test.mjs`: `nothing in a re-asked shard's answer takes the page to the login`)

#### Scenario: An Effect a news answer runs
- **WHEN** the values of a news answer run an `Effect` that calls a procedure, starts a stream or a restarting one, sets a shard's argument, or refreshes or fetches a resource or a shard
- **THEN** nothing navigates; the same run by a server frame or by a recovering connection is followed (`sessionNews.redirect.test.mjs`: `what is asked for while such an answer is put in place is not followed either`)

#### Scenario: The shard such a call refreshes
- **WHEN** such a call's answer refreshes a guarded shard
- **THEN** its redirect is not followed after news and is after a frame (`sessionNews.redirect.test.mjs`: `the shard that such a call refreshes does not take the page to the login`)

#### Scenario: Back-forward cache
- **WHEN** a restored page's connection frames a name at the generation held, or at a new one
- **THEN** only the new generation's redirect is followed (`sessionNews.follow.test.mjs`: `a page from the back-forward cache: a moved generation is followed, one listed as 0 alone is not`)

#### Scenario: A stream news cut
- **WHEN** news cuts the live connection a restarting stream rode, the connection then opens or is refused, and the stream's next request, or one after a failed try, is redirected
- **THEN** nothing navigates (`browser/test/stream.attach.test.mjs`: `a stream's redirect is followed after any end but another tab's news`)

#### Scenario: How a shard not followed ends
- **WHEN** another tab signs out, the shard's ask is redirected to `/login`, and the visitor then changes its argument
- **THEN** first the content stays, `Pending()` is false, `Failed()` empty and no `templstack:error` is dispatched; the change is followed (`sessionNews.redirect.test.mjs`: `a live shard asked again for another tab's sign-out does not take the page to the login`)

#### Scenario: How a resource not followed ends
- **WHEN** news makes a live resource ask, the answer is redirected, and the visitor asks for another page of it
- **THEN** the first keeps the value shown and the second is followed (`sessionNews.redirect.test.mjs`: `a live resource asked again for another tab's sign-out does not take the page to the login`)

#### Scenario: A resource asked again later
- **WHEN** a live resource's redirect was not followed and a later frame makes it ask
- **THEN** the answer lands (`sessionNews.redirect.test.mjs`: `a live resource whose redirect was not followed lands the next answer`)

#### Scenario: A stream started anew
- **WHEN** a stream's redirect was not followed and the handler runs `Each` again
- **THEN** no event or report followed the first, and the new attempt's redirect is followed (`browser/test/stream.attach.test.mjs`: `a stream whose redirect was not followed starts anew by the visitor, and follows then`)

#### Scenario: Development mode
- **WHEN** a live shard and a live resource each have three redirects not followed, in development mode and outside it
- **THEN** development mode writes one console error for each of the two, and outside it none (`sessionNews.redirect.test.mjs`: `development mode says once per part that a redirect was not followed`)

#### Scenario: The visitor's act joins
- **WHEN** the visitor changes a shard's argument while the ask by news is under way or waits its debounce
- **THEN** the redirect is followed (`sessionNews.follow.test.mjs`: `mixed causes are followed: a frame, or the visitor's change, that joins an ask by news`) and (`sessionNews.redirect.test.mjs`: `a visitor's change that joins a debounced ask makes it the visitor's`)

#### Scenario: A handler waits
- **WHEN** a handler reads a set that the request by news already asks for
- **THEN** the redirect is followed, with one request for both (`sessionNews.redirect.test.mjs`: `a handler that waits for what news asked is the visitor's own: the redirect is followed`)

#### Scenario: A server frame joins
- **WHEN** a frame of the server's own joins the ask that the news made
- **THEN** the redirect is followed (`sessionNews.redirect.test.mjs`: `a request by news that a frame of the server's own shares follows the redirect`)

#### Scenario: A poll
- **WHEN** a polled shard's redirect after news was not followed and its next poll is redirected
- **THEN** the poll's is followed (`sessionNews.follow.test.mjs`: `a poll is followed, also after news whose redirect was not`)

#### Scenario: A frame
- **WHEN** a frame of a new generation arrives without news, also after a server restart or the server's `["reconnect"]`
- **THEN** the redirect is followed (`sessionNews.follow.test.mjs`: `a frame is followed`, `restart, the names are kept (G2): the frame of the new generation is followed`, `the server's reconnect without news, another generation (G2): followed`)

#### Scenario: A lost connection
- **WHEN** the first attempt after a loss fails, news heard before it, during it or never
- **THEN** every part asks and is followed (`sessionNews.follow.test.mjs`: `restart, the first attempt fails: every part asks, and is followed`, `news during a loss: what the next attempt's failure asks is followed`)

#### Scenario: Lost when an outer guard redirects the connection
- **WHEN** the connection made again is answered with a redirect, with news before it, after it or none
- **THEN** the parts' redirects are followed (`sessionNews.redirect.test.mjs`: `parts that ask because the live connection was not made again take the page to the login`)

#### Scenario: A failed part at the next open
- **WHEN** a part failed by a request of the page's own and the connection opens again after a loss
- **THEN** its ask is followed (`sessionNews.follow.test.mjs`: `a part that failed asks at the open after a loss, and is followed`)

#### Scenario: News during a loss
- **WHEN** news comes while the connection is lost, and the next one opens
- **THEN** a failed part is followed, its name kept or not, and one not kept that did not fail is not (`sessionNews.follow.test.mjs`: `news during a loss: a failed part is followed, kept or not; one not kept that did not fail is not`)

#### Scenario: News cut, then lost or hidden
- **WHEN** news cuts an open connection, which is then lost or hidden before it opens
- **THEN** a moved generation is followed, an unmoved one is not (`sessionNews.follow.test.mjs`: `news cut the connection, which was then lost or hidden: the frame of a new generation is followed`)

#### Scenario: Back online
- **WHEN** the browser is online again with a part that failed
- **THEN** its ask is followed (`sessionNews.follow.test.mjs`: `back online: the failed part is followed`)

#### Scenario: A stream after any other end
- **WHEN** a restarting stream ends by the server's `["reconnect"]`, a change its own attach told of, this tab's session change, news and then a hidden page, a shutdown, a loss, a hidden page, its own end or its own failure, and the next request is redirected
- **THEN** the redirect is followed (`browser/test/stream.attach.test.mjs`: `a stream's redirect is followed after any end but another tab's news`)

#### Scenario: This tab's own session change
- **WHEN** an answer of the tab says the session changed, alone, before news or after it, and a failed part asks as the connection opens
- **THEN** its redirect is followed and its answer is no news (`sessionNews.follow.test.mjs`: `this tab's own session change: the failed part is followed, and its answer is no news`)

#### Scenario: A change told by a request that was followed
- **WHEN** the answer to a request flagged as no news, but followed, says the session changed, and a part without an answer asks as the connection made for it opens
- **THEN** its redirect is followed (`sessionNews.follow.test.mjs`: `this tab's own session change, told by an answer that was no news: the part without an answer is followed`)

#### Scenario: A change told by the answer to what news asked
- **WHEN** the answer to an ask by news says the session changed, the connection is open, and the one made for it frames a moved generation
- **THEN** nothing navigates (`sessionNews.born.test.mjs`: `the answer to what news asked tells of a change: the connection made again for it is news'`)

#### Scenario: Such an answer while the connection is refused
- **WHEN** the asks of a refused connection include one answered so, and the connection it revives opens with a moved generation, or fails
- **THEN** nothing navigates (`sessionNews.born.test.mjs`: `such an answer while the connection is refused: what it revives is not followed`)

#### Scenario: An answer that is news itself
- **WHEN** an answer that tells the other tabs, to what another tab's news led to, makes the connection again, which frames a moved generation
- **THEN** nothing navigates, and one message was sent (`sessionNews.born.test.mjs`: `an answer that is news itself, to what another tab's news led to, makes the connection again as news'`)

#### Scenario: After the first frame, or a ping
- **WHEN** the connection made for news has framed a part once, or sent a `ping`, and a frame of a new generation follows
- **THEN** its redirect is followed (`sessionNews.born.test.mjs`: `after the first frame, or a ping, the server's own frames are followed again`)

#### Scenario: The visitor's own change
- **WHEN** the answer to what the visitor's change asked says the session changed, and the new connection frames a moved generation
- **THEN** the redirect is followed (`sessionNews.born.test.mjs`: `an answer to what the visitor's own change asked is followed as before, however often it tells of a change`)

#### Scenario: Made for news, then again for the tab's own reasons
- **WHEN** a connection made for news opens, and is then made again for the tab's own session change or after a loss
- **THEN** a moved generation is followed (`sessionNews.born.test.mjs`: `a connection made for news and then again for the tab's own reasons is the tab's`)

#### Scenario: A stale attach
- **WHEN** an attach is called stale, after news or without
- **THEN** after news a moved generation is not followed on the connection made again; without it, it is (`sessionNews.born.test.mjs`: `a connection made again for a stale attach is still news'`)

#### Scenario: A stale attach without news and a failed part
- **WHEN** a part failed with 403 and an attach is called stale
- **THEN** the part asks and is followed (`sessionNews.born.test.mjs`: `a stale attach without news has every failed part ask, followed`)

#### Scenario: A failure of an ask by news
- **WHEN** a shard's ask by news failed, as the news' connection opened or while the server was full, and it is asked again at a later open or at `online`
- **THEN** it is not followed; a frame of a new generation is (`sessionNews.born.test.mjs`: `a part that failed as news asked it is not followed when it asks again for the failure`)

#### Scenario: A failure of the page's own ask
- **WHEN** a shard's ask by a server frame failed, before or after one by news did, or after a success that followed one
- **THEN** asked again at `online`, its redirect is followed (`sessionNews.born.test.mjs`: `a part that failed as the page asked it, before or after news did, is followed when it asks again`)

#### Scenario: A resource that failed as news asked it
- **WHEN** a live resource's ask failed, after news or without, and the browser is online again
- **THEN** only without news is it followed (`sessionNews.born.test.mjs`: `a live resource that failed as news asked it is not followed when it asks again for the failure`)

#### Scenario: An attach still held as news cut
- **WHEN** news, or the server's `["reconnect"]`, ends the connection of an attach with no answer yet, which then comes stale, full, 500 or not at all
- **THEN** after news the next attempt's redirect is not followed, and the stream makes no second remake; after the server's own it is followed (`browser/test/stream.attach.test.mjs`: `an attach that news left without its connection is not followed, whatever its own answer`)

#### Scenario: A stream news cut, then the connection lost
- **WHEN** news cut a stream's connection, and the next one opens, fails to open, is cut, is shut down or is answered that the server is full
- **THEN** the next attempt's redirect is followed after a failed attempt, a cut and a shutdown, and not after an open or a full server (`browser/test/stream.attach.test.mjs`: `a stream that news cut is followed once the connection was lost meanwhile`)

#### Scenario: A stale attach of a stream news cut
- **WHEN** a restarting stream that news cut, or one the server's `["reconnect"]` ended, attaches again and is answered `stale`, and the connection made for it frames a moved generation
- **THEN** after news nothing navigates; after the server's `["reconnect"]` the redirect is followed (`browser/test/sessionNews.born.test.mjs`: `a stale attach of the stream news cut makes the connection again as news'`)

#### Scenario: A names update the server refused
- **WHEN** an update of the live names is answered 409, that of news content or that of a frame's, and the connection made again frames a moved generation
- **THEN** only after the frame's is the redirect followed (`sessionNews.born.test.mjs`: `a connection made again for a refused update of the names is news' when the update was`)

#### Scenario: A names update the server did not answer
- **WHEN** the update of news content gets no answer, or a 502, or is refused while the page changed its names of its own
- **THEN** the redirect of a moved generation on the connection made again is followed (`sessionNews.born.test.mjs`: `a connection made again for a refused update of the names is news' when the update was`)

#### Scenario: A stream cut by a names update
- **WHEN** an update of the live names is answered 409 while a restarting stream is attached, and the stream's next request is redirected
- **THEN** only the update of news content has the redirect not followed: that of a frame, and one with no answer or a 502, are followed (`sessionNews.born.test.mjs`: `a stream cut by a refused update of the names is followed unless the update was news'`)

#### Scenario: An attempt for news that the server answered
- **WHEN** news cut a stream's connection, and the next attempt is answered with a redirect of the framework, an HTTP redirect, a page or a 503, or fails with no answer, a 500 or an answer that breaks off
- **THEN** the stream's next redirect is followed only after the last three (`browser/test/stream.attach.test.mjs`: `a stream that news cut is followed once the connection was lost meanwhile`)

#### Scenario: Answered more than once
- **WHEN** news cut a stream's connection, two attempts in a row are answered with a redirect, and then one opens nothing again or fails with no answer
- **THEN** the stream, reading directly by then, is followed only after the failure (`stream.attach.test.mjs`: `a stream that news cut is not followed however often the server answers without a connection`)

#### Scenario: An HTTP redirect of the news' connection
- **WHEN** the connection made for news is answered with an HTTP redirect four times, and then opens and frames a moved generation
- **THEN** nothing navigates, at the redirects nor at the frame (`sessionNews.born.test.mjs`: `an HTTP redirect of the news' connection navigates nothing, and is tried again as after a loss`)

### Requirement: The mark of a session change
The mark of a session change SHALL be a cookie that script may read, named
`__Host-templstack-news` or `templstack-news`, which the server sets for an
answer no script sees ("An application tells of its own session change",
capability `sessions`). A page SHALL take it by deleting
each of the two names it finds, with `Path=/; Max-Age=0`, and `Secure` for the
prefixed name, and SHALL have found a mark when a cookie of either name went.
The mark SHALL count by its presence, whatever its value, also an empty one. A
cookie that outlives its deletion, as one of another domain or path does,
SHALL NOT count; a mark beside it that goes SHALL, also one of the same
name. A document that may not
read its cookies SHALL be as one without the mark. An element of the page named
`cookie` SHALL NOT hide it.

#### Scenario: Either name
- **WHEN** a document that has the mark under one name or both, among other cookies, takes it, and takes it again
- **THEN** it finds it once, deletes each name found with its own line and keeps the other cookies (`browser/test/sessionNews.mark.test.mjs`: `the mark is taken under each of its names, and nothing else is`)

#### Scenario: The names the server sends
- **WHEN** `ui.Assets` serves `sessionMark.js`
- **THEN** it takes the mark under `templstack-news` and `__Host-templstack-news`, the names the server writes (`ui` `TestSessionNewsNamesInTheScript`)

#### Scenario: Cookies that only look like it
- **WHEN** the document's cookies have names with more before or after the mark's, `__Secure-templstack-news`, or a value that names it
- **THEN** there is no mark and nothing is written (`sessionNews.mark.test.mjs`: `a cookie that only looks like the mark is none`)

#### Scenario: Any value
- **WHEN** the mark's value is empty, `0`, `2` or `a=b`
- **THEN** it is found and deleted (`sessionNews.mark.test.mjs`: `the mark counts by its presence, whatever its value`)

#### Scenario: A cookie that stays
- **WHEN** a cookie of a mark's name outlives its deletion and a document of a visitor starts
- **THEN** it is no mark and the document sends its page's tag (`sessionNews.mark.test.mjs`: `a mark that survives its deletion is none: another site's cookie of that name tells no tab at every start`)

#### Scenario: A mark beside one that stays
- **WHEN** a cookie outlives its deletion and a mark of either name, its own too, is set beside it
- **THEN** the mark is found once and deleted, and the other cookie stays (`sessionNews.mark.test.mjs`: `a mark beside one that survives counts, under the same name too`)

#### Scenario: Cookies refused
- **WHEN** reading `document.cookie` throws as a document of a visitor starts
- **THEN** it finds no mark, throws nothing and sends its page's tag (`sessionNews.mark.test.mjs`: `a document that may not read its cookies starts as one without the mark`)

#### Scenario: An element named cookie
- **WHEN** the document's `cookie` member is shadowed by an element of the page
- **THEN** the mark is still found and deleted (`sessionNews.mark.test.mjs`: `an element of the page named cookie does not hide the mark`)

### Requirement: A page that finds the mark tells the other tabs
A document that starts the runtime and finds the mark ("The mark of a session
change") SHALL delete it and send exactly one message of news with the tag null
in place of the one with its page's tag. It SHALL then know the tag of the
visitor its page names, and no tag when its page names none or a shared cache
may keep it. The page may have been asked for before the change, and a change
may keep the session and so its tag, so the first tag it hears that equals the
kept one SHALL make it, once, drop the pages it fetched ahead and ask its live
parts again, spaced as news is, but SHALL NOT count as another tab's news for
the refresh of a page whose session is gone (capability `browser-runtime`, "A
page told that its session is gone may fetch itself again"); the connection it
makes is held as one made after the server's own `reconnect`. After that, or
after any news it took, an equal tag is ignored; another tag, `""` or null is
news as in any tab. The accepted cost is that a page rendered after the change
asks once for nothing. A page
shown again from the back-forward cache SHALL take the mark as a starting
document does, send that message and then act as on news. A tab that hears it
SHALL take it as news of an answer's header: drop the pages fetched ahead, make
its live connection again and ask every live part, the redirects of those asks
not followed ("What only another tab's news makes a tab ask never navigates
it"), also on a page that names no visitor. Two documents that both find the
mark before either deleted it SHALL both send, and a tab that hears both acts
on them spaced as any news is ("News is spaced and causes no news").

#### Scenario: One message without a tag
- **WHEN** documents of a visitor's page, of a page of no visitor, of a shared cache's and of one that names no tag start with the mark, under each name, and another starts after each
- **THEN** each sends one message with the tag null and deletes the mark, and the next one sends only its own tag (`browser/test/sessionNews.mark.test.mjs`: `a document that finds the mark posts one message without a tag, in place of its own tag's`)

#### Scenario: It knows its own tag
- **WHEN** a document of a visitor's page found the mark, under either name, and then two documents of the same visitor start, and two of another
- **THEN** it drops its fetched pages, connects again and asks its live parts for the first, does nothing for the second, takes the third as news and ignores the fourth (`sessionNews.mark.test.mjs`: `the document that found the mark asks its live parts again for the first page of its own tag, once`)

#### Scenario: It knows no tag
- **WHEN** a document of a page that names no visitor, or of a shared cache's, found the mark, and then a document of no visitor starts
- **THEN** it takes it as news (`sessionNews.mark.test.mjs`: `a document that found the mark and names no visitor knows no tag: the next such document is news to it`)

#### Scenario: A document asked for before the change
- **WHEN** a document whose page names the old session finds the mark, and then documents of the new one start
- **THEN** it takes the first one's tag as news, and not that of a second of the same visitor (`sessionNews.mark.test.mjs`: `a document of the old session that finds the mark takes the next document's tag as news, once`)

#### Scenario: Two documents of one sign-in
- **WHEN** two documents of the same visitor start at once after a sign-in and one takes the mark before the other looks
- **THEN** one message with the tag null and one with the visitor's tag are sent, each acts once, and the one that took the mark does nothing for a third (`sessionNews.mark.test.mjs`: `two documents of one sign-in start at once: each asks its live parts again once`)

#### Scenario: The same tag before and after
- **WHEN** a tab knows a visitor's tag and a document of the same tag starts without the mark, and then one with it
- **THEN** the tab does nothing for the first and acts for the second (`sessionNews.mark.test.mjs`: `the same account signs in again, its tag the same: the mark's news reaches the other tabs`)

#### Scenario: A restart after a plain sign-in
- **WHEN** a page that found the mark is followed by a document of its visitor in another tab, its live connection is lost twice, and its guard answers `gone refresh` each time
- **THEN** it asked its live parts again for the document and fetches itself again once, and not at all when the document was another visitor's (`browser/test/sessionGone.news.test.mjs`: `the page that found the mark refreshes once after a restart, whatever pages of its visitor started since`)

#### Scenario: Its own tag while hidden
- **WHEN** a page that found the mark is hidden, a document of its visitor starts in another tab, and as the page is shown its guard answers the live connection `gone refresh`
- **THEN** it dropped its fetched pages once and fetches itself again once (`sessionGone.news.test.mjs`: `the page that found the mark hears its own tag while hidden: it refreshes for a session lost meanwhile`)

#### Scenario: A tab that hears it
- **WHEN** a tab with two live shards is open as a document of the same visitor starts with the mark
- **THEN** it drops its fetched pages, makes the connection again listing both names with 0 and asks both (`sessionNews.mark.test.mjs`: `a tab takes the mark's news as a header's: it drops its pages, connects again and asks every live part`)

#### Scenario: A guard redirects what it asks
- **WHEN** a tab whose guard redirects to the login hears the mark's news and its ask is refused
- **THEN** it does not navigate (`sessionNews.mark.test.mjs`: `the mark's news never navigates the tab that hears it`)

#### Scenario: Pages of no visitor
- **WHEN** two tabs of pages that name no visitor are open and a third such document starts with the mark
- **THEN** both act, though the one's start told the other nothing (`sessionNews.mark.test.mjs`: `tabs whose pages name no visitor ignore each other's documents, and hear the mark's news`)

#### Scenario: Two documents find it
- **WHEN** two documents each find the mark while a third tab is open
- **THEN** two messages with different ids are sent, the third tab acts at once and once more after the wait, and all go quiet (`sessionNews.mark.test.mjs`: `two documents that both find the mark both post: a tab that hears them acts at once and once more`)

#### Scenario: Shown from the back-forward cache
- **WHEN** a page is hidden into the back-forward cache, the mark is set, and the page is shown again
- **THEN** it deletes the mark, sends one message with the tag null and connects again (`sessionNews.mark.test.mjs`: `a page shown from the back-forward cache takes the mark: no document started since the handler left it`)

### Requirement: The script element of a page without the runtime
`ui.SessionNewsScript()` SHALL return a component that writes `<script
type="module" src="/_templstack/runtime-HASH/sessionNewsScript.js"></script>`,
`HASH` naming the runtime's directory, with the attribute `nonce`, escaped,
when the render's context has a nonce. In a shard's own answer, whose scripts
never run, it SHALL write nothing. In a page the framework renders (`ui.Page`,
as the generated handler serves) it SHALL write nothing once `ui.Scripts` was
called or in the framework's document, unless the page is `csr=false`, which
loads no runtime: there it SHALL write the element. In a render that holds
nothing of the framework, as a plain handler's, it SHALL write the element,
also beside a `ui.Scripts` of that page; the handler needs only `ui.Assets`
mounted at `AssetsPath` for the files. Where the element stands on a page that
loads the runtime, as one written before `ui.Scripts`, its script SHALL leave
the mark to the runtime ("The script of a page without the runtime").

#### Scenario: A plain handler
- **WHEN** the component is rendered with an empty context, with a nonce and with a nonce holding a quote
- **THEN** it writes the element, the first without `nonce`, the others with it, escaped (`ui` `TestSessionNewsScript`)

#### Scenario: A shard's answer
- **WHEN** the component is rendered in a shard's own render
- **THEN** it writes nothing (`ui` `TestSessionNewsScript`)

#### Scenario: Its files
- **WHEN** `ui.Assets` is asked for `sessionNewsScript.js` and `sessionMark.js` of the runtime's directory
- **THEN** each answers 200 as JavaScript, `Cache-Control: public, max-age=31536000, immutable` (`ui` `TestSessionNewsScriptServed`)

#### Scenario: Beside the runtime
- **WHEN** a page that renders the component is served under a layout that calls `ui.Scripts` and in the framework's document, and then as a `csr=false` page
- **THEN** neither of the first two holds the element, and each `csr=false` one holds it once (`ui` `TestSessionNewsScriptBesideRuntime`)

### Requirement: The script of a page without the runtime
`sessionNewsScript.js` SHALL import no module of the runtime but the one that
takes the mark. It SHALL look as it runs, and again each time its page is
shown from the back-forward cache (`pageshow` with `persisted`), which does
not run it again. Where the page has no script element of the runtime of its
directory and finds the mark ("The mark of a session change"), it SHALL delete
it, send one message on the channel `templstack:session` in the form of the
runtime's, with the tag null ("News of a session change between a browser's
tabs"), and close the channel, so that it keeps the page from no back-forward
cache. Without the mark it SHALL send nothing and write no cookie. On a page
that loads the runtime it SHALL leave the mark to the runtime. Without a
`BroadcastChannel`, or when the browser refuses it, it SHALL still delete the
mark and SHALL NOT throw, nor when the cookies are refused.

#### Scenario: With the mark
- **WHEN** the script runs on a page whose browser has the mark under either name
- **THEN** it deletes it, keeps the other cookies, sends one message `[1, "session", {id, tag: null}]` and holds no channel open (`browser/test/sessionNewsScript.test.mjs`: `a page that finds the mark deletes it, posts one message without a tag and keeps no channel open`)

#### Scenario: A tab that hears it
- **WHEN** a tab with the runtime is open as the script runs with the mark
- **THEN** it takes the message as news and connects again (`sessionNewsScript.test.mjs`: `a tab with the runtime takes the message as news`)

#### Scenario: Without the mark
- **WHEN** the script runs on a page whose browser has other cookies alone
- **THEN** nothing is sent and no cookie is written (`sessionNewsScript.test.mjs`: `a page without the mark posts nothing`)

#### Scenario: A page that loads the runtime
- **WHEN** the script runs on a page that has the runtime's script element, with the mark set
- **THEN** nothing is sent and the mark stays (`sessionNewsScript.test.mjs`: `a page that loads the runtime leaves the mark to it`)

#### Scenario: No channel, or no cookies
- **WHEN** `BroadcastChannel` is absent or throws, or `document.cookie` does
- **THEN** nothing is sent and nothing throws (`sessionNewsScript.test.mjs`: `without a BroadcastChannel, or where the browser refuses it or the cookies, nothing is sent and nothing throws`)

#### Scenario: Shown from the back-forward cache
- **WHEN** the script ran without the mark, its page is hidden, the mark is set, and the page is shown, first as no page from the cache and then as one
- **THEN** only the second time it deletes the mark, sends one message with the tag null and holds no channel open (`sessionNewsScript.test.mjs`: `a page shown from the back-forward cache looks again: the handler left the mark while it was away`)

### Requirement: The live connection tells what a live shard's guard said of the session
The answer to a live connection's request (the 200, also when other names are
kept) and the answer to an update of its names (the 204, or the 409 of checks
that started or ended a session) SHALL carry `X-Templstack-Session` when the
chain run of a listed live shard refused it and set that header to `gone` or
`gone refresh` (`ui.SessionGone`, capability `sessions`): `gone refresh` when
any such run said so, else `gone`. The run of a server event or of a live
resource, a run that handed the request on, a run that panicked or answered
500 or above, a name the server does not know and any other value of the
header SHALL contribute nothing.

When another answer ended or replaced the connection's session while the
checks ran, the answer SHALL NOT carry the guards' word (it may carry the
`changed` of capability `sessions`, "A read of another visitor's page is served
and marked"): the guards judged a
session the browser no longer has, and the page connects again and is told
then. A session ended after that, before the answer is sent, SHALL take the
header off a connect that keeps no name, then answered without a frame, and
off an update refused because its connection ended. A session the checks
themselves ended SHALL NOT silence it. An update's answer SHALL also be
without it when its connection is meanwhile to end for another cause, its
queue of events full.

This protects only a session of `ui.StartSession`, ended in the same process,
on a connection that process holds: the framework SHALL drop nothing for a
session cookie of the application's own, for a shard that polls or for a
connection another process holds, so such a guard passes `refresh` only for a
session it can tell expired or lost from one it signed out. A session that ends later still, or
under a connect that keeps another name, MAY leave the header on the answer.

#### Scenario: A refused live shard
- **WHEN** a page connects and the guard of its live shard calls `ui.SessionGone` and answers 401 or a 303, alone or beside a public shard that is kept
- **THEN** the 200 answer carries what the guard said (`ui` `TestSessionGoneLiveConnect`: `401`, `303`, `refresh`, `beside a kept shard`)

#### Scenario: Two guards
- **WHEN** of two refused live shards one says `gone` and the other `gone refresh`, in either order of the names
- **THEN** the answer carries `gone refresh` (`ui` `TestSessionGoneLiveConnect`: `refresh first of two`, `refresh second of two`)

#### Scenario: Runs that say nothing
- **WHEN** the chain does not call `ui.SessionGone`, calls it and hands on, writes another value, panics or answers 500 after the call, or is that of a server event or a live resource, or the name is unknown
- **THEN** the connection's answer carries no `X-Templstack-Session` (`ui` `TestSessionGoneLiveConnect`: `not said`, `handed on`, `another value`, `panic`, `500`, `event`, `resource`, `unknown name`)

#### Scenario: The session replaced during a connect
- **WHEN** another answer replaces the connection's session while its guard runs, and then the page connects again
- **THEN** the first answer carries no header and the second `gone refresh` (`ui` `TestSessionGoneLiveSessionReplaced`)

#### Scenario: A guard that writes nothing
- **WHEN** the guard of a live shard calls `ui.SessionGone(w, true)` and returns without writing or handing on
- **THEN** the shard is refused and the answer carries `gone refresh` (`ui` `TestSessionGoneLiveConnect`: `nothing written`)

#### Scenario: A guard that ends the session at a connect
- **WHEN** the guard ends the carried session, calls `ui.SessionGone(w, true)` and answers a 303
- **THEN** the answer carries `gone refresh`, `X-Templstack-Live: reconnect` and the session cookie's deletion, with an open frame that keeps nothing and no frame after it (`ui` `TestSessionGoneLiveConnectEndsSession`)

#### Scenario: The session replaced before the answer is sent
- **WHEN** another answer replaces the session after the checks, when the header is already set, during a connect that keeps no name or an update
- **THEN** the connect is answered 200 without a frame and the update 409, both without the header (`ui` `TestSessionGoneSessionReplacedLate`: `connect`, `names`)

#### Scenario: An update of the names
- **WHEN** an update adds a live shard whose guard refuses it and says `gone` or `gone refresh`, or says nothing, or adds only a server event whose guard says `gone refresh`
- **THEN** the 204 carries the shard's guard's word, and nothing in the other two cases (`ui` `TestSessionGoneLiveNames`: `shard`, `shard, refresh`, `shard, not said`, `event`)

#### Scenario: An update whose guard ends the session
- **WHEN** an update's guard ends the connection's session, says `gone refresh` and answers a 303
- **THEN** the update is answered 409 with `gone refresh` (`ui` `TestSessionGoneLiveNames`: `the guard ends the session`)

#### Scenario: The session replaced during an update
- **WHEN** another answer replaces the connection's session while an update's guard runs
- **THEN** the update is answered 409 without the header (`ui` `TestSessionGoneLiveNames`: `another answer replaces the session`)

### Requirement: Connections of sessions ended from another request
`ui.EndSessions(ids ...string)` SHALL end with `["reconnect"]` every live
connection of this process whose session id is among `ids`, an id being what
`ui.StartSession` and `ui.Session` return, in the secure form of the cookie
and in the plain one. A connection's session is the one of "A connection
bound to its session"; while its checks run, the one its request's cookie
carried as it arrived. A connection SHALL also end when a session that a chain
of its checks started (a renewal in middleware) is ended, whether the call
comes before or after the connection is registered, and the session its
request carried SHALL keep counting after it opened under another. It SHALL be callable from any goroutine, inside a
request or outside one, and SHALL NOT wait for a page. It SHALL end no
connection of another session and none without a session, and SHALL ignore an
empty id, an id without a connection, a repeated id and a call without ids. It
SHALL change no cookie and nothing in the application's store: a connection
made afterwards with a cookie of an ended session is checked like any other,
and it is the guards that refuse a session the application deleted.

A connection still at its checks SHALL get `["reconnect"]` right after its
open frame and end, and one that then keeps none of the names it listed SHALL
be answered without any frame, as for "Other connections of a changed
session". Its answer, and that of a names update still at its checks, SHALL
carry no `X-Templstack-Session`, and such an update SHALL be answered 409.

The call reaches this process only: an application with several replicas
calls it in each. It cannot reach a connection of an application with a
session cookie of its own, which has no session the server knows.

#### Scenario: Sessions ended outside any request
- **WHEN** two connections of one session, one of a second, one of a third and one without a session are open, and `ui.EndSessions` is called with the ids of the first two, an empty id and the first id again
- **THEN** the three connections of the first two sessions receive `["reconnect"]` and end, and the other two stay open (`ui` `TestEndSessions`)

#### Scenario: Values that end nothing
- **WHEN** `ui.EndSessions` is called without an id, and with an empty id, the id of a session without a connection and a session's token
- **THEN** no connection receives a frame (`ui` `TestEndSessions`)

#### Scenario: The session is left as it was
- **WHEN** a page connects again with the cookie of a session `ui.EndSessions` named, whose guards still admit it
- **THEN** the new connection stays open (`ui` `TestEndSessions`)

#### Scenario: The id a sign-in returned
- **WHEN** a sign-in over the secure form, and one over a `ui.PlainHTTP` listener, returns `ui.Session`'s id, a page connects with the cookie and the id is given to `ui.EndSessions`
- **THEN** the connection receives `["reconnect"]` and ends (`ui` `TestEndSessionsOfSignIn`)

#### Scenario: Ended while a connection is at its checks
- **WHEN** `ui.EndSessions` names the session of a connection whose chain is running
- **THEN** the connection receives its open frame, then `["reconnect"]`, and ends (`ui` `TestEndSessionsDuringChecks`)

#### Scenario: Beside connects and sign-outs
- **WHEN** several goroutines call `ui.EndSessions` while connections of the named sessions connect and leave and sign-outs run
- **THEN** every open connection of a named session receives `["reconnect"]` and ends, and one of another session stays open (`ui` `TestEndSessionsConcurrent`)

#### Scenario: A session started in the connection's own checks
- **WHEN** a chain of a live connection's checks starts a session and that id is passed to `ui.EndSessions`, in the chain itself or from another goroutine after the connection opened, or the carried id is passed after it opened under the new one
- **THEN** the connection gets `["reconnect"]` and ends; a session started after the connection was released binds nothing (`ui` `TestEndSessionsStartedInChain`, `TestEndSessionsStartedAfterRelease`)

### Requirement: Another visitor's live connection locks the page when it brings content
Where the answer to a live connection's request says `changed`, the page SHALL
be marked, and before the first `event` or `value` frame read over that
connection is delivered it SHALL count as holding another visitor's content
(capability `browser-runtime`, "A page with another visitor's content sends no
act"). The frame that
locks the page SHALL mark it `changed`, in place of a guard's `gone`; a later
frame SHALL leave the mark as it is. The answer alone SHALL NOT lock the page: the other frames carry no
content, and the requests they cause are answered and marked themselves. The
answer to an update of the connection's names is a part's answer, and a marked
one locks the page. A
connection of the page's own visitor, and one asked for before a page of another
tag was shown, SHALL lock nothing.

#### Scenario: The answer alone
- **WHEN** the connection is made again for another visitor while a renewal of the page's session is under way, and no frame follows
- **THEN** the page takes the renewal's tag, acts on and loses the mark (`browser/test/visitor.mixed.test.mjs`: `a live connection of another visitor: its answer alone locks nothing`)

#### Scenario: An event or a value
- **WHEN** such a connection brings a server event or a stream's value, before or after the renewal's answer
- **THEN** it is delivered, the page sends no act and keeps its old tag (`visitor.mixed.test.mjs`: `a live connection of another visitor: its first event frame locks the page, before and after a renewal`, `... value frame ...`)

#### Scenario: The page's own, or an old one
- **WHEN** the connection is the page's own visitor's, or was marked before a page of another tag was shown
- **THEN** its frames lock nothing (`visitor.mixed.test.mjs`: `a live connection of the page's own visitor locks nothing, nor one from before another visitor's page`)

#### Scenario: A guard's word after the lock
- **WHEN** a guard says `gone` on the locked page and another event comes
- **THEN** the mark stays `gone` (`visitor.mixed.test.mjs`: `a guard's word on a locked page stays as more frames come over the live connection`)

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
run other than `Set-Cookie` SHALL go nowhere.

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
from it SHALL connect again and render what moved.

#### Scenario: Restored page
- **WHEN** a connected page is left for another site and restored with the back button
- **THEN** `pageshow` reports it as persisted, a connection opens, and only the shards whose generation moved render again

### Requirement: Live names of a page
A page SHALL list a live shard's name while it has a bound instance of it,
a deferred or lazy one that has not loaded included, with the generation its
instances share, set by every frame received, or 0 when its instances carry
different generations. More than 64 names SHALL be cut to the first 64 in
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
An answer that carries `X-Templstack-Live: reconnect`, unless it is a live
connection's own, SHALL write `["reconnect"]` to every open connection of
this process whose connect carried the session the request carried, and
end it. Other processes SHALL stay bounded by the maximum connection age.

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
The first open of a connection remade because the session changed (an
answer with `X-Templstack-Live: reconnect`: a sign-in or sign-out) SHALL
render again every live instance whose `Failed()` is set, a final status
too: the visitor is someone else now. Later opens, and `online`, follow the
rule of a connection that drops and comes back again.

#### Scenario: Remade for another session
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and an answer carries `X-Templstack-Live: reconnect`
- **THEN** both shards ask again when the new connection opens (`browser` `live.askAgain.test.mjs`)

#### Scenario: A later reopen
- **WHEN** the remade connection opened, the shard is answered 403 again, and the connection drops and opens again
- **THEN** that shard does not ask again (`browser` `live.askAgain.test.mjs`)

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
generation an instance already holds asks nothing of it. A join with the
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

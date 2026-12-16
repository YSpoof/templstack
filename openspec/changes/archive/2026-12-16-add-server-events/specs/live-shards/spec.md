## MODIFIED Requirements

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
optionally with `"events": [NAME...]` after it: at most 64 names of both
kinds together, GEN a whole number below 2^53, each name once, at most 64
KiB; another body SHALL get 400, a larger one 413. The answer SHALL be 200
`application/x-ndjson`, `Cache-Control: no-cache, no-transform`,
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
frame of a shard, `["event", NAME, DETAIL]` per server event, `["attach",
ID, TYPE]`, `["value", ID, VALUE]`, `["end", ID]` and `["fail", ID]` of an
attached stream, `["ping"]` every 15 s, `["reconnect"]` and `["shutdown"]`.
The browser SHALL treat a malformed line, an unknown kind, a line over its
limit or 45 s without a line as a lost connection.

#### Scenario: Idle connection
- **WHEN** a connection is open for 40 s without an invalidation
- **THEN** it has received the open frame and two `["ping"]` frames

#### Scenario: Unknown frame
- **WHEN** a line reads `["content","<p>x</p>"]`
- **THEN** the browser drops the connection as lost, and nothing is rendered from the line

#### Scenario: Open frame
- **WHEN** a page connects listing `tool.cards`, kept, and no event
- **THEN** the first line reads `["open",["tool.cards"],[],30000,CONN]` with a CONN of 22 base64url characters, another for each connection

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

### Requirement: Total connection limit
At most 1000 connections SHALL be open in a program, whatever they carry.
One more SHALL be answered 503 with `Retry-After: 60` after the request
checks and before the body is read or any middleware runs; the first
refusal in a minute SHALL be logged as a warning.

#### Scenario: Limit reached
- **WHEN** the program holds 1000 connections and another arrives
- **THEN** the answer is 503 with `Retry-After: 60`, its body is not read and no middleware runs

### Requirement: Refusals by the checks are final
A connection answered 400, 403, 404, 405, 413 or 415, or whose open frame
keeps none of the names it listed, SHALL NOT be retried by that page, also
when it is shown again, and SHALL be reported once in the console. The page
SHALL connect again only when its live names change.

#### Scenario: Refused by a proxy rule
- **WHEN** a connection is answered 403 and the page is later hidden and shown
- **THEN** no further connection is attempted from that page and the console reports it once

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
- **THEN** the page connects again listing the new names, and closes the old connection

#### Scenario: Instances that differ
- **WHEN** a page holds two instances of `tool.cards` whose markers carry generations 7 and 9
- **THEN** the connection lists `tool.cards` with 0, and the server answers with a refresh frame for it

#### Scenario: Only a restarting stream
- **WHEN** a page without live shards runs `Each` of a stream declared with `ui.Restart`
- **THEN** the page connects with `{"shards":{}}` and the stream attaches to that connection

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

## ADDED Requirements

### Requirement: A connection bound to its session
A connection SHALL record the id of the session the cookie of its request
carried when it arrived, never one a chain set during the checks, or none.
Its id SHALL be drawn from 16 random bytes for each connection and SHALL
NOT be derived from the session.

#### Scenario: Chain that starts a session
- **WHEN** a chain starts a session during the connect checks of a request without a session cookie
- **THEN** the connection is recorded without a session, and an attach request carrying the new cookie is answered 409 `stale`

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

#### Scenario: Sign-out in another tab
- **WHEN** two tabs of one session hold connections and a third request of that session ends it
- **THEN** both connections receive `["reconnect"]` and end, and a connection of another session receives nothing

### Requirement: Lines the browser reads
The browser SHALL read a `value` line of an attached stream up to the
stream frame limit plus 32 bytes and every other line up to 4 KiB. CONN
SHALL be 22 characters of base64url.

#### Scenario: Large value
- **WHEN** an attached stream's value line is 100 KiB
- **THEN** the browser hands the value to the stream's function

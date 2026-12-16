## MODIFIED Requirements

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

### Requirement: Live names of a page
A page SHALL list a live shard's name while it has a bound instance of it,
a deferred or lazy one that has not loaded included, with the generation its
instances share, set by every frame received, or 0 when its instances carry
different generations. A page with no live name SHALL open no connection.
More than 64 names SHALL be cut to the first 64 in sorted order, reported
once.

#### Scenario: No live shard
- **WHEN** a page without live shards loads
- **THEN** no request to `/_templstack/live` is sent

#### Scenario: New name after navigation
- **WHEN** a connected page navigates in place to a page with a live shard it did not list
- **THEN** the page connects again listing the new names, and closes the old connection

#### Scenario: Instances that differ
- **WHEN** a page holds two instances of `tool.cards` whose markers carry generations 7 and 9
- **THEN** the connection lists `tool.cards` with 0, and the server answers with a refresh frame for it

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

## ADDED Requirements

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

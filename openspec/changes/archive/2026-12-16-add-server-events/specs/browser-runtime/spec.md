## ADDED Requirements

### Requirement: A restarting stream rides the live connection
An attempt of a restarting stream SHALL wait for the page's live connection
to open, not counted in the busy mark, send its stream request with
`X-Templstack-Attach: CONN.ID`, ID a counter of the connection, and hand the
function each value of the connection's frames for its ID, in order, frames
that arrive before the attach answer included. A stream without `restart`
SHALL never attach.

#### Scenario: One lasting request per page
- **WHEN** a page shows a live shard and runs a restarting stream
- **THEN** it holds one lasting request

### Requirement: Ends of an attached attempt
`["end", ID]` SHALL end an attached attempt as `["end"]` does, `["fail", ID]`
as `["fail"]`, the connection's `["shutdown"]` as a direct stream's
shutdown, and a lost connection as a cut stream (`stream failed`). The
release of the handler SHALL send one detach per task for all its released
streams, with `keepalive`.

#### Scenario: Release
- **WHEN** the handlers of two attached streams are released in one task
- **THEN** one detach request names both IDs

### Requirement: Planned ends restart quietly
An attached attempt that the connection's planned end cut (its reconnect,
the page hidden, a changed session) SHALL start again at once when the page
is visible, with no wait counted, no `Failed()` and no `templstack:error`.
An open restarting stream SHALL therefore stop while its page is hidden.

#### Scenario: Hidden while open
- **WHEN** an attached restarting stream's page is hidden and shown again
- **THEN** the stream ends while hidden, attaches again when shown, and `Failed()` stays empty without `templstack:error`

### Requirement: Falling back to a direct stream
An attempt SHALL read the stream directly, as before, when the live
connection is capped (429, 503) or refused, or the attach is answered
`full`; on `stale` it SHALL make the connection again and attach once more,
and on a second `stale` read directly.

#### Scenario: Full server
- **WHEN** the live connection is answered 503 and a restarting stream starts
- **THEN** the stream's request carries no attach header and its values arrive in its own answer

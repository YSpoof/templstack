## MODIFIED Requirements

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

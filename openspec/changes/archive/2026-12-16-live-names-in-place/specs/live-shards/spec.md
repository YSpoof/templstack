## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Names changed in place
When an open connection's names change, the page SHALL send `POST
/_templstack/live/names` with the connection's id and the whole new set,
one at a time, then the latest. The server SHALL check it as a connection,
bound to its session, and SHALL swap the names between two frames, writing
`["names", SHARDS, EVENTS, BOUND]` there.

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
- **THEN** the page ends the connection as lost

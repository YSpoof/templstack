## ADDED Requirements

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

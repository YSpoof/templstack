## ADDED Requirements

### Requirement: The deferred shard marker
A shard start comment SHALL mark a deferred shard with the word `defer`
between the instance and the payload: `ts# TOKEN NAME INSTANCE defer
PAYLOAD`. The server's writer and the runtime's reader SHALL agree on both
forms through a shared table. A deferred marker without the page's token, or
of a malformed form, SHALL bind no shard and send no request.

#### Scenario: Marker forms
- **WHEN** the shared table lists an ordinary and a deferred start comment
- **THEN** the server writes exactly those forms and the runtime reads the deferred one as deferred and the other as ordinary

#### Scenario: Forged deferred marker
- **WHEN** a comment `ts# hello.results 1 defer []` without the page's token stands in the page
- **THEN** no shard request is sent for it

### Requirement: Words of a shard marker
The fields between a shard start comment's instance and its payload SHALL be
a list of words, each a lower-case name optionally followed by `=` and a
decimal number; the payload SHALL be the first field that starts with `[`. A
word the runtime does not know SHALL make the marker malformed: the shard is
reported as skipped and sends no request. A marker without words SHALL keep
today's form.

#### Scenario: Unknown word
- **WHEN** a start comment with the page's token reads `ts# TOKEN hello.results 1 later []`
- **THEN** the console reports the shard as skipped and no shard request is sent

#### Scenario: No words
- **WHEN** a shard is placed with `Component` and has no options
- **THEN** its start comment is `ts# TOKEN NAME INSTANCE PAYLOAD`, as before this change

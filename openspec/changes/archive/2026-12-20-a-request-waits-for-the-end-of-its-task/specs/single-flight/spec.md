## MODIFIED Requirements

### Requirement: A handler runs before the riders land
The runtime SHALL apply the entries of a call's answer in a task of its
own, after the code that awaits the call has run up to its next wait of
something not yet settled, also in a handler inside the shard it
refreshes. Statements after a later wait SHALL run when that wait ends,
also when the shard has rendered again meanwhile. A change of an argument
made after the answer was read SHALL send once its own task is over, after
the task of the riders: the entry lands and the answer of that newer request
replaces it, with no other request.

#### Scenario: Handler inside the refreshed shard
- **WHEN** a handler inside the list runs `msg.Set(toggle.Call(id)); done.Set(true)` and the answer carries the list
- **THEN** `msg` and `done` are set before the list's new content lands

#### Scenario: A second call
- **WHEN** the same handler then calls another procedure and sets a signal after it
- **THEN** the second call is sent and the statement after it runs when its answer arrives, against the list's new content

#### Scenario: A change in the gap
- **WHEN** an argument of the refreshed instance changes between the call's answer and the landing of its entries
- **THEN** one request carries the new value, sent after the entry landed; the entry shows while it is under way and its answer replaces it (`browser` `runtime.singleflight.test.mjs`: `a shard request asked for in the gap replaces the ride's entry`)

## ADDED Requirements

### Requirement: A ride covers a change of the values it carries
A ride sent with the instance's current argument values SHALL cover a change
of the instance's arguments to exactly those values while it is under way: no
request of its own SHALL be sent for that change, and the ride's entry SHALL
show. A ride that shows nothing (the call fails, its answer carries no entry)
SHALL send the covered values as a request of the instance's own. A change to
other values
during the ride SHALL be sent as any change and the ride's entry SHALL NOT be
shown over it. A change away from the ride's values and back after the ride
landed SHALL send, as the ride records no values sent.

#### Scenario: A change and a call in one handler
- **WHEN** a handler runs `q.Set(x); save.Call()` and `save` declares the shard over `q`
- **THEN** one request is sent, the call, carrying `x` for the instance, no shard request leaves, and the ride's entry shows (`browser/test/shard.rideCover.test.mjs`: `q.Set(x); save.Call() sends the call alone, and its ride's entry shows`)

#### Scenario: The call fails
- **WHEN** the same call answers 500
- **THEN** a shard request for `x` is sent after it and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a ride covering a change that fails sends the covered values`)

#### Scenario: The answer carries no entry
- **WHEN** the same call answers without an entry for the instance
- **THEN** a shard request for `x` is sent after it and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a ride covering a change that answers without an entry sends the covered values`)

#### Scenario: A change to other values during the ride
- **WHEN** `q` is set to `y` while the call is under way
- **THEN** a request for `y` is sent, the ride's entry is not shown over it, and the page ends showing `y` (`browser/test/shard.rideCover.test.mjs`: `a change to other values while the ride runs is sent, and the ride's entry does not show over it`)

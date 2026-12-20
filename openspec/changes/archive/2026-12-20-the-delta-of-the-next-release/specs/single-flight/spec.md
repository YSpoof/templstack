## MODIFIED Requirements

### Requirement: A ride covers a change of the values it carries
A ride sent with the instance's current argument values SHALL cover a change
of the instance's arguments to exactly those values while it is under way: no
request of its own SHALL be sent for that change, and the ride's entry SHALL
show. A ride that shows nothing (the call fails, its answer carries no entry)
SHALL send the covered values as a request of the instance's own. A ride that
takes over a change SHALL cover it as it covers one made while it runs: a
waiting change whose wait the ride ends, a request queued or under way that
the ride aborts, and a change an earlier ride covered. A ride that took over or
covered a change SHALL either show the instance's content for the current
values or send them: one whose entry lands but is not shown (a replace that
throws, a view transition that is rejected, no entry for the instance) SHALL
send the values after all, as one request of the instance's own (merged with
one a refresh asks for). With two calls the second ride takes over the cover of
the first. A change to other values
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

#### Scenario: A waiting change a call takes as its ride
- **WHEN** a change to `x` waits in a debounce, a call takes it as its ride, and the ride's entry fails to show (a replace that throws, also in a view transition) or the answer carries no entry
- **THEN** the call carries `x`, no shard request leaves while it runs, and after it a shard request for `x` is sent and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a waiting change a call takes as its ride is sent when its entry fails to show`, `... when its entry fails to show in a view transition`, `... when the answer carries no entry`)

#### Scenario: A second ride takes over the first's cover
- **WHEN** `q.Set(x); save.Call()` covers `x` by a first ride, a second call's ride takes the first's place and its entry fails to show
- **THEN** the second call carries `x`, the first call's request is not aborted, and after the second's answer a shard request for `x` is sent and its answer shows (`browser/test/shard.rideCover.test.mjs`: `a second call's ride that takes over a covering ride and fails to show sends the covered values`)

#### Scenario: A change to other values during the ride
- **WHEN** `q` is set to `y` while the call is under way
- **THEN** a request for `y` is sent, the ride's entry is not shown over it, and the page ends showing `y` (`browser/test/shard.rideCover.test.mjs`: `a change to other values while the ride runs is sent, and the ride's entry does not show over it`)

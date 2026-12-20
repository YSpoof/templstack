## MODIFIED Requirements

### Requirement: The runtime sends the declared instances with a mutation
When a procedure that declares shards is sent, or a form that declares
shards is submitted in place, the runtime SHALL send in the same request
the request each live instance of a declared shard would send for itself,
in document order, at most 16, within the body's limits. An instance whose
request does not fit the room the call's body leaves (its limit less the
arguments and the rides before it) SHALL NOT ride and SHALL take over nothing
it owes: a change waiting in its debounce keeps its wait, a request of its own
under way is not aborted, and the answer's refresh of the shard asks for the
instance once after that, merged with what it owes, while an answer that
refreshes nothing leaves the wait to end and send as it would. An instance sent so
SHALL be pending from the send. Without an instance the body SHALL stay as
before. An instance whose request waits to be sent again SHALL ride at once
and its retry SHALL be dropped; one whose retry is in flight SHALL have it
aborted, and its late answer SHALL be ignored. A ride SHALL record no values
sent: a change of an argument away and back after it SHALL send again.

#### Scenario: Call with two instances
- **WHEN** a handler calls `todos.add("milk")` on a page with two instances of `todos.list`
- **THEN** one request goes out, carrying both instances' requests, and both instances are pending

#### Scenario: No instance on the page
- **WHEN** the same call is made on a page without `todos.list`
- **THEN** its body is `[["t","milk"]]`

#### Scenario: Over the room
- **WHEN** the instances' requests would take the call body over 1 MiB, or there are more than 16
- **THEN** the call carries those that fit and the others are asked for after the answer

#### Scenario: A debounced change over the room keeps its wait
- **WHEN** `q` changed and its instance waits for its debounce of 300 ms, and a call whose arguments leave no room for a ride is sent and answered with a refresh of the shard
- **THEN** the wait goes on during the call, nothing is sent at 250 ms, and after the answer the instance sends one request for the new value when its wait ends (`browser/test/shard.rideNotes.room.test.mjs`: `a debounced change over the room keeps its wait; the answer's refresh sends it once`)

#### Scenario: A debounced change over the room, nothing refreshed
- **WHEN** the same call is answered without a refresh of the shard
- **THEN** nothing is sent at 299 ms and the request for the new value is sent at 300 ms (`browser/test/shard.rideNotes.room.test.mjs`: `a debounced change over the room is sent when its wait ends, the answer refreshing nothing`)

#### Scenario: A request under way over the room
- **WHEN** the instance's request for the new value is under way when a call that leaves it no room is sent
- **THEN** that request is not aborted, and after the answer's refresh the instance sends one more (`browser/test/shard.rideNotes.room.test.mjs`: `a request under way over the room is not aborted; the answer's refresh follows it`)

#### Scenario: An instance over the room that owes nothing
- **WHEN** a call that leaves the instance no room is answered with a refresh of the shard
- **THEN** the instance sends one request after the answer and none before (`browser/test/shard.rideNotes.room.test.mjs`: `an instance over the room that owes nothing is refreshed once after the answer`)

#### Scenario: A ride while a retry waits
- **WHEN** an instance's refresh fails without an answer and a call that declares it is made 50 ms later
- **THEN** the call carries the instance's request, the retry is never sent, the answer's entry shows and nothing is reported (`browser` `retryTurn.ride.test.mjs`: `F: a ride while a retry waits takes its place; the retry is dropped`)

#### Scenario: A ride while a retry is under way
- **WHEN** a call that declares the instance is made while its retry is in flight, and the retry's answer arrives after the call's
- **THEN** the retry was aborted, the late answer is ignored and the call's entry stays shown (`browser` `retryTurn.ride.test.mjs`: `F: a retry under way when a ride starts is aborted; its late answer is ignored`)

#### Scenario: A change after a ride
- **WHEN** an argument changes away and back after a ride landed
- **THEN** one request is sent for each change, the second of them for the old values (`browser` `retryTurn.ride.test.mjs`: `F: a ride records no values sent: a change away and back after it asks again`)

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
one a refresh asks for). A ride that ends after its instance's owner was
released SHALL schedule nothing: no timer, no task and no request. A load or a
poll (a deferred shard's load, a polled shard's request) that a ride took over,
queued or under way, and that shows nothing SHALL go out again as a load, through the
fetch a load or a poll uses and not as a change of values. A `cancel` of a ride that
took over a debounced wait sends nothing, as a cancelled request sends nothing,
the content kept standing for the answer. With two calls the second ride takes over the cover of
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

#### Scenario: A request under way that the ride takes over
- **WHEN** the instance's request for `x` is under way and a call that declares the shard is made, and the call's answer carries the instance's entry
- **THEN** the request for `x` is aborted, the call carries `x` for the instance, no other shard request leaves, and the entry's content shows (`browser/test/pins.rideTakesOver.test.mjs`: `a ride that takes over a request under way shows its entry and sends nothing more`)

#### Scenario: A ride that took over a request under way shows nothing
- **WHEN** the same call fails, or is answered without an entry for the instance
- **THEN** one request for `x` is sent after the call, and its answer shows, the aborted request being the only other (`browser/test/pins.rideTakesOver.test.mjs`: `a ride that took over a request under way and fails sends the values once`, and `... and shows nothing sends the values once`)

#### Scenario: A released owner
- **WHEN** `q.Set(x); save.Call()` rides one instance, the page's owner is released while the call is under way and the call fails
- **THEN** the end of the ride schedules no timer and no task, and sends no request (`browser/test/shard.rideNotes.test.mjs`: `a covering ride of a released owner schedules nothing when it ends`)

#### Scenario: A deferred load or a poll that a ride took over
- **WHEN** the load of a deferred shard, or a poll of a shard with `every=1000`, is under way and a call that declares the shard is made and fails
- **THEN** the load or poll is aborted by the ride and sent again once through the load fetch, and nothing is sent through the page's plain fetch (`browser/test/shard.rideNotes.test.mjs`: `a deferred load a ride took over and did not show goes out again as a load`, and `a poll a ride took over ...`)

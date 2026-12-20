## MODIFIED Requirements

### Requirement: How long an optimistic value shows
A run's layers SHALL end together once the run has ended (returned, or
stopped at any call) and every shard request of the document that is
pending once the run's last writes are applied has ended (answered, failed,
refused, not sent, or superseded). Pending SHALL mean what a shard's
`Pending()` means. A request queued after that moment SHALL NOT be waited
for, and the wait SHALL last at most 30 seconds. A layer that waited for a
request whose wait ends without one (the change undone, or covered by the
request under way or by the content shown) SHALL end with the request under
way, or at once when there is none, and not after the limit. A ride that
takes over a wait SHALL take over its waiters: the layer ends when the ride's
entry lands.

#### Scenario: Result written by the handler
- **WHEN** a handler runs `done.SetOptimistic(true); done.Set(toggle.Call(id))` and the call answers `true`
- **THEN** the page shows `true` throughout, with no moment showing `false`

#### Scenario: Refresh caused by the call
- **WHEN** the call's answer names a shard in `X-Templstack-Refresh`
- **THEN** the layer shows until that shard's new content is shown, and both change in the same task, before the page is painted

#### Scenario: Failed call
- **WHEN** the call answers 500
- **THEN** the handler stops at the call and the page shows the value the signal held before, once the shard requests of that moment have ended

#### Scenario: Redirected call
- **WHEN** the call answers with a redirect
- **THEN** the layer shows until the destination replaces the page

#### Scenario: Later request not waited for
- **WHEN** the visitor types into a search shard after the run ended
- **THEN** the layer ends without waiting for that search's request

#### Scenario: Shard request that never answers
- **WHEN** a run ends while a shard request is under way that never answers
- **THEN** the layer ends 30 seconds later

#### Scenario: Dropped call
- **WHEN** a procedure with the `Drop` policy has a call under way and a second click layers `done` and calls it again
- **THEN** the second call is dropped, its layer ends, and the first click's layer shows again

#### Scenario: Replaced call
- **WHEN** a procedure with the `Latest` policy has a call under way from a run that layered `query` with `a`, and a second run layers it with `ab` and calls it again
- **THEN** the first run ends when its call is replaced, and `ab` shows until the second run's layers end

#### Scenario: Stream
- **WHEN** a handler layers `status` with `loading` and reads a stream with `Each`
- **THEN** the layer shows until the stream has ended and the shard requests of that moment have ended

#### Scenario: Debounced shard
- **WHEN** the run's last write changes an argument of a shard whose requests wait for a delay
- **THEN** the layer shows until that delay has passed and the request that follows has ended

#### Scenario: Lazy shard not loaded
- **WHEN** the run's last write changes an argument of a lazy shard instance that has not loaded
- **THEN** the layer does not wait for that instance

#### Scenario: A change undone by the next listener
- **WHEN** a handler layers `shown` and changes a shard's argument, and the next listener of the same event changes it back to the value of the request last sent
- **THEN** nothing is sent and the layer ends with the event (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a change the next listener of the event undoes ends with the event`)

#### Scenario: Debounced change undone
- **WHEN** a handler layers `shown` and changes an argument of a shard with a debounce of 300 ms, and the argument changes back inside the delay
- **THEN** nothing is sent and the layer ends when the change is undone, not after the limit (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a debounced change undone inside the debounce ends when it is undone`)

#### Scenario: Change undone while a request is in flight
- **WHEN** a request for `a` is under way, a handler layers `shown` and changes the argument to `go`, and the next listener changes it back to `a`
- **THEN** nothing is sent and the layer ends when the answer of `a` lands (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a change undone to the values of the request in flight ends when its answer lands`)

#### Scenario: A change the run caused
- **WHEN** a handler layers `shown` and changes an argument of a shard, which sends once the task is over
- **THEN** the layer shows until that request's answer is shown (`browser/test/shard.oneTaskKeeps.test.mjs`: `an optimistic layer ends after the request its run's change caused`)

#### Scenario: A ride takes the wait
- **WHEN** a handler layers `shown`, changes an argument of a debounced shard, and a call that declares the shard takes the change as its ride
- **THEN** the layer ends when the ride's entry lands, and no shard request leaves (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a debounced change a call takes as its ride ends when the ride's entry lands`)

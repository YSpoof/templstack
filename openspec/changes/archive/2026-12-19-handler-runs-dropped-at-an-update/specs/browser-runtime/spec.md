## MODIFIED Requirements

### Requirement: Debounced and throttled handlers
A handler with `debounce:N` SHALL run N milliseconds after the last event
that passed its filters, with that event's snapshot. A handler with
`throttle:N` SHALL run at the first event, then at most once per N
milliseconds, with one more run at the end of a window in which events
fired, with the latest snapshot. A pending run, debounced or throttled,
SHALL be dropped when the element's part of the page is released or its
content is updated (a shard swapped in, a block or a row rendered again, a
navigation), whatever the update keeps: keyed or unkeyed rows, an element
with an id, a handler with the same captures. No run SHALL fire for another
record. The handler of the updated content SHALL run as usual for the next
event. A waiting write of a bound field is not a pending run: it survives
the update (Pending field writes on release).

#### Scenario: Debounce
- **WHEN** a `debounce:300` input handler gets events at 0, 100 and 200 ms
- **THEN** it runs once, at 500 ms, with the value of the last event

#### Scenario: Throttle
- **WHEN** a `throttle:1000` handler gets events at 0, 100 and 900 ms
- **THEN** it runs at 0 ms and at 1000 ms, the second time with the snapshot of 900 ms

#### Scenario: Debounced run waiting at an update
- **WHEN** a debounced handler's shard is rendered again 100 ms into its wait and the new content keeps the element with the same handler and captures
- **THEN** the run is dropped, and the next event runs the new handler (`browser` `model.handover.test.mjs`)

#### Scenario: Released while pending
- **WHEN** a debounced handler's shard is rendered again before its delay ends and the new content no longer has the element
- **THEN** the handler does not run (`browser` `model.handover.test.mjs`)

#### Scenario: Throttle released while pending
- **WHEN** a throttled handler's part of the page is released while its trailing run waits
- **THEN** the trailing run does not happen (`browser` `runtime.options.test.mjs`)

#### Scenario: An unkeyed row removed inside the wait
- **WHEN** the rows of an unkeyed list have a debounced handler capturing their id, row A has a pending run, and the update removes row A, so the morph gives its element to row B
- **THEN** nothing runs; the next event runs row B's handler (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: An index captured in an unkeyed list
- **WHEN** the rows of an unkeyed list have a debounced handler capturing their index, row A (index 0) has a pending run, and the update removes row A, so row B, now index 0, keeps A's element with the same capture
- **THEN** nothing runs: no save of A's text under index 0 (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: Unkeyed rows reordered inside the wait
- **WHEN** the update reorders unkeyed rows A and B while A has a pending run
- **THEN** nothing runs (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: Keyed rows reordered inside the wait
- **WHEN** the update reorders keyed rows A and B while A has a pending run
- **THEN** nothing runs; the next event runs the row's handler (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: A handler that captures another record
- **WHEN** a field's debounced handler captured record A, and the update keeps the field with a handler that captures record B
- **THEN** the run is dropped (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: A field with an id outside any list
- **WHEN** a search field with an id and a debounced handler has a pending run, and an update keeps it with the same handler and captures
- **THEN** the run is dropped; the next event runs the handler (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: The same signal rendered with another value
- **WHEN** the update keeps the element with a handler that captures the same signal, rendered with another value
- **THEN** the run is dropped; the next event runs the new handler (`browser` `handler.pendingRunDropped.test.mjs`)

# Spec Delta

## MODIFIED Requirements

### Requirement: Option words of a shard marker
The start comment of a shard with options SHALL carry them as words after
the placement word: `debounce=MS`, `every=MS` and `live=GEN`, in that order,
MS the delay in whole milliseconds, GEN a whole number below 2^53; a lazy
placement SHALL carry `lazy`. A number outside the limits of the shared
table, a word that takes a number without one, or a word given twice SHALL
make the marker malformed: no shard is bound and no request is sent.

#### Scenario: Marker of a debounced shard
- **WHEN** a shard registered with `ui.Debounce(300*time.Millisecond)` is placed with `Component` as instance 1
- **THEN** its start comment reads `ts# TOKEN hello.results 1 debounce=300 PAYLOAD`

#### Scenario: Out of range
- **WHEN** a start comment with the page's token carries `every=10`
- **THEN** the console reports the shard as skipped and no timer is started

#### Scenario: Marker of a live polled shard
- **WHEN** a shard registered with `ui.Every(5*time.Second), ui.Live()` is placed lazily as instance 2
- **THEN** its start comment reads `ts# TOKEN tool.cards 2 lazy every=5000 live=GEN PAYLOAD`, GEN the shard's generation

#### Scenario: Live without a generation
- **WHEN** a start comment with the page's token carries `live`
- **THEN** the console reports the shard as skipped and its name is not listed on a live connection

### Requirement: Page-wide busy mark

The runtime SHALL set `data-templstack-busy` on the `html` element once procedure calls, streams, shard requests or form submissions have been under way without a break for 200 ms, and SHALL remove it when none is (success, failure, abort, drop, page release). A shard's poll or live refresh, a deferred or lazy shard's first load, a live connection and a navigation in place SHALL NOT count; a redirect hands over to the navigation's mark. A left page SHALL NOT leave a count behind.

#### Scenario: Fast request

- **WHEN** a procedure call is answered within 200 ms
- **THEN** the `html` element never carries `data-templstack-busy`

#### Scenario: Slow request

- **WHEN** a procedure call has been under way for 200 ms
- **THEN** the `html` element carries `data-templstack-busy` until the call ends, then not

#### Scenario: Chain of short requests

- **WHEN** a call runs from 0 to 150 ms and another from 100 to 250 ms
- **THEN** the mark appears at 200 ms and goes at 250 ms; two short calls that never overlap show nothing

#### Scenario: Redirect

- **WHEN** a slow call is answered with a redirect followed in place
- **THEN** the busy mark goes in the same task as the navigation's own mark appears on the `html` element

#### Scenario: Overlapping requests

- **WHEN** a second call starts while the first is under way and the first ends after the mark appeared
- **THEN** the mark stays until the second call ends

#### Scenario: Poll and deferred load

- **WHEN** a deferred shard loads, or a polled shard asks again, for longer than 200 ms
- **THEN** the mark does not appear

#### Scenario: Page released

- **WHEN** the page is replaced in place while a call or a form submission of it is under way
- **THEN** the mark is removed and a later request of the next page counts from zero

#### Scenario: Push

- **WHEN** a live frame makes a shard ask again for longer than 200 ms while the live connection stays open
- **THEN** the mark does not appear

### Requirement: Event after a shard update

The runtime SHALL dispatch `templstack:shard` on the page's `document` after a shard's markup was replaced by an answer (a deferred shard's first load, every render again), once the update is complete, also in a view transition. The detail SHALL be `{ name, instance, elements }`: elements are the shard's top-level elements on the page, in document order. A superseded answer, and an unchanged answer (204 with the digest sent), SHALL dispatch nothing. The event SHALL NOT bubble nor be cancelable.

#### Scenario: Render again

- **WHEN** a signal argument of shard `search` changes and the answer is put on the page
- **THEN** one `templstack:shard` with detail `{ name: "search", instance, elements }` reaches a listener on `document`, which already sees the new markup

#### Scenario: Elements of the shard

- **WHEN** an answer of a text, a `p` element and a comment replaces the shard's content
- **THEN** `detail.elements` holds that `p` element alone, as it is in the document; an answer without elements gives an empty array

#### Scenario: Superseded answer

- **WHEN** a second request of the shard is sent before the first one's answer arrives
- **THEN** the first answer dispatches nothing and the second one dispatches one event

#### Scenario: In a view transition

- **WHEN** the shard's update runs inside a view transition
- **THEN** the event is dispatched after the update ran, not before, also when the update queued a follow-up request for a value the visitor changed meanwhile

#### Scenario: Unchanged answer

- **WHEN** a poll of shard `search` is answered 204 with the digest it sent
- **THEN** no `templstack:shard` is dispatched

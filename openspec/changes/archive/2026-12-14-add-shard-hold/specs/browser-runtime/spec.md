## ADDED Requirements

### Requirement: Event before a shard update

After a shard answer that changes the page was received and checked, before anything of it is applied or a view transition starts, the runtime SHALL dispatch `templstack:beforeshard` on the page's `document`, not bubbling and not cancelable, with detail `{ name, instance, hold }`, `name` and `instance` as in `templstack:shard`. Every cause of a shard update SHALL dispatch it; a 204, content equal to the last answer the instance received, a page's first render and a navigation SHALL NOT.

#### Scenario: Every cause

- **WHEN** an answer that changes the shard arrives for a refresh, a signal argument change, a poll, a frame of a live shard, the refresh header of a procedure's or form's answer, or a lazy or deferred load
- **THEN** one `templstack:beforeshard` with `name` and `instance` of the shard reaches a listener on `document` before any node of the shard changes

#### Scenario: Unchanged answer

- **WHEN** a poll is answered 204 with the digest it sent, or with content equal to the last answer
- **THEN** no `templstack:beforeshard` is dispatched

### Requirement: Holding a shard update

`hold(value)` of a `templstack:beforeshard` detail, called during dispatch any number of times by any listener, SHALL delay the update until every held thenable settled, fulfilled or rejected, or 5 seconds passed, whichever comes first. A value that is not thenable SHALL be ignored. A call after dispatch SHALL do nothing and, in development mode, be reported once. Without a hold the answer SHALL be applied in the same task as without a listener.

#### Scenario: No hold

- **WHEN** a listener of `templstack:beforeshard` holds nothing, or no listener is registered
- **THEN** the answer is applied in the same task in which it was read, as before this event existed

#### Scenario: One hold

- **WHEN** a listener calls `e.detail.hold(p)` and `p` is still pending
- **THEN** no node of the shard changes and `Pending()` stays true until `p` settles; then the update is applied and `templstack:shard` follows

#### Scenario: Several holds

- **WHEN** two listeners each hold a promise
- **THEN** the update waits until both settled

#### Scenario: Rejected promise

- **WHEN** a held promise rejects
- **THEN** the update is applied as for a fulfilled one, with no failure

#### Scenario: Bound

- **WHEN** a held promise never settles
- **THEN** the update is applied 5 seconds after the event

#### Scenario: Late hold

- **WHEN** a listener keeps `hold` and calls it after dispatch, in development mode
- **THEN** nothing waits and the console reports it once

#### Scenario: Pointer held on a control

- **WHEN** a page script holds a shard's updates while a pointer is down inside it and a live frame or poll brings new content
- **THEN** no node of the shard changes until the pointer is released, the click reaches its handler, and the update is applied after

### Requirement: A held shard update

While its update is held the instance SHALL stay pending. A newer request of the instance SHALL drop the held answer as a superseded one, and the newer answer SHALL dispatch its own `templstack:beforeshard`. The instance's release SHALL drop the held answer without an error or an event.

#### Scenario: Newer answer while held

- **WHEN** a refresh sends a newer request of the instance while its last answer is held
- **THEN** the held answer is never applied and dispatches no `templstack:shard`; the newer answer dispatches its own `templstack:beforeshard`

#### Scenario: Instance released while held

- **WHEN** the page is left by navigation, or the parent shard renders again, while an update is held
- **THEN** the held update is dropped without an error or an event

## MODIFIED Requirements

### Requirement: Event after a shard update

The runtime SHALL dispatch `templstack:shard` on the page's `document` after a shard's markup was replaced by an answer (a deferred shard's first load, every render again), once the update is complete, also in a view transition or a hold. The detail SHALL be `{ name, instance, elements }`, `elements` the shard's top-level elements on the page, in document order. A superseded or dropped answer and a 204 with the digest sent SHALL dispatch nothing. The event SHALL NOT bubble nor be cancelable.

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

#### Scenario: Held update

- **WHEN** a listener of `templstack:beforeshard` held the update
- **THEN** `templstack:shard` is dispatched once the update was applied, after the hold ended

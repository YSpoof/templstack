## ADDED Requirements

### Requirement: Event after a shard update

The runtime SHALL dispatch `templstack:shard` on the page's `document` after a shard's markup was replaced by an answer (a deferred shard's first load, every render again), once the update is complete, also in a view transition. The detail SHALL be `{ name, instance, elements }`: elements are the shard's top-level elements on the page, in document order. A superseded answer SHALL dispatch nothing. The event SHALL NOT bubble nor be cancelable.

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

### Requirement: Event on a failed request

The runtime SHALL dispatch `templstack:error` on the page's `document` when a request of a procedure, stream, shard or form failed, after its `Failed()` was set and its pending state and policy turn ended. The detail SHALL be `{ kind, name, status, reason }`: kind `procedure`, `stream`, `shard` or `form`; status the HTTP status once headers arrived, else 0; reason the text `Failed()` shows. It SHALL NOT bubble nor be cancelable.

#### Scenario: Procedure answered 500

- **WHEN** a call of procedure `posts.remove` is answered with status 500
- **THEN** one `templstack:error` with detail `{ kind: "procedure", name: "posts.remove", status: 500, reason: "status 500" }` reaches a listener on `document`

#### Scenario: Retry from the listener

- **WHEN** a listener of `templstack:error` for a `drop` procedure calls it again
- **THEN** `Pending()` is false inside the listener and the new call is sent

#### Scenario: No answer

- **WHEN** a shard request fails without an answer, or a form submission is refused in the browser as too large
- **THEN** the event's status is 0 and its reason is `network` or `too large`

### Requirement: No error event without a failure

The runtime SHALL NOT dispatch `templstack:error` for a form's 422 answer with field errors, a call that was dropped (superseded, replaced by its policy, redirected, its owner released), a superseded shard answer, a form of a page already replaced in place, a request that never settles because the page reloads for another build, or an error of a stream's own function.

#### Scenario: Form errors

- **WHEN** a form submission is answered 422 with field errors
- **THEN** no `templstack:error` is dispatched

#### Scenario: Call replaced by its policy

- **WHEN** a call of a `latest` procedure is replaced by a newer call and its answer fails afterwards
- **THEN** no event is dispatched for it

#### Scenario: Form of a released page

- **WHEN** a form submission fails after its page was replaced in place
- **THEN** no `templstack:error` is dispatched on the document

#### Scenario: Stream function throws

- **WHEN** the function passed to a stream's `Each` throws
- **THEN** no `templstack:error` is dispatched

### Requirement: Page-wide busy mark

The runtime SHALL set `data-templstack-busy` on the `html` element once procedure calls, streams, shard requests or form submissions have been under way without a break for 200 ms, and SHALL remove it when none is (success, failure, abort, drop, page release). A shard's poll, a deferred or lazy shard's first load and a navigation in place SHALL NOT count; a redirect hands over to the navigation's mark. A left page SHALL NOT leave a count behind.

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

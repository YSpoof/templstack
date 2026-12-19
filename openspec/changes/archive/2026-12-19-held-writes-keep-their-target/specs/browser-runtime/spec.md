## MODIFIED Requirements

### Requirement: Debounced and throttled handlers
A handler with `debounce:N` SHALL run N milliseconds after the last event
that passed its filters, with that event's snapshot. A handler with
`throttle:N` SHALL run at the first event, then at most once per N
milliseconds, with one more run at the end of a window in which events
fired, with the latest snapshot. A pending run SHALL be dropped when the
element's part of the page is released, except a debounced run whose
element an update keeps with a handler of the same event, function and
captures: that handler SHALL take the run over and make it when the wait
ends, with the snapshot of the last event. Captures SHALL be equal when each
is the same signal, or, for anything else, the same value as the render
wrote it; a handler that captures the same signal rendered with another
value takes the run over. A debounced run no such handler takes over in that
task SHALL be dropped. A throttled handler's pending run SHALL always be
dropped by the release.

#### Scenario: Debounce
- **WHEN** a `debounce:300` input handler gets events at 0, 100 and 200 ms
- **THEN** it runs once, at 500 ms, with the value of the last event

#### Scenario: Throttle
- **WHEN** a `throttle:1000` handler gets events at 0, 100 and 900 ms
- **THEN** it runs at 0 ms and at 1000 ms, the second time with the snapshot of 900 ms

#### Scenario: Debounced run waiting at an update
- **WHEN** a debounced handler's shard is rendered again 100 ms into its wait and the new content keeps the element with the same handler and captures
- **THEN** the handler runs once, when the wait ends, with the typed value, and not again (`browser` `model.handover.test.mjs`)

#### Scenario: Released while pending
- **WHEN** a debounced handler's shard is rendered again before its delay ends and the new content no longer has the element
- **THEN** the handler does not run (`browser` `model.handover.test.mjs`)

#### Scenario: Throttle released while pending
- **WHEN** a throttled handler's part of the page is released while its trailing run waits
- **THEN** the trailing run does not happen (`browser` `runtime.options.test.mjs`)

#### Scenario: An unkeyed row removed inside the wait
- **WHEN** the rows of an unkeyed list have a debounced handler capturing their id, row A has a pending run, and the update removes row A, so the morph gives its element to row B
- **THEN** row B's handler does not run A's run, and nothing runs (`browser` `model.handoverRun.test.mjs`)

#### Scenario: Unkeyed rows reordered inside the wait
- **WHEN** the update reorders unkeyed rows A and B while A has a pending run
- **THEN** no handler runs another row's run, and nothing runs (`browser` `model.handoverRun.test.mjs`)

#### Scenario: Keyed rows reordered inside the wait
- **WHEN** the update reorders keyed rows A and B while A has a pending run
- **THEN** A's handler runs its run once, when the wait ends (`browser` `model.handoverRun.test.mjs`)

#### Scenario: A handler that captures another record
- **WHEN** a field's debounced handler captured record A, and the update keeps the field with a handler that captures record B
- **THEN** the run is dropped (`browser` `model.handoverRun.test.mjs`)

#### Scenario: The same signal rendered with another value
- **WHEN** the update keeps the element with a handler that captures the same signal, rendered with another value
- **THEN** the handler takes the run over and runs it once, when the wait ends (`browser` `model.handoverRun.test.mjs`)

### Requirement: Pending field writes on release
A write that `lazy` or `debounce:N` holds back SHALL belong to the field,
not to its binding, and SHALL pass only to a binding of the same target: the
same signal and, for a row or struct field, the same key and field. When the
field's part of the page is released and bound again by an update (a shard or
block rendered again) and the update keeps the field's element bound to the
same target, the field's new binding SHALL take the write over with the rest
of its wait: the field keeps its focus, caret and typed text, the signal keeps
its value until the wait ends (a lazy field: until `change`), and the effects
of the new content SHALL see the value, once, as a change. An update that
removes the field, binds it no more, or binds it to another target (an
unkeyed list pairs its rows by position, so a row's kept field may now be
another row's; a field may be bound to another record's signal) SHALL make the
write into its own target once the update is bound, not during the release,
and the field SHALL show its new target's value, never the old text. The text
of a keyed row that is gone SHALL be dropped, without a development-mode
console error. Changes made by several updates inside one wait SHALL still
give one write.

#### Scenario: Shard rendered again while a write is pending
- **WHEN** a lazy field in a shard holds typed text and the shard is rendered again, keeping the field
- **THEN** the field shows the typed text, the signal still holds the old value, and `change` writes the typed text (`browser` `runtime.modeloptions.test.mjs`)

#### Scenario: Update inside a debounce
- **WHEN** a field bound with `debounce:400`, whose signal an effect saves, gets typed text, its shard is rendered again 100 ms later keeping the field, and 300 ms pass
- **THEN** the field is the same element with the typed text and its focus and caret, the effect is not called before the wait ends, and is called once with the typed text when it ends (`browser` `model.handover.test.mjs`)

#### Scenario: Block rendered again inside a debounce
- **WHEN** a debounced field is inside a block the browser renders again inside the wait
- **THEN** the block's new effect is called once with the typed text when the wait ends (`browser` `model.handoverBlock.test.mjs`)

#### Scenario: Two updates inside one debounce
- **WHEN** a shard is rendered again twice inside one debounce wait
- **THEN** the effect is called once, at the end of the original wait (`browser` `model.handover.test.mjs`)

#### Scenario: An update between two keys
- **WHEN** the visitor types, the shard is rendered again, and the visitor types again inside the new wait
- **THEN** the effect is called once with the final text when the wait since the last key ends (`browser` `model.handover.test.mjs`)

#### Scenario: A page signal bound inside the shard
- **WHEN** the debounced field is bound to a signal of the page and an effect inside or outside the shard reads it
- **THEN** the effect is called once with the typed text (`browser` `model.handover.test.mjs`)

#### Scenario: Update that removes the field
- **WHEN** a debounced field's shard is rendered again without the field, 100 ms into its wait
- **THEN** the signal is written with the typed text once the update is bound, the new content's effect is called with it, once, and the wait's end writes nothing more (`browser` `model.handover.test.mjs`)

#### Scenario: Field gone
- **WHEN** a debounced field's part of the page is released after the field was removed from the page
- **THEN** the signal is not written during the release and holds the typed text after it (`browser` `runtime.modeloptions.test.mjs`)

#### Scenario: An unkeyed row removed inside a debounce
- **WHEN** a debounced field of row A in an unkeyed list holds typed text, and the update removes row A, so the morph gives its field to row B
- **THEN** the field shows row B's value, B's signal is not written, the text is written to A's own signal, and the wait's end writes nothing more (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: Unkeyed rows reordered inside a debounce
- **WHEN** an update reorders unkeyed rows A and B while A's debounced field holds typed text
- **THEN** each field shows its row's value, A's text is written to A's own signal, whose effect is called once, and no row shows another row's text (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: Keyed rows reordered inside a debounce
- **WHEN** an update reorders keyed rows A and B while A's debounced field holds typed text
- **THEN** the field moves with its row and keeps the typed text, the effect is not called before the wait ends, and is called once with the text when it ends (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: A field bound to another record
- **WHEN** a debounced field bound to record A's signal holds typed text, and the update binds the same element to record B's signal
- **THEN** the field shows B's value, A's signal is written with the text once the update is bound, B's signal is not written, and the wait's end writes nothing more (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: A keyed row that is gone
- **WHEN** a debounced field bound to a key of a list holds typed text, and the update removes that key's row, so the morph gives the field to another key's binding
- **THEN** the field shows the other row's value, the text is dropped, the list keeps the rows the update gave, and the console shows no error in development (`browser` `model.handoverTarget.test.mjs`)

### Requirement: Calls of leave handlers survive the release
A procedure call made by a leave handler SHALL NOT be aborted when its page
is released. It SHALL be sent with `keepalive` when its request body fits
64 KiB less the bytes of the runtime's other `keepalive` requests under way
(the page's lasting calls, the live connection's detach and the abort of
direct uploads), and as an ordinary call otherwise; this SHALL be decided
before it is sent, and a call SHALL never be sent a second time because of
it: a `keepalive` request that fails may have reached the server. A call
that fails while its page is still the current one (during the leave's wait,
or when the navigation was cancelled or held) SHALL be reported as any
failed call (`Failed()`, `templstack:error`). Once the page is released, the
call's answer or failure SHALL be ignored (no events, no `templstack:error`,
no console line) and the handler SHALL stop there without a report; a call
not sent yet SHALL NOT be sent.

#### Scenario: Call answered after the swap
- **WHEN** a leave handler's call answers 5 seconds after the click and the destination was shown after 2
- **THEN** the request is not aborted, the server completes it, and nothing of the old page reacts to the answer

#### Scenario: Keepalive budget used up
- **WHEN** two leave handlers of a page each call with a body of 40 KiB
- **THEN** the first is sent with `keepalive` and the second without, each once (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: Budget shared with a detach
- **WHEN** a leave handler's call has a body that fits 64 KiB alone but not beside the live connection's detach request under way
- **THEN** the call is sent without `keepalive` (`browser` `keepalive.budget.test.mjs`)

#### Scenario: Body over the budget
- **WHEN** a leave handler's call has a body of 70 KiB
- **THEN** it is sent once, without `keepalive` (`browser` `navigate.leaveKeepalive.test.mjs`, `navigate.leave.more.test.mjs`)

#### Scenario: A keepalive call without an answer
- **WHEN** a leave call sent with `keepalive` fails without an answer while its page is still the current one
- **THEN** it is not sent again, its failure is reported `network`, and `Failed()` reads `network` (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: A keepalive call without an answer after the release
- **WHEN** a leave call sent with `keepalive` fails without an answer after its page was released
- **THEN** it is not sent again, and no `templstack:error`, console line or `Failed()` text results (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: An ordinary call without an answer
- **WHEN** a click handler's call (not a lasting one) fails without an answer
- **THEN** it is sent once, without `keepalive`, and fails `network` (`browser` `navigate.leaveKeepalive.test.mjs`)

### Requirement: Ends of an attached attempt
`["end", ID]` SHALL end an attached attempt as `["end"]` does, `["fail", ID]`
as `["fail"]`, the connection's `["shutdown"]` as a direct stream's
shutdown, and a lost connection as a cut stream (`stream failed`). The
release of the handler SHALL send one detach per task for all its released
streams, with `keepalive` when the request fits the runtime's keepalive
budget (the same budget as a leave call's), and without it otherwise.

#### Scenario: Release
- **WHEN** the handlers of two attached streams are released in one task
- **THEN** one detach request names both IDs, sent with `keepalive` (`browser` `stream.attach.test.mjs`)

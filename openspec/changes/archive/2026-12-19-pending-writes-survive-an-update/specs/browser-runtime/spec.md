## MODIFIED Requirements

### Requirement: Debounced and throttled handlers
A handler with `debounce:N` SHALL run N milliseconds after the last event
that passed its filters, with that event's snapshot. A handler with
`throttle:N` SHALL run at the first event, then at most once per N
milliseconds, with one more run at the end of a window in which events
fired, with the latest snapshot. A pending run SHALL be dropped when the
element's part of the page is released, except a debounced run whose
element an update keeps with a handler of the same event and function: that
handler SHALL take the run over and make it when the wait ends, with the
snapshot of the last event. A throttled handler's pending run SHALL always
be dropped by the release.

#### Scenario: Debounce
- **WHEN** a `debounce:300` input handler gets events at 0, 100 and 200 ms
- **THEN** it runs once, at 500 ms, with the value of the last event

#### Scenario: Throttle
- **WHEN** a `throttle:1000` handler gets events at 0, 100 and 900 ms
- **THEN** it runs at 0 ms and at 1000 ms, the second time with the snapshot of 900 ms

#### Scenario: Debounced run waiting at an update
- **WHEN** a debounced handler's shard is rendered again 100 ms into its wait and the new content keeps the element with the same handler
- **THEN** the handler runs once, when the wait ends, with the typed value, and not again (`browser` `model.handover.test.mjs`)

#### Scenario: Released while pending
- **WHEN** a debounced handler's shard is rendered again before its delay ends and the new content no longer has the element
- **THEN** the handler does not run (`browser` `model.handover.test.mjs`)

#### Scenario: Throttle released while pending
- **WHEN** a throttled handler's part of the page is released while its trailing run waits
- **THEN** the trailing run does not happen (`browser` `runtime.options.test.mjs`)

### Requirement: Pending field writes on release
A write that `lazy` or `debounce:N` holds back SHALL belong to the field,
not to its binding. When the field's part of the page is released and
bound again by an update (a shard or block rendered again) and the update
keeps the field's element, the field's new binding SHALL take the write
over with the rest of its wait: the field keeps its focus, caret and typed
text, the signal keeps its value until the wait ends (a lazy field: until
`change`), and the effects of the new content SHALL see the value, once, as
a change. An update that removes the field, or binds it no more, SHALL
make the write once the update is bound, not during the release. Changes
made by several updates inside one wait SHALL still give one write.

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

## ADDED Requirements

### Requirement: A navigation in place writes the focused field
A navigation in place SHALL make the waiting write (`lazy`, `debounce:N`) of
the focused field when it begins, before the page's part leaves, so the
effects of the leaving page see what was typed, also when no `blur`
happens (a `ui.Go` from a timer, back or forward).

#### Scenario: Navigation inside a debounce
- **WHEN** a debounced field has the focus and typed text, and a link to another page of the same layout is followed before the wait ends
- **THEN** the region's effect that saves the field is called once with the typed text before the swap, and not again (`browser` `model.handoverNavigate.test.mjs`)

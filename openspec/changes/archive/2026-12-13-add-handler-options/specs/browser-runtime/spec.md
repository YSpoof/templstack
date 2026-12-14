# Spec Delta

## ADDED Requirements

### Requirement: Handler options at dispatch
When an event fires, the runtime SHALL first apply the filters of the
handler's options (`self`: the target is the element; `outside`; `keys`); an
event that fails one SHALL have no other effect. Then `prevent` SHALL call
`preventDefault` and `stop` SHALL call `stopPropagation`, also for a
debounced or throttled handler; `once` SHALL remove the listener; and the
event's snapshot SHALL be taken. `capture` and `passive` SHALL be options of
the listener.

#### Scenario: Prevent only for the filtered key
- **WHEN** an input has a `keydown` handler with `keys:enter` and `prevent`, and the visitor types `a` then Enter
- **THEN** the default action of `a` happens, that of Enter is prevented, and the handler runs once

#### Scenario: Once
- **WHEN** a click handler with `once` is clicked twice
- **THEN** it runs once and the element has no listener left

#### Scenario: Self
- **WHEN** a click handler with `self` is on a backdrop and the visitor clicks a child of the backdrop
- **THEN** the handler does not run

### Requirement: Debounced and throttled handlers
A handler with `debounce:N` SHALL run N milliseconds after the last event
that passed its filters, with that event's snapshot. A handler with
`throttle:N` SHALL run at the first event, then at most once per N
milliseconds, with one more run at the end of a window in which events
fired, with the latest snapshot. A pending run SHALL be dropped when the
element's part of the page is released.

#### Scenario: Debounce
- **WHEN** a `debounce:300` input handler gets events at 0, 100 and 200 ms
- **THEN** it runs once, at 500 ms, with the value of the last event

#### Scenario: Throttle
- **WHEN** a `throttle:1000` handler gets events at 0, 100 and 900 ms
- **THEN** it runs at 0 ms and at 1000 ms, the second time with the snapshot of 900 ms

#### Scenario: Released while pending
- **WHEN** a debounced handler's shard is rendered again before its delay ends
- **THEN** the handler does not run

### Requirement: Outside handlers
A handler with `outside` SHALL listen on the element's document in the
capture phase and run for an event whose target is neither the element nor
inside it, while the element is in the document and shown.

#### Scenario: Click elsewhere
- **WHEN** a menu has a click handler with `outside` and the visitor clicks the page outside the menu
- **THEN** the handler runs; a click inside the menu does not run it

#### Scenario: Hidden menu
- **WHEN** the menu is hidden and the visitor clicks elsewhere
- **THEN** the handler does not run

### Requirement: Option forms are strict
The runtime SHALL accept a handler marker's event field `EVENT/OPTIONS` and
a model marker's options part only in the canonical form the server writes,
pinned for both sides by `browser/testdata/markers.json`. A marker with an
unknown, repeated, out-of-order or malformed option, or a refused
combination, SHALL bind nothing and be reported in the console with its
reference.

#### Scenario: Unknown option
- **WHEN** a marker with the page's token has the event field `click/prevent,later`
- **THEN** no listener is added and the console names the reference

#### Scenario: Marker without options
- **WHEN** a handler has no options
- **THEN** its marker is byte-identical to the marker written before this change

### Requirement: Pending field writes
A two-way binding with `lazy` SHALL write the signal on `change` only; one
with `debounce:N` SHALL write it N milliseconds after the last `input` and
at once on `change`. A pending write SHALL be made before a handler of the
same element runs, before any handler while the field has the focus, and
before the form's `submit` reaches any handler. On a
checkbox, radio button or select, such a binding SHALL be skipped and
reported.

#### Scenario: Enter reads the typed text
- **WHEN** a field is bound with `debounce:300` and has a `keydown` handler that reads the signal, and the visitor types `ab` and presses Enter at once
- **THEN** the handler reads `ab`

#### Scenario: Submit flushes
- **WHEN** a lazy field's form is submitted before the field fires `change`
- **THEN** a submit handler of the form reads the typed text

### Requirement: Pending field writes on release
When the element's part of the page is released, a pending write SHALL be
made if the element is still in the page, and dropped otherwise.

#### Scenario: Shard rendered again while a write is pending
- **WHEN** a lazy field in a shard holds typed text and the shard is rendered again, keeping the field
- **THEN** the field and its signal keep the typed text

#### Scenario: Field gone
- **WHEN** a debounced field's part of the page is released after the field was removed
- **THEN** the signal keeps its value

## MODIFIED Requirements

### Requirement: Pending field writes
A two-way binding with `lazy` SHALL write the signal on `change` only; one
with `debounce:N` SHALL write it N milliseconds after the last `input` and
at once on `change`. A pending write SHALL be made before a handler of the
same element runs, before any handler while the field has the focus, and
before the form's `submit` reaches any handler. Each
listener of an event SHALL be a turn of its own: on one `change` the binding
writes its signal and the page updates, then a handler on the same element
runs and the page updates again. On a
checkbox, radio button or select, such a binding SHALL be skipped and
reported.

#### Scenario: Enter reads the typed text
- **WHEN** a field is bound with `debounce:300` and has a `keydown` handler that reads the signal, and the visitor types `ab` and presses Enter at once
- **THEN** the handler reads `ab`

#### Scenario: Submit flushes
- **WHEN** a lazy field's form is submitted before the field fires `change`
- **THEN** a submit handler of the form reads the typed text


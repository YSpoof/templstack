# Spec Delta

## ADDED Requirements

### Requirement: Debounced and lazy fields
`{ Bind(q, Debounce(d))... }` SHALL write what the visitor types to `q` once
the visitor has stopped typing for `d`, and `{ Bind(q, Lazy)... }` when the
field reports a change (on leaving it or pressing Enter). Meanwhile the
field SHALL show what is typed, and a change of `q` made elsewhere SHALL
still be shown in the field.

#### Scenario: Search box
- **WHEN** a search input is bound with `Debounce(300*time.Millisecond)`, `@Text(q.Get())` is on the page, and the visitor types `abc` quickly
- **THEN** the text shows `abc` 300 ms after the last key and was not updated in between

#### Scenario: Lazy field
- **WHEN** a text input is bound with `Lazy` and the visitor types `x` and leaves the field
- **THEN** the signal holds `x` only after the field lost focus

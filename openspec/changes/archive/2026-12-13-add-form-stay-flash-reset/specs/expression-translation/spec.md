# Spec Delta

## ADDED Requirements

### Requirement: Resetting a form in a handler
`f.Reset()` SHALL translate, as a statement of a handler only, to clearing
the form's errors and `Failed()` on the page. Anywhere else in a reactive
expression it SHALL be rejected with a message that `Reset` belongs in a
handler.

#### Scenario: Reset in a handler
- **WHEN** a template writes a click handler whose body is `add.Reset()`
- **THEN** the click clears the form's errors and `Failed()`

#### Scenario: Reset in an expression
- **WHEN** a reactive expression that is no handler calls `add.Reset()`
- **THEN** generation fails with a message that `Reset` belongs in a handler

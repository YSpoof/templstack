# Spec Delta

## ADDED Requirements

### Requirement: Ref methods in handlers and effect functions
A call of a method of an `ElementRef` SHALL be translated in a handler or an
effect function, to the method of the decoded ref, with the ref a capture
of type `r`; anywhere else, and any other use of a ref, SHALL be refused.

#### Scenario: Focus in a handler
- **WHEN** a handler is `func() { field.Focus() }`
- **THEN** its JavaScript calls `field.focus()` and its capture type is `r`

#### Scenario: Ref in a reactive value
- **WHEN** a reactive text reads a ref
- **THEN** generation fails

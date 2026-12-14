# Spec Delta

## ADDED Requirements

### Requirement: Procedure calls in handlers
A function literal that is the whole reactive expression SHALL be allowed to
call `Call` on a procedure, in a statement of its own body or inside an
expression there. A procedure SHALL be accepted as a capture. A procedure
call inside a nested function literal, or outside a handler, SHALL be
rejected. The rules for unspecified evaluation order SHALL treat a procedure
call like a call of a function value.

#### Scenario: Call in a handler
- **WHEN** `func() { count.Set(double.Call(count.Get())) }` is translated
- **THEN** the translation is accepted and waits for the result before setting the signal

#### Scenario: Call in a reactive value
- **WHEN** `$(double.Call(n.Get()))` is used as a reactive value
- **THEN** the expression is rejected

#### Scenario: Division next to a call
- **WHEN** a handler computes `10/d + double.Call(d)`
- **THEN** the expression is rejected

## MODIFIED Requirements

### Requirement: Pending and failure state in expressions
`Pending()` on a procedure or a shard SHALL be accepted in any reactive
expression and give a `bool`; `Failed()` SHALL be accepted likewise and give a
`string`. Neither SHALL count as a procedure call. On the server they SHALL
give `false` and the empty string.

#### Scenario: Reactive attribute reads pending
- **WHEN** `Attr("disabled", save.Pending())` is generated
- **THEN** the expression is accepted and the server writes no `disabled` attribute

#### Scenario: Reactive text reads failure
- **WHEN** `@Text(save.Failed())` is rendered on the server
- **THEN** it writes the empty string

#### Scenario: Shard state in a reactive attribute
- **WHEN** `Attr("disabled", results.Pending())` is generated with `results` a `ui.Shard1`
- **THEN** the expression is accepted and the server writes no `disabled` attribute

#### Scenario: Shard state read in a handler
- **WHEN** a handler reads `results.Failed()` and calls no procedure
- **THEN** the handler is not asynchronous

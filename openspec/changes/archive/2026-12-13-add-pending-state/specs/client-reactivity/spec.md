## MODIFIED Requirements

### Requirement: Derived values and procedure state count as state
Every check of the generator that depends on whether an expression reads
state SHALL treat a read of a derived value, or of the `Pending` or `Failed`
of a procedure or a shard, like a read of a signal: the warnings for a plain
`if`, `for`, `class` or `style` that reads state, and the failures for an
expression that cannot be translated.

#### Scenario: Plain if over a derived value
- **WHEN** a template writes `if total.Get() > 10 { ... }` with `total` a derived value
- **THEN** generation warns, as for a signal, that the condition is rendered once

#### Scenario: Untranslatable expression over procedure state
- **WHEN** a template writes `{ strings.ToUpper(save.Failed()) }`
- **THEN** generation fails at the call, as it would for a signal

#### Scenario: Plain if over shard state
- **WHEN** a page writes `if results.Pending() { ... }`
- **THEN** generation warns, as for a signal, that the condition is rendered once

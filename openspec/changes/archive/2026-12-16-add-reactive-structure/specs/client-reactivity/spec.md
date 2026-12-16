## MODIFIED Requirements

### Requirement: Derived values and procedure state count as state
Every check of the generator that depends on whether an expression reads
state SHALL treat a read of a derived value, or of the `Pending` or `Failed`
of a procedure or a shard, like a read of a signal: a plain `if`, `for` or
`switch` that reads state becomes a block the browser renders again, the
warnings for `class` or `style` that read state, and the failures for an
expression that cannot be translated.

#### Scenario: Plain if over a derived value
- **WHEN** a template writes `if total.Get() > 10 { ... }` with `total` a derived value
- **THEN** the condition is a block, as for a signal, and follows `total` in the browser

#### Scenario: Untranslatable expression over procedure state
- **WHEN** a template writes `{ strings.ToUpper(save.Failed()) }`
- **THEN** generation fails at the call, as it would for a signal

#### Scenario: Plain if over shard state
- **WHEN** a page writes `if results.Pending() { ... }`
- **THEN** the condition is a block, as for a signal

### Requirement: State reached through any expression
State reached through any expression SHALL count as reading state for every
check of the generator: a method that returns a signal, and an element of a
slice of signals, as much as a plain variable.

#### Scenario: Signal from a method
- **WHEN** a template writes `if cart.Total().Get() > 10 { ... }` with `Total` a method that returns a signal
- **THEN** the condition reads state, as for a plain signal, and is a block when its header and body translate

#### Scenario: Element of a slice of signals
- **WHEN** a template writes `{ rows[i].Get() }` with `rows` a slice of signals
- **THEN** the expression is reactive and is translated or rejected like any reactive text

## MODIFIED Requirements

### Requirement: Translating TargetData
`e.TargetData(selector, name)` SHALL translate to the event view's
`targetData` with both constants. A selector that is not a constant string
that is not empty, a name that is not a constant of lower-case letters,
digits and hyphens, or one starting with `ts-` or `templstack-` SHALL be
refused.

#### Scenario: Row key of a delegated click
- **WHEN** `func(e Event) { picked.Set(e.TargetData("li", "key")) }` is translated
- **THEN** the output calls `e.targetData("li", "key")`

#### Scenario: Name in upper case
- **WHEN** a handler calls `e.TargetData("li", "Key")`
- **THEN** generation fails, saying the name is lower-case letters, digits and hyphens

#### Scenario: A framework marker
- **WHEN** a handler calls `e.TargetData("input", "ts-ref")`
- **THEN** generation fails, saying the name may not start with ts- or templstack-

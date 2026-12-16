## ADDED Requirements

### Requirement: A binding beside Field is written once
`templstack generate` SHALL refuse `Field` on an `<input>` whose binding
(`Bind`, `BindAt`, `BindField`, `BindGroup`), or reactive `value` or
`checked`, is written inside a condition. What a binding writes SHALL be
decided by its type where the generator knows it: a bool binding writes
`checked`, so on a text input `Field` still writes `value`.

#### Scenario: Conditional binding
- **WHEN** a template writes `<input { f.Field("Name")... } if edit { { Bind(name)... } }/>`
- **THEN** generation fails: the binding is written inside a condition

#### Scenario: Bool binding on a text input
- **WHEN** a template writes `<input { f.Field("Name")... } { Bind(on)... }/>` with `on` a `Signal[bool]`
- **THEN** `Field` writes the text sent as `value` after a failed submission

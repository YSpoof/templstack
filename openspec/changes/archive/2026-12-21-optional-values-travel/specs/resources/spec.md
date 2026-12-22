## ADDED Requirements

### Requirement: Optional values in a resource
A resource SHALL take optional values (`*bool`, `*int`, `*float64`, `*string`) as
arguments and hold them in its result, in a struct field or a slice element, as
`null` for nil and the scalar's form otherwise, with the descriptor of the type
in each entry of its answer. Pointer identity SHALL NOT travel: two fields never
share a pointer in the browser.

#### Scenario: A result with optional fields
- **WHEN** a resource whose result is a struct of a title and a `*bool`, `*int`, `*float64` and `*string` is read for `0` and for `2`
- **THEN** the entries are `["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"none","News":null,"Count":null,"Rate":null,"Note":null}]` and `[...,{"Title":"some","News":true,"Count":"2","Rate":"1.5","Note":""}]` (`ui` `TestCallOptionalValues`)

#### Scenario: Nil as an argument in a view
- **WHEN** an expression reads `picks.Get(ctx, nil, 1)` of a resource whose first argument is a `*bool`
- **THEN** it passes `null` (`internal/transpile` `TestResourceSources`: `resourceNil`)

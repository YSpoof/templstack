## MODIFIED Requirements

### Requirement: Captures are limited to transferable types
A capture SHALL have one of the types `bool`, `int`, `float64` or `string`, a
struct or slice type accepted as a value type by the reactive expression
vocabulary, `rx.Signal[T]` or `rx.Computed[T]` of a value type, a procedure
`ui.Proc0` to `ui.Proc3`, a shard `ui.Shard0` to `ui.Shard3`, or a named type
of the value types. A capture of any other type, including a function, SHALL
be rejected. A constant SHALL NOT be a capture.

#### Scenario: Function capture rejected
- **WHEN** an expression calls a function variable declared outside the expression
- **THEN** the expression is rejected and the message names the variable

#### Scenario: Constant not captured
- **WHEN** `n + limit` is translated with `limit` a constant declared outside
- **THEN** the capture list holds only `n`

#### Scenario: Struct capture
- **WHEN** an expression reads `profile.Name` with `profile` a struct declared outside
- **THEN** the capture list holds `profile`

#### Scenario: Shard capture
- **WHEN** a handler calls `results.Refresh()` with `results` a `ui.Shard1[rx.Signal[string]]` of the package
- **THEN** the capture list holds `results`

## ADDED Requirements

### Requirement: Shard refresh translation
`x.Refresh()` on a shard capture SHALL translate to a call of the capture's
`refresh` method, not awaited, and SHALL count as a call with effects in the
evaluation-order rules. The server SHALL write a shard capture's payload as
the shard's name.

#### Scenario: Translated call
- **WHEN** `func() { results.Refresh() }` is translated
- **THEN** the output calls `results.refresh()` in a function that is not `async`

#### Scenario: Payload
- **WHEN** a page renders a handler that captures the shard `hello.results`
- **THEN** the capture's payload entry is the string `hello.results`

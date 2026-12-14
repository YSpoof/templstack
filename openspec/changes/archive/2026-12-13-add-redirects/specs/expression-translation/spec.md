## ADDED Requirements

### Requirement: Navigation calls are translated
In a handler or effect function, `ui.Go(x)` SHALL translate to a call of the
helper module's `go` with `x` and the value `false`, `ui.Replace(x)` to the
same call with `true`, and `ui.Back()` to a call of its `back`. A constant
argument that is an absolute URL SHALL add a third argument `true`, which
lets the browser load it; without it the browser accepts paths only. They SHALL
need no capture, SHALL NOT make the function asynchronous, and the output
SHALL stay self-contained.

#### Scenario: Go
- **WHEN** `func() { ui.Go("/posts/" + id.Get()) }` is translated
- **THEN** the output calls `$.go` with the concatenated path and `false`

#### Scenario: Replace
- **WHEN** `func() { ui.Replace("/a") }` is translated
- **THEN** the output calls `$.go("/a", true)` in the same form

#### Scenario: Constant external URL
- **WHEN** `func() { ui.Go("https://pay.example/checkout") }` is translated
- **THEN** the output calls `$.go("https://pay.example/checkout", false, true)`

#### Scenario: Back
- **WHEN** `func() { ui.Back() }` is translated
- **THEN** the output calls `$.back()`

#### Scenario: Pinned output
- **WHEN** the same source is translated twice
- **THEN** both outputs equal the golden file byte for byte

### Requirement: Navigation calls are rejected where they cannot run
The same calls anywhere but a handler or effect function SHALL be rejected
with the message "navigating outside a handler", and a call with a constant
argument that the destination rule refuses SHALL be rejected with a message
that names the argument.

#### Scenario: Outside a handler
- **WHEN** `ui.Go("/a")` is translated as a reactive value
- **THEN** the translation is rejected with "navigating outside a handler" and its position

#### Scenario: Refused constant
- **WHEN** `func() { ui.Go("//evil.example") }` is translated
- **THEN** the translation is rejected and the message names `//evil.example`

## ADDED Requirements

### Requirement: Handlers of a framework value
The function of `on.Flash` or `on.Failure`, of type `func(on.FlashMessage)` or
`func(on.RequestFailure)`, SHALL be translated with its one parameter, an
object with the struct's field names, `Status` a 64-bit integer; field reads
SHALL give the same results in Go and in the browser. The parameter may be
unnamed.

#### Scenario: Status as an int
- **WHEN** `func(f on.RequestFailure) { code.Set(f.Status / 100) }` gets `Status` 503
- **THEN** `code` holds 5 in Go and in the browser

#### Scenario: Unnamed parameter
- **WHEN** `func(on.RequestFailure) { n.Set(n.Get() + 1) }` is translated
- **THEN** the output is valid JavaScript and `n` grows by one per call

#### Scenario: Struct built from the value
- **WHEN** `func(f on.FlashMessage) { toasts.Set(Append(toasts.Get(), toast{Kind: f.Kind, Text: f.Text})) }` gets `{ Kind: "info", Text: "Saved" }`
- **THEN** `toasts` ends with that toast, in Go and in the browser alike

### Requirement: Framework value handlers are handlers
The function of `on.Flash` or `on.Failure` SHALL count as a handler for
`Reset` and `Cancel` of a form, which are translated there. The signature
alone SHALL NOT decide: an `Effect` function of the same struct type SHALL
still refuse them. `Dispatch` in such a handler SHALL be rejected with
"rx.Dispatch needs the event of an element; on.Flash and on.Failure have
none".

#### Scenario: Reset in a failure handler
- **WHEN** a template writes `on.Failure(func(f on.RequestFailure) { signUp.Reset() })`
- **THEN** generation succeeds

#### Scenario: Reset in an Effect of the same type
- **WHEN** an `Effect` function of type `func(on.FlashMessage)` calls `signUp.Reset()`
- **THEN** generation fails with a message that `Reset` belongs in a handler

#### Scenario: Dispatch in a failure handler
- **WHEN** a template writes `on.Failure(func(f on.RequestFailure) { Dispatch("app:down") })`
- **THEN** generation fails at `Dispatch` with "rx.Dispatch needs the event of an element; on.Flash and on.Failure have none"

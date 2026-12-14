## ADDED Requirements

### Requirement: Optimistic value translation
`x.SetOptimistic(v)` SHALL translate to a call of the signal's `optimistic`
method with the value and the run, not awaited. A root literal that uses it
SHALL declare the run as one more parameter, `run$`, a name no Go
identifier can take: after its own parameters, and after the event slot
when it is a handler without parameters. The output of a literal that does
not use it SHALL be unchanged.

#### Scenario: Translated call
- **WHEN** `func() { done.SetOptimistic(true) }` is translated
- **THEN** the output is `(done) => (e$, run$) => { done.optimistic(true, run$); }`, not `async` because of it

#### Scenario: Handler with an event
- **WHEN** `func(e Event) { title.SetOptimistic(e.Value()) }` is translated
- **THEN** the run follows the event: `(e, run$)`

#### Scenario: Effect function
- **WHEN** an `Effect` function `func(q string) { query.SetOptimistic(q) }` is translated
- **THEN** the run follows the value: `(q, run$)`

#### Scenario: Handler without it
- **WHEN** an existing handler that does not call `SetOptimistic` is translated
- **THEN** its output is byte-identical to the output before this change

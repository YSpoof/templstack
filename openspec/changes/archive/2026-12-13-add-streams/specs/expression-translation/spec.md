## ADDED Requirements

### Requirement: Translating Each
`s.Each(args..., func(v V) { ... })` SHALL be translated, where a procedure
`Call` may stand, to an awaited call of the stream's `each` with the
arguments and the function. Its last argument SHALL be a function literal,
which is a nested literal: it may not call a procedure or a stream. `Pending`
and `Failed` of a stream SHALL be translated as those of a procedure.

#### Scenario: Each in a handler
- **WHEN** the handler `func() { feed.Each(q.Get(), func(r string) { rows.Set(r) }); done.Set(true) }` is translated
- **THEN** the result is `(feed, q, rows, done) => async () => { (await feed.each(q.get(), (r) => { rows.set(r); })); done.set(true); }`

#### Scenario: Function value as last argument
- **WHEN** a handler calls `feed.Each(q.Get(), show)` with `show` a variable
- **THEN** generation fails with a message that the last argument must be a function literal

#### Scenario: Each outside a handler
- **WHEN** a reactive value calls `feed.Each`
- **THEN** generation fails with "calling a procedure outside a handler"

#### Scenario: Call in the function of Each
- **WHEN** the function of `Each` calls a procedure
- **THEN** generation fails with "calling a procedure in a nested function literal"

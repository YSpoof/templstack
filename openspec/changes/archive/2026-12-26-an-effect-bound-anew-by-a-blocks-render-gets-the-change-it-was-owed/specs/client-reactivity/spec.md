## MODIFIED Requirements

### Requirement: Effects do not run at start
`@Effect(expr, fn)` SHALL render nothing visible. The function `fn` SHALL NOT
run when the page starts in the browser, because the server rendered the
page from the same state, and SHALL never run on the server. A row of a
block that the block's render in the browser binds anew because its data
changed SHALL keep its `State`, and its effect SHALL start from the value
computed then, except for a change owed to it ("Effects run after a change").

#### Scenario: Page load
- **WHEN** a page with `@Effect(query.Get(), func(q string) { hits.Set(search.Call(q)) })` loads
- **THEN** `fn` has not run on the server or in the browser and no request was sent

#### Scenario: A row's data alone
- **WHEN** an effect of keyed rows watches `p.Base + picks.Get()` and sets a `State` of its row, and only the list changes, giving one row another `Base`
- **THEN** `fn` does not run and the row shows the value its `State` had

### Requirement: Effects run after a change
When the value of an effect's expression changed, the browser SHALL call the
effect's function once with the new value. Several changes made together
SHALL lead to one call with the latest value. A recomputed value equal to
the previous one SHALL NOT cause a call. When a block's render in the browser
binds an effect anew in the same update in which state its expression read, a
pending or failed state included, changed, the browser SHALL call the
effect's function once, with the value computed from the new captures, if
that value differs from the one the function last saw or, before any call,
the one at start; while a call made before the effect was bound anew is
awaited, that call SHALL wait until it ends; a change of the row's data
alone, or of a signal the expression only peeks at, SHALL NOT cause a call.
The effect bound anew SHALL go on with the count of the calls in a row whose
function changed the watched value itself.

The change is still lost, or an effect may go on from a neighbour's value,
where the row's element is replaced rather than kept, where a conditional text
before the effect shifts its place, where rows without a key shift, and where
one component is called twice behind a condition.

#### Scenario: One change
- **WHEN** a handler sets `query` from `""` to `go`
- **THEN** `fn` runs once with `go`

#### Scenario: Changes made together
- **WHEN** one handler sets `query` to `g` and then to `go`
- **THEN** `fn` runs once, with `go`

#### Scenario: Same value again
- **WHEN** the expression is `len(query.Get()) > 2` and `query` changes from `golang` to `gopher`
- **THEN** `fn` does not run

#### Scenario: A row's data and the signal together
- **WHEN** an effect of the keyed rows `a` and `b`, both of `Base` 2, watches `p.Base + picks.Get()` with `picks` 0, and one update gives `a` the `Base` 3 and sets `picks` to 1
- **THEN** `fn` of `a` runs once, with `4` and the new row, and `fn` of `b` runs once, with `3`

#### Scenario: A change the old row's value does not show
- **WHEN** the watched value of a row changes with `picks` only for the row's new data, and one update gives the row that data and sets `picks`
- **THEN** `fn` runs once, with the value computed from the new data

#### Scenario: A change the new row's value does not show
- **WHEN** one update gives row `a` the `Base` 1 and sets `picks` from 0 to 1, so its value stays `2`
- **THEN** `fn` of `a` does not run

#### Scenario: The signal alone
- **WHEN** only `picks` changes from 0 to 1
- **THEN** `fn` of each row runs once, with `3`

#### Scenario: A row removed with the change
- **WHEN** one update removes row `a` and sets `picks`, and the row is added back later with the data it had first
- **THEN** `fn` of `a` runs neither time, and the row added back has a new effect

#### Scenario: A kept row
- **WHEN** one update changes the data of row `a` and sets `picks`
- **THEN** `fn` of row `b`, whose data is unchanged, runs once

#### Scenario: A row's effect that keeps changing its value
- **WHEN** `fn` of a row sets `picks` and changes its row's data on every call
- **THEN** the effect is slowed to one call per second and the console says so

#### Scenario: State read through an object
- **WHEN** a row's watched value reads a state, or a derived state, through an object's `pending()`, and one update changes that state and the row's data
- **THEN** `fn` of each row runs once, with the new value, and a later change of the data alone does not call it

#### Scenario: A value that stays nil
- **WHEN** a row's watched value is nil before and after one update that changes the row's data and a signal the expression reads
- **THEN** `fn` does not run

#### Scenario: A signal only peeked at
- **WHEN** the watched value peeks at a signal, captured by the row or not, and one update changes that signal and the row's data
- **THEN** `fn` does not run

#### Scenario: A call still awaited
- **WHEN** a row is bound anew while `fn` of its effect waits, and `picks` changes with the data or after it
- **THEN** `fn` is not called again until that call ends, then once with the latest value and the latest row, and never twice at the same time

#### Scenario: Two effects in one row
- **WHEN** a row has two effects and one update changes its data and the signal only one of them reads
- **THEN** only that effect's `fn` runs

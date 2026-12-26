## MODIFIED Requirements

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

When a render of a block binds anew a keyed row that keeps its element and
whose key does not repeat, an `Effect` SHALL go on from the effect that the
same call of the template (equal scopes, `block-state-scopes`, and equal
references) made in the row's previous binding, wherever its comment stands,
and SHALL start anew when that binding has none. It goes on so also where the
effect at its comment has unknown scopes, unless one bound before it has taken
that effect over. Where its own scopes are unknown, where several effects of either binding share scopes and references,
or where a row named by its index is among the scopes, it SHALL go on only
from the effect last bound at its kept comment, if that one has the same
references and, where both scopes are known, the same scopes but for the
index. So it does where the previous binding has no effect of its call and the
one at its comment has unknown scopes, and after a binding in which the key
repeated. Scopes are unknown for an effect of a page's view, one bound from the
server's markup that the block's first render in the browser has not named, and
one of a block or component generated before this version, each effect judged
by itself. An effect SHALL hand over at most once, and only to the row's next
binding. A row whose render makes an effect by another call than before SHALL
be bound anew, also when its markup and captures are equal.

The effect bound anew SHALL go on with the count of the calls in a row whose
function changed the watched value itself.

The change is still lost, or an effect may go on from another one's value,
where the row's element is replaced rather than kept or the parser moves its
markup (a `<tr>` without its `<tbody>`); where rows without a key shift; and
where a signal is set and set back in the update that changes the row's data.
By design a branch that the same change opens starts its effect anew, and that
change is not passed to it, so is every row's effect where one keyed list is
written as two loops in an `if` and its `else`. Inside a keyed row the comment
still tells, by its place, for a `for` without keys, for calls the template
does not tell apart (a row whose key repeats in an inner `for`) and for a
server's row no render was paired with. So it does for an inner row that is a
call (`@Item(t)`, its key inside the component) and holds only effects. Pages
generated before this version keep the old behaviour, by place, for all their
effects until `templstack generate` is run again. A component value placed
once (`@v`) that becomes another one of the same
component has the first one's effect go on for it.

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

#### Scenario: A text or an element before the effect
- **WHEN** a text, a reactive text or an element comes or goes before one or two effects of a keyed row, or before the element that holds one, in a row the server or the block rendered
- **THEN** each goes on: a change in the same update calls it once with the new value, an awaited call of it runs to its end with nothing called again, its timer fires and its stream stays open (`browser` `runtime.rowEffectPath.test.mjs`: the cases `A1`, `A3`, `two elements come before two calls`, `B nothing comes or goes`)

#### Scenario: Effects that change order or element
- **WHEN** two effects of a keyed row change order, bare or in their elements, keyed elements included, or one moves into another element
- **THEN** each goes on for itself (the cases `A8`, `an Effect moves into another element`, `B calls in keyed elements change order`)

#### Scenario: One of two reads a stream
- **WHEN** one of two calls of a component in a keyed row reads a stream, a text comes or goes before them or they change order, and their signal changes
- **THEN** the other one is called once, the stream stays open and holds back its own effect alone (`two calls of a component, one reading a stream: … the stream holds back that one alone`)

#### Scenario: A branch gives way to one with the same component
- **WHEN** a branch of a keyed row gives way to another that calls the same component, with a text before one of them or none, also where markup and captures are equal
- **THEN** the first effect stops and the other starts anew, not called for a change made in that update (the cases `A4`, `A5`, `a branch gives way to one with the same markup and captures: its Effect stops, the other's starts anew`)

#### Scenario: A call comes or goes beside another of its component
- **WHEN** a call of a component comes or goes before another call of it
- **THEN** the call that stays goes on for itself, and the new one starts anew (the cases `A6`)

#### Scenario: A call goes as another comes
- **WHEN** one call of a component leaves a keyed row as another of it enters
- **THEN** no effect goes on (the cases `A7`)

#### Scenario: Effects the template does not tell apart
- **WHEN** two effects of a keyed row share path and references, and then an element comes before them, a text does, or one of the two enters or leaves
- **THEN** behind the element each goes on for itself; behind the text none does; when one of the two enters or leaves, the one at the kept comment goes on from that comment's effect (`Effects that share their scopes and references are told apart by the kept comments`)

#### Scenario: Another call's comment
- **WHEN** an effect that shares its path with another takes the comment of an effect of a different call
- **THEN** it takes nothing from that one, which goes on for itself where its call now stands (`an Effect that shares its scopes takes nothing from another call, whose comment it has now`)

#### Scenario: The whole block rendered
- **WHEN** a render of the whole block puts a call before another of its component in a keyed row
- **THEN** the call that stays goes on for itself (`a render of the whole block tells the calls by their scopes too`)

#### Scenario: An effect away for a render
- **WHEN** an effect leaves a keyed row and comes back in a later render, its signal changed as it left or not, its awaited call still under way or not, with paths or without
- **THEN** it starts anew and the old call does not hold it back (`B an Effect that was away for a render starts anew`, `B an Effect whose signal changed as it left starts anew when it comes back`, `B an Effect that left during its awaited call is not held back by it when it comes back`)

#### Scenario: Back with a repeated key
- **WHEN** an effect leaves a keyed row and comes back as its list repeats the row's key
- **THEN** it goes on from nothing (`an Effect that left goes on for none once the row's key repeats`)

#### Scenario: A loop without keys inside a keyed row
- **WHEN** the first of two inner rows, each with a call of a component, is removed, or a text comes before the one inner row
- **THEN** the effect of the one left goes on from the removed one's, and behind the text it starts anew; with keyed inner rows each goes on for itself (`C a loop without keys inside the row: the kept comment tells`)

#### Scenario: Keyed elements in a loop named by its index
- **WHEN** the keyed elements of a loop inside a keyed row, whose rows are named by their index, lose the first one, give one to another, or get one first
- **THEN** an effect goes on only with its own element: the second's stays, the replacing one's starts anew (`keyed elements in a loop whose rows are named by their index: … an Effect goes with its element`)

#### Scenario: A branch in a row named by its index
- **WHEN** such a row gives its branch to another with the same component
- **THEN** no effect goes on (`a branch in a row named by its index gives way to another: none goes on`)

#### Scenario: An effect with known scopes beside one without
- **WHEN** an effect without scopes comes before the one the row had, at its comment
- **THEN** it takes that one over, and only it: the effect that was there starts anew (`an Effect with a path and one without never go on from one`)

#### Scenario: One without scopes leaves the others theirs
- **WHEN** a row holds an effect without scopes and two with them, and one of those leaves as a text comes
- **THEN** the one without and the one that stays each go on for itself (`an Effect without a path leaves those beside it theirs`)

#### Scenario: A change that flips a branch outside rows
- **WHEN** one update flips a branch outside rows to another with the same component, markup and captures, and changes the watched signal
- **THEN** the new effect at the kept comment calls its function once with the new value (`outside rows a branch gives way to one with the same markup and captures: it stops, and a change is handed over once`)

#### Scenario: A component value at one place
- **WHEN** a component value placed once becomes another one of the same component
- **THEN** the first one's effect goes on for it (`C a component value that becomes another one of its component, at one @v: the first one's Effect goes on`)

#### Scenario: A replaced row element
- **WHEN** a render gives a keyed row an element of another tag
- **THEN** its effects start anew (`C a row whose element is replaced starts its Effects anew`)

#### Scenario: A block generated before effects had paths
- **WHEN** a keyed row of such a block is bound anew with a text before its effect, or with another branch of the same component
- **THEN** the kept comment tells: behind the text the effect starts anew, and the other branch's goes on from the closed one's (`C a block generated before Effects had paths: the kept comment tells`)

#### Scenario: A server's row no render was paired with
- **WHEN** the block's first run failed, and the row the server rendered is bound anew, then rendered and bound anew again
- **THEN** the first binding goes by the kept comments, the later one by the calls (`C a server's row that no render was paired with: the kept comment tells, once`)

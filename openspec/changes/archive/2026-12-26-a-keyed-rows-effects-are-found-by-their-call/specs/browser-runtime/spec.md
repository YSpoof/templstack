## MODIFIED Requirements

### Requirement: Runs the new content starts again stop at the call
The run of an `Effect` function and of the triggers `visible`, `size` and
`interval`, which the new content runs again, SHALL stop at a call under
way when its part of the page is replaced, without a report; a stream read
SHALL end with its part.

For an `Effect` of a block that a render of the block binds anew, the
following holds. When a render of a block binds anew a row of its `for` that
the browser renders one by one, and the row has a key that does not repeat in
its list and keeps its element, a function of an `Effect` of the row from which
an `Effect` of the new binding goes on (`client-reactivity`, "Effects run after
a change") and that awaits a procedure call, a stream, `ui.CopyText` or a
resource read SHALL run to its end with the captures it started with, whether
the server or the browser rendered the row; the runtime SHALL NOT call the function again or send a
request again because of it, and a call owed to the new binding SHALL start
only after the old call, or the stream it reads, has ended. A `ui.After` or
`ui.AfterKeyed` timer of that function SHALL run, whether it was pending at
the re-bind or started after it, and a later call from the same call site, or
with the same key in that row, SHALL replace it. When the row is removed,
when its block, shard or page part is released, when no `Effect` of the row's
new binding goes on from the function's (its branch closes, or another call
takes its place), or when a render binds an `Effect` of a block anew anywhere else (outside rows, or in a row that is not
rendered one by one, has no key or has a key that repeats), the function
SHALL stop at its await without an error report, its stream's request SHALL
be aborted and its pending timers SHALL be cancelled. A closed panel's stream
is so aborted, but a procedure call it awaits is not: the first call of the
panel shown in its place waits for that answer.

The browser renders the rows of a `for` one by one when the loop ranges over
a slice in the block's own body and each row is one element, or one call
without children of a component of the package whose body is one element,
after `{{ }}` declarations, with no space written by templ after the row. It
does not for a row of two elements, with text beside the element or an `if`
around it; for an inline row (`<a>`, `<span>`, `<button>`) when text or
something inline follows the loop, or a component call when text follows it;
for a loop in a component the block calls, in the children given to a call or
inside another `for`; or for a `for` over an int, with a condition or with
three clauses. A render of the block stops the function in each of their
rows, keyed or not, unless the loop stands inside a keyed row that is
rendered one by one. A keyed row counts as anywhere else where its element is
replaced, or where the parser moves its markup (a `<tr>` without its
`<tbody>`).

Known limits: inside one keyed row a function may still go on for another
`Effect`, or stop. The effects of a `for` without keys inside the keyed row are
found by their place: when the first of two inner rows is removed, its
function goes on and the second's stops; so it is for an inner row that is a
call (`@Item(t)`, its key inside the component) and holds only effects. A
component value placed once (`@v`)
that becomes another one of the same component has the first one's function go
on for the second. Where else an `Effect` is not found by its call
(`client-reactivity`, "Effects run after a change"), the kept comment tells, by
its place.

#### Scenario: Effect replaced during a call
- **WHEN** an `Effect` function inside a shard awaits a call and the shard's content is replaced before the result arrives
- **THEN** the statements after the call do not run, and the new content's effect runs its own call when its value changes

#### Scenario: Interval replaced during a call
- **WHEN** an `on.Interval` handler inside a shard awaits a call and the shard's content is replaced before the result arrives
- **THEN** the statements after the call do not run

#### Scenario: A row bound anew during the call
- **WHEN** the function of an `Effect` in a keyed row awaits a procedure and a render of the block gives the row other data before the result arrives
- **THEN** the statements after the call run with the data the function started with, the function is not called again, no further request is sent and no error is reported

#### Scenario: A row removed during the call
- **WHEN** the function of an `Effect` in a row awaits a procedure and the row is removed before the result arrives, bound anew before that or not
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A page left during the call
- **WHEN** the function of an `Effect` in a row awaits a procedure and the page is left before the result arrives, the row bound anew before that or not
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A change after the row was bound anew
- **WHEN** a row is bound anew while the function of its `Effect` awaits a procedure, and then a signal its expression reads changes
- **THEN** no request is sent while the first is under way; after it the function runs to its end and is then called once with the new value and the new row, and what that call sets stays

#### Scenario: Bound anew again and again during one run
- **WHEN** a function that awaits two calls one after the other has its row bound anew twice during the first and once during the second
- **THEN** it ends once, having sent its two requests, and no error is reported

#### Scenario: A clipboard write awaited
- **WHEN** the function of an `Effect` in a row awaits `ui.CopyText` and the row is bound anew before the write ends
- **THEN** the statements after it run, and no error is reported

#### Scenario: A row removed during a clipboard write
- **WHEN** the function of an `Effect` in a row awaits `ui.CopyText` and the row is removed before the write ends
- **THEN** the statements after it do not run, and no error is reported

#### Scenario: A row that keeps changing its value, bound anew during each call
- **WHEN** the function of an `Effect` in a row awaits a call and then changes the signal its expression reads, and the row is bound anew during each call
- **THEN** the effect is slowed to one call per second and the console says so

#### Scenario: A stream reached after a call
- **WHEN** the function of an `Effect` in a row awaits a procedure, the row is bound anew before the result arrives, and the function then reads a stream with `Each`
- **THEN** the stream is read with one request, its values arrive, the statements after `Each` run when it ends and no error is reported

#### Scenario: A stream under way at the re-bind
- **WHEN** the function of an `Effect` in a row reads a stream with `Each` and the row is bound anew
- **THEN** the request is not aborted, no second one is sent, the values go on arriving and the statements after `Each` run when it ends

#### Scenario: A stream of a row removed or a page left
- **WHEN** the function of an `Effect` in a row reads a stream with `Each`, the row is bound anew, and then the row is removed or the page left
- **THEN** the request is aborted, the statements after `Each` do not run and no error is reported

#### Scenario: A shard around the list rendered again
- **WHEN** the function of an `Effect` in a row awaits a procedure and the shard around the list is rendered again before the result arrives
- **THEN** the statements after the call do not run, the function sends no further request and no error is reported

#### Scenario: A block rendered whole
- **WHEN** the function of an `Effect` in a keyed row awaits a procedure and a render of the whole block gives the row other data
- **THEN** it runs to its end with the data it started with and nothing is called again

#### Scenario: A row without a key
- **WHEN** the function of an `Effect` in a row without a key awaits a procedure and a render of the block binds that place anew, the row having shifted, stayed or been rendered with the whole block
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A row whose key repeats
- **WHEN** the function of an `Effect` in a row awaits a procedure and a render of the block leaves its list with a repeated key and binds the row anew
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A change while a stream is open
- **WHEN** a keyed row is bound anew while the function of its `Effect` reads a stream, and then a signal its expression reads changes
- **THEN** no second request is sent while the stream is open; after its end the function is called once with the new value and the new row, and sends one request

#### Scenario: A panel closed during a call
- **WHEN** a block shows one of two panels outside rows, each with the same component, and the other panel shows while the function of the first one's `Effect` awaits a procedure
- **THEN** the statements after the call do not run and no error is reported

#### Scenario: A panel closed during a stream
- **WHEN** the other panel shows while the function of the first one's `Effect` reads a stream
- **THEN** the request is aborted, a change then has the new panel's `Effect` read the stream without waiting for the old one, and no error is reported

#### Scenario: Two branches with one component in a keyed row
- **WHEN** a keyed row shows one of two branches that call the same component in the same element, and the branch flips while the first one's `Effect` awaits a call, has a pending `ui.After` or reads a stream
- **THEN** the statements after the call do not run, the timer does not fire, the stream is aborted, and the other branch's `Effect` starts anew, held back by none of it (`browser` `runtime.rowEffectPath.test.mjs`: `A4 a branch gives way to one with the same component: none goes on`)

#### Scenario: Known limit: two branches with one component in a keyed row
- **WHEN** a keyed row of a block generated before effects had paths shows one of two branches that call the same component in the same element, and the branch flips while the first one's `Effect` has a pending `ui.After` or reads a stream
- **THEN** that timer fires, the stream is not aborted, and the other branch's call is made only after the stream ends (`browser` `runtime.rowEffectAwait.test.mjs`: `in one keyed row, of calls the scopes do not tell apart, one goes on for the one that replaces it`)

#### Scenario: A text before the Effect during a run
- **WHEN** a render of the block puts a text before an `Effect` of a keyed row whose function awaits a call, has a pending `ui.After` or reads a stream
- **THEN** the call ends with nothing called again, the timer fires and the stream stays open (`browser` `runtime.rowEffectPath.test.mjs`: `A1 a text comes before an Effect: x on for itself`)

#### Scenario: A branch gives way to one with the same markup outside rows
- **WHEN** outside rows a branch gives way to another with the same component, markup and captures while the first one's `Effect` has a pending `ui.After` or reads a stream
- **THEN** the timer does not fire, the stream is aborted and the new `Effect` is not held back by it (`browser` `runtime.rowEffectPath.test.mjs`: `outside rows a branch gives way to one with the same markup and captures: it stops, and a change is handed over once`)

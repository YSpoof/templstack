## MODIFIED Requirements

### Requirement: Runs the new content starts again stop at the call
The run of an `Effect` function and of the triggers `visible`, `size` and
`interval`, which the new content runs again, SHALL stop at a call under
way when its part of the page is replaced, without a report; a stream read
SHALL end with its part.

For an `Effect` of a block that a render of the block binds anew, the
following holds. When a render of a block binds anew a row of its `for` that
the browser renders one by one, and the row has a key that does not repeat in
its list and keeps its element and the place of its `Effect`, a function of that `Effect` that awaits a
procedure call, a stream, `ui.CopyText` or a resource read SHALL run to its
end with the captures it started with, whether the server or the browser
rendered the row; the runtime SHALL NOT call the function again or send a
request again because of it, and a call owed to the new binding SHALL start
only after the old call, or the stream it reads, has ended. A `ui.After` or
`ui.AfterKeyed` timer of that function SHALL run, whether it was pending at
the re-bind or started after it, and a later call from the same call site, or
with the same key in that row, SHALL replace it. When the row is removed,
when its block, shard or page part is released, or when a render binds an
`Effect` of a block anew anywhere else (outside rows, or in a row that is not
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
replaced, where a conditional text before the `@Effect` shifts it, or where
the parser moves its markup (a `<tr>` without its `<tbody>`).

Known limits: inside one keyed row an `Effect` is still found by its place,
so a function may go on for another one. With two branches that call the same
component in the same element (`if p.Done { @Note("a") } else { @Note("b") }`),
the closed branch's timer still fires when the branch flips, and its open
stream goes on and holds back the other's call. The effects of a `for`
without keys inside the keyed row belong to that row: when the first of two
inner rows is removed, its function goes on and the second's stops.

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

#### Scenario: Known limit: two branches with one component in a keyed row
- **WHEN** a keyed row shows one of two branches that call the same component in the same element, and the branch flips while the first one's `Effect` has a pending `ui.After` or reads a stream
- **THEN** that timer fires, the stream is not aborted, and the other branch's call is made only after the stream ends

### Requirement: Timers of ui.After belong to their part of the page
A timer that `ui.After` starts SHALL run its function once after the
delay. A timer started by an event handler or by the triggers `mount`,
`flash` or `failure` SHALL belong to the page: a render of its part SHALL
NOT cancel it, and leaving the page SHALL. A timer started by an `Effect`
function or by the triggers `visible`, `size` or `interval` SHALL be
cancelled when its part of the page is released, a page left included. A
keyed row of a block's `for` bound anew whose `Effect`'s run goes on
("Runs the new content starts again stop at the call") is not released for
that `Effect`: a timer of its function, pending or started later, SHALL run.

#### Scenario: Fires once
- **WHEN** a click handler calls `ui.After(2500*time.Millisecond, func() { copied.Set(false) })`
- **THEN** `copied` is false 2.5 seconds later, and the function does not run again

#### Scenario: Released before the delay
- **WHEN** the page that holds the button is left by in-place navigation before the delay ends
- **THEN** the function does not run

#### Scenario: Shard rendered again before the delay
- **WHEN** the shard that holds the button is rendered again before the delay ends
- **THEN** the function runs after the delay

#### Scenario: Effect's timer released before the delay
- **WHEN** an `Effect` function inside a shard calls `ui.After` and the shard is rendered again before the delay ends
- **THEN** the function does not run

#### Scenario: Effect's timer of a panel closed
- **WHEN** a block shows one of two panels outside rows, each with the same component, and the other panel shows while a `ui.After` or `ui.AfterKeyed` timer of the first one's `Effect` is pending
- **THEN** that function does not run, and a timer the new panel's `Effect` starts does

#### Scenario: Effect's timer started after its row was bound anew
- **WHEN** the function of an `Effect` in a row awaits a procedure, the row is bound anew, and the function calls `ui.After` or `ui.AfterKeyed` after the result
- **THEN** the timer's function runs after the delay

#### Scenario: Effect's timer pending while its row is bound anew
- **WHEN** two rows each have a pending `ui.After` or `ui.AfterKeyed` timer of their `Effect`, one row is bound anew twice and the other is removed
- **THEN** the function of the first runs once and the function of the removed row does not run

### Requirement: A second timer from the same call site replaces the first
A call of `ui.After` SHALL cancel the timer still pending from the same
call site of the same binding before it starts its own; a call in a loop
is one call site. The handler's binding on an element a render of its
shard kept SHALL count as the same binding, and so SHALL the `Effect` of a
keyed row bound anew whose run goes on
("Runs the new content starts again stop at the call").
Timers of other call sites, and of other bindings of the same code, SHALL
not be affected.

#### Scenario: Clicked twice
- **WHEN** a button whose handler shows a check and calls `ui.After(2500*time.Millisecond, ...)` to hide it is clicked at 0 and at 2 seconds
- **THEN** the check hides at 4.5 seconds, not at 2.5

#### Scenario: Two buttons of one loop
- **WHEN** two buttons rendered from the same handler code are clicked one after the other
- **THEN** each one's function runs after its own delay

#### Scenario: Clicked again after a render
- **WHEN** Save shows "Saved" and calls `ui.After(1*time.Second, ...)` to hide it, its shard renders again and keeps the button, and Save is clicked again half a second later
- **THEN** "Saved" hides a second after the second click, not after the first

#### Scenario: Restarted by the row bound anew
- **WHEN** the function of an `Effect` in a row calls `ui.After` with 2 s, and 1 s later the row is bound anew and a change calls the function again
- **THEN** the first timer does not run and the second runs 2 s after the second call

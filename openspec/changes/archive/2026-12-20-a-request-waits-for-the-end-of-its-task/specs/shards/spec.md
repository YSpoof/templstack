## MODIFIED Requirements

### Requirement: Rendering again when a signal changes
When a signal passed to a shard changes in the browser, the browser SHALL
ask the server to render the shard with the current values of its signal
arguments and its plain arguments as placed, and SHALL update the content to
the response in place. Bindings in the new content SHALL work. Changes made
together, also by several listeners of one event, SHALL cause one request,
sent once the task that made them is over ("A change is sent once its task is
over"). A shard SHALL also render again on request, as "Rendering again on
request" describes.

#### Scenario: Search as you type
- **WHEN** a shard was given the signal `query` and the visitor types `go`
- **THEN** the server renders the shard with `query` holding `go` and the page shows the new results

#### Scenario: Refresh through a signal
- **WHEN** a handler adds an item through a procedure and then increments a `version` signal passed to the list's shard
- **THEN** the list is rendered again and shows the new item

## ADDED Requirements

### Requirement: A change is sent once its task is over
A change of a signal argument of a shard instance SHALL be sent once the task
that made it is over: after a 0 ms timer, or, for a shard registered with
`ui.Debounce(d)`, after `d` without a further change. Every listener of the
event that caused the change, those on ancestors included, has run by then,
so the changes they make go out in one request, though the browser runs the
update a listener caused before it runs the next listener. The page and its
effects SHALL still update after each listener. `Pending()` of the instance
SHALL be true from the change, in the update that change causes. A change
undone within the task, to the values of the request last sent, SHALL send
nothing. `Refresh()`, a poll, a live frame, a ride and a first load SHALL NOT
wait for the end of a task, and a `Refresh()` in the handler that changes an
argument SHALL make one request carrying the new values. In a hidden tab the
request leaves when the browser runs timers, up to a second after the
change.

#### Scenario: A field with a binding and a handler
- **WHEN** one `change` event of a field with `Bind(q)` and `on.Change(page.Set(1))` sets `q` to `go`, and both feed one shard
- **THEN** one request is sent, carrying `go` and `1` (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q) and on.Change(page.Set(1)) sends one shard request`)

#### Scenario: A debounced field
- **WHEN** the same field is bound with `Bind(q, Debounce(300))` and the visitor types and leaves the field
- **THEN** one request is sent, carrying `go` and `1` (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q, Debounce(d)) and on.Change(page.Set(1)) sends one shard request`)

#### Scenario: An ancestor's handler
- **WHEN** a `div` around the field has `on.Change(sort.Set("date"))` and the shard takes `q`, `page` and `sort`
- **THEN** one request is sent, carrying `go`, `1` and `date` (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q), on.Change(page.Set(1)) and an ancestor's on.Change sends one shard request`)

#### Scenario: In Chrome
- **WHEN** the visitor types `go` into that field and presses Tab, whose `change` event Chrome dispatches with a microtask checkpoint between its listeners
- **THEN** the server rendered the shard once for the change, with `go 1 date`, and the console has no error (`browser/e2e/shards_e2e_test.go`: `TestShardsInTheBrowser/oneTask`)

#### Scenario: A change undone by the next listener
- **WHEN** a request for `a` was the last sent, and one `change` event runs a handler that sets `q` to `x` and then another that sets it to `a`
- **THEN** nothing is sent (`browser/test/shard.oneTask.test.mjs`: `a change undone by the next listener of the event sends nothing`)

#### Scenario: A change undone in one handler
- **WHEN** a handler sets `q` to `x` and back to `a`, the value of the request last sent
- **THEN** nothing is sent (`browser/test/shard.oneTaskKeeps.test.mjs`: `a change undone in one handler sends nothing`)

#### Scenario: A handler reads what it wrote
- **WHEN** a handler sets `page` to `1` and reads `page` and a value derived from it in the next statements
- **THEN** it reads `1` and the derived value, and one request is sent (`browser/test/shard.oneTaskKeeps.test.mjs`: `a handler reads the signal and the derived value it changed in the next statement`)

#### Scenario: A listener of a dispatched event
- **WHEN** a handler runs `rx.Dispatch` and a listener of that event writes a signal, and the handler reads it in the next statement
- **THEN** the statement reads what the listener wrote (`browser/test/shard.oneTaskKeeps.test.mjs`: `the statement after rx.Dispatch reads what a listener of the event wrote`)

#### Scenario: Pending from the change
- **WHEN** an argument of a shard instance changes
- **THEN** `Pending()` reads true in the update of that change, before the request leaves, and false after the answer is shown (`browser/test/shard.oneTaskKeeps.test.mjs`: `Pending() shows in the update of the change`)

#### Scenario: A change and a refresh in one handler
- **WHEN** a handler sets an argument and calls `Refresh()` of the shard, in either order
- **THEN** one request is sent, carrying the new values (`browser/test/shard.oneTaskKeeps.test.mjs`: `a handler's a change, then Refresh() sends one request` and `a handler's Refresh(), then a change sends one request`)

## MODIFIED Requirements

### Requirement: Rendering again when a signal changes
When a signal passed to a shard changes in the browser, the browser SHALL
ask the server to render the shard with the current values of its signal
arguments and its plain arguments as placed, and SHALL update the content to
the response in place. Bindings in the new content SHALL work. Changes made
together SHALL cause one request. A shard SHALL also render again on request,
as "Rendering again on request" describes.

#### Scenario: Search as you type
- **WHEN** a shard was given the signal `query` and the visitor types `go`
- **THEN** the server renders the shard with `query` holding `go` and the page shows the new results

#### Scenario: Refresh through a signal
- **WHEN** a handler adds an item through a procedure and then increments a `version` signal passed to the list's shard
- **THEN** the list is rendered again and shows the new item

## ADDED Requirements

### Requirement: Rendering again on request
`Refresh()` on a shard, run in the browser, SHALL render every instance of
that shard on the current page again, with the same request a change of one
of its signals sends. A refresh and signal changes made together SHALL cause
one request per instance, and a request under way SHALL be superseded as for
a signal change. A page without an instance of the shard SHALL send nothing.
`Refresh()` on the server SHALL panic with a message that names `cx.Refresh`.

#### Scenario: Handler refreshes a list
- **WHEN** a handler runs `toggleTask.Call(item.ID); todoList.Refresh()`
- **THEN** after the call the list's shard is rendered again and shows the toggled item

#### Scenario: Two instances
- **WHEN** a page places `results` twice and a handler runs `results.Refresh()`
- **THEN** each instance sends one request

#### Scenario: Refresh with a signal change
- **WHEN** a handler sets a signal passed to `results` and runs `results.Refresh()` in the same handler
- **THEN** that instance sends one request

#### Scenario: Called on the server
- **WHEN** Go code on the server calls `todoList.Refresh()`
- **THEN** it panics with a message that names `cx.Refresh`

### Requirement: Stale shards named by a procedure
After a procedure call answered 200 with the header `X-Templstack-Refresh`,
the browser SHALL render every instance on the page of each shard the header
names again, as `Refresh()` does. A name the page has no instance of, or that
is not a shard name, SHALL be ignored. A failed call or a redirect answer
SHALL refresh nothing. A call SHALL go on when the part of the page of the
handler that made it is released, and its answer's names SHALL still be
applied; the handler stops at the call.

#### Scenario: Procedure refreshes the list
- **WHEN** a handler calls `addTask` and the procedure calls `cx.Refresh(todoList)`
- **THEN** the list's shard is rendered again after the answer, without a `version` signal

#### Scenario: Shard not on the page
- **WHEN** the answer names `hello.results` and the page has no instance of it
- **THEN** no shard request is sent

#### Scenario: Handler's part released during the call
- **WHEN** a checkbox inside `todoList` calls `toggleTask`, whose procedure calls `cx.Refresh(todoList)`, and `todoList` renders again before the answer
- **THEN** the call is not aborted, and after its answer `todoList` is rendered again

#### Scenario: Failed call
- **WHEN** the procedure panics after calling `cx.Refresh(todoList)`
- **THEN** the answer is a 500 and no shard request is sent

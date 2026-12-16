## MODIFIED Requirements

### Requirement: Stale shards named by a procedure
After a procedure call answered 200 with the header `X-Templstack-Refresh`,
the browser SHALL render every instance on the page of each shard the header
names again, as `Refresh()` does. A name the page has no instance of, or that
is not a shard name, SHALL be ignored. A failed call or a redirect answer
SHALL refresh nothing. A call SHALL go on when the part of the page of the
handler that made it is released, and its answer's names SHALL still be
applied; the handler goes on after the call.

#### Scenario: Procedure refreshes the list
- **WHEN** a handler calls `addTask` and the procedure calls `cx.Refresh(todoList)`
- **THEN** the list's shard is rendered again after the answer, without a `version` signal

#### Scenario: Shard not on the page
- **WHEN** the answer names `hello.results` and the page has no instance of it
- **THEN** no shard request is sent

#### Scenario: Handler's part released during the call
- **WHEN** a checkbox inside `todoList` calls `toggleTask`, whose procedure calls `cx.Refresh(todoList)`, and `todoList` renders again before the answer
- **THEN** the call is not aborted, the statements after it run, and after its answer `todoList` is rendered again

#### Scenario: Failed call
- **WHEN** the procedure panics after calling `cx.Refresh(todoList)`
- **THEN** the answer is a 500 and no shard request is sent

## MODIFIED Requirements

### Requirement: Instances without an entry
A refreshed shard's live instance that has no entry, was not sent with the
mutation, or started a newer request before the answer was read SHALL be
asked for with its own request after the answer. An instance sent that
gets no entry SHALL keep its content and `Failed()`; when its ride took
over a queued request, a debounced change or a request under way, it SHALL
then send its own request for the current values, else none.

#### Scenario: Entry missing
- **WHEN** the answer names `todos.list` in `X-Templstack-Refresh` without an entry for instance 2
- **THEN** instance 2 sends one shard request after the answer

#### Scenario: Failed call
- **WHEN** the call fails with status 500 and no instance had pending work
- **THEN** no instance sent changes or sends a request

#### Scenario: Pending work after a release
- **WHEN** a handler writes the list's argument and calls a procedure that declares the list but does not refresh it
- **THEN** the list sends one request for the new value after the answer

## ADDED Requirements

### Requirement: A handler runs before the riders land
The runtime SHALL apply the entries of a call's answer in a task of its
own, after the code that awaits the call has run up to its next wait of
something not yet settled, also in a handler inside the shard it
refreshes. Statements after a later wait SHALL be abandoned when the shard
has rendered again meanwhile. A request a newer change started after the
answer was read SHALL replace the instance's entry without another
request.

#### Scenario: Handler inside the refreshed shard
- **WHEN** a handler inside the list runs `msg.Set(toggle.Call(id)); done.Set(true)` and the answer carries the list
- **THEN** `msg` and `done` are set before the list's new content lands

#### Scenario: A second call
- **WHEN** the same handler then calls another procedure and sets a signal after it
- **THEN** the second call is sent and the statement after it does not run

### Requirement: Answers that carry shard content are not sniffed
A call's or a stay's answer that carries the render of shards SHALL be sent
with `X-Content-Type-Options: nosniff`.

#### Scenario: Call envelope
- **WHEN** a call's answer carries the render of a shard
- **THEN** it has `X-Content-Type-Options: nosniff`

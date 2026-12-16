## MODIFIED Requirements

### Requirement: A handler runs before the riders land
The runtime SHALL apply the entries of a call's answer in a task of its
own, after the code that awaits the call has run up to its next wait of
something not yet settled, also in a handler inside the shard it
refreshes. Statements after a later wait SHALL run when that wait ends,
also when the shard has rendered again meanwhile. A request a newer change
started after the answer was read SHALL replace the instance's entry
without another request.

#### Scenario: Handler inside the refreshed shard
- **WHEN** a handler inside the list runs `msg.Set(toggle.Call(id)); done.Set(true)` and the answer carries the list
- **THEN** `msg` and `done` are set before the list's new content lands

#### Scenario: A second call
- **WHEN** the same handler then calls another procedure and sets a signal after it
- **THEN** the second call is sent and the statement after it runs when its answer arrives, against the list's new content

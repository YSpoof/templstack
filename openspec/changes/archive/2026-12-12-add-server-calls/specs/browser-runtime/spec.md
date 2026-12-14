# Spec Delta

## ADDED Requirements

### Requirement: Bindings have an owner
Every binding SHALL belong to the part of the page it was found in. When
that part is replaced, or the page is left through in-place navigation, its
bindings SHALL stop and its event handlers SHALL be removed.

#### Scenario: Navigation releases the old page
- **WHEN** a visitor navigates in place to another page
- **THEN** no expression of the old page is evaluated afterwards

### Requirement: Asynchronous handlers
A handler that waits for the server SHALL not block the page. A failure
while it waits SHALL be reported in the console like any handler failure.

#### Scenario: Page stays usable
- **WHEN** a handler is waiting for a procedure
- **THEN** other handlers still run

### Requirement: Server requests refuse redirects
Procedure and shard requests from the browser SHALL NOT follow a redirect. A
redirected response SHALL count as a failed request.

#### Scenario: Redirected call
- **WHEN** the server answers a procedure request with a redirect
- **THEN** the redirect is not followed, the handler stops at the call and the failure is reported in the console

### Requirement: Calls end with their page part
When a part of the page is replaced or left by in-place navigation, procedure
calls made from it that are still under way SHALL be abandoned: the code
after the call SHALL NOT run, and no failure SHALL be reported for them.

#### Scenario: Shard replaced during a call
- **WHEN** a handler inside a shard waits for a procedure and the shard's content is replaced before the result arrives
- **THEN** the statements after the call do not run

### Requirement: Structs and slices compared by value
Setting a signal to a struct or slice equal to its value SHALL change
nothing. An effect whose watched value is an equal struct SHALL NOT run its
function again, and a derived value that returns an equal struct or slice
SHALL NOT notify its readers.

#### Scenario: Equal struct set
- **WHEN** a handler sets a struct signal to a new struct with the same fields
- **THEN** no binding reading the signal runs again

#### Scenario: Derived equal slice
- **WHEN** a derived value recomputes to a slice with the same elements
- **THEN** its readers do not run again

### Requirement: Disposal before the waiting code resumes
When part of a page is disposed after a procedure answered but before the
handler waiting for it resumed, the synchronous statements after the awaited
call MAY run once when the answer and the replacement land in the same tick;
the next call from that handler SHALL be refused. No check is added to
translated code.

#### Scenario: Shard replaced between answer and resume
- **WHEN** a procedure's answer has arrived and the handler's part of the page is replaced before the handler continues
- **THEN** at most the statements up to the next call run, and that next call is refused

#### Scenario: Replaced before the answer
- **WHEN** a handler's part of the page is replaced while its call is under way
- **THEN** the statements after the call do not run

### Requirement: Runtime loaded twice binds once
A page that loads the runtime twice SHALL be bound once: every handler SHALL
run once per event and every binding SHALL update once per change.

#### Scenario: Two script elements
- **WHEN** a page includes the framework's script element twice and a button is clicked
- **THEN** its handler runs once

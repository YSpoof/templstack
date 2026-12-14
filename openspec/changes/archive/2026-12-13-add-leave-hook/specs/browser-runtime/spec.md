## ADDED Requirements

### Requirement: Leave trigger
A trigger marker named `leave`, which takes no option, SHALL register its
handler with the document while the element's part of the page lives; the
navigation runs it (client-navigation). A `leave` marker with an option
SHALL bind nothing and be reported, on the server and in the runtime alike.

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t leave/once`
- **THEN** nothing is bound and the console names the reference

### Requirement: Calls of leave handlers survive the release
A procedure call made by a leave handler SHALL NOT be aborted when its page
is released, and SHALL be sent with `keepalive` when its request body is at
most 64 KiB; one the browser refuses with a `TypeError` SHALL be sent once
more without `keepalive`. Once the page is released, the call's answer
SHALL be ignored (no events, no `templstack:error`) and the handler SHALL
stop there without a report; a call not sent yet SHALL NOT be sent.

#### Scenario: Call answered after the swap
- **WHEN** a leave handler's call answers 5 seconds after the click and the destination was shown after 2
- **THEN** the request is not aborted, the server completes it, and nothing of the old page reacts to the answer

#### Scenario: Keepalive budget used up
- **WHEN** the browser refuses a leave handler's `keepalive` call because other requests use up the budget
- **THEN** the call is sent again without `keepalive`

### Requirement: Redirect answers to leave calls
A redirect answer to a procedure call made by a leave handler SHALL NOT be
followed: the call is done, the handler stops there without a report, and
the navigation under way keeps its destination and stops waiting for that
handler.

#### Scenario: Redirect during the wait
- **WHEN** a leave handler's call is answered with a redirect to `/login` while the swap waits for it
- **THEN** the visitor's destination is shown at once and `/login` is not requested

### Requirement: Busy mark of leave calls
A leave handler's call SHALL count toward the page's busy mark until the
navigation's pending mark is on the `html` element, which takes over in the
same task, and at the latest until its page is released, also when the call
goes on after the release.

#### Scenario: Slow leave call
- **WHEN** a leave handler's call takes 10 seconds
- **THEN** during the wait the `html` element carries `data-templstack-pending` from 200 ms and never `data-templstack-busy`, and the new page carries neither while the call goes on

## MODIFIED Requirements

### Requirement: Each read runs as its endpoint would
The reads of one resource SHALL run as a batch of that resource's endpoint
calls, in request order, against the request its endpoint would get for the
visitor, built from the mutation's request as it entered the mutation's
middleware, behind the resource's whole middleware chain, once per riding
resource. A failing set SHALL be its item, as at the endpoint (`[STATUS]`
for `cx.Fail`, `[500]` for a failure, logged once) and SHALL leave the
other sets standing. A middleware that refuses or panics (logged), a set
that redirects, a read that
ended its request (its chain's deadline passed while it ran, or its chain
cancelled the context it handed on), or the mutation's request ending SHALL leave the resource's
sets out (`null`). What the mutation's middleware stored, headers a read's
chain sets and an answer it writes SHALL NOT cross over. A riding read
has no client of its own: it answers no 503, and no `WARN` of a cancel
(`page-rendering`, "A page render that fails with its context ended") is
logged for it. A failure of the function's own in a riding read that ended
its request SHALL be told to the error hook with kind `resource` and status
500: the set is left out of an answer that is sent. The cookies the function
set SHALL be seen by the reads.

#### Scenario: One request
- **WHEN** a call carries four sets of a declared resource and the function refreshes it
- **THEN** one POST runs the function and the four reads, in order

#### Scenario: A failing set beside a good one
- **WHEN** the sets are pages 2, 13 (fails), 4 (`cx.Fail(404)`) and 1
- **THEN** the items are the results of 2 and 1, `[500]` and `[404]`, and the failure is logged once

#### Scenario: A middleware that refuses
- **WHEN** a read's resource sits behind a middleware that refuses the visitor
- **THEN** the answer is the plain result and the header names the resource; for a visitor it admits, the answer carries the item and the middleware ran once

#### Scenario: The call's request does not cross over
- **WHEN** a resource that shows the user its context carries and its request path rides in the answer of a call whose chain handed a user on
- **THEN** the item shows no user and the resource endpoint's path, and the answer carries no header the read's chain set

#### Scenario: A middleware that panics
- **WHEN** one resource's middleware panics and another resource rides
- **THEN** the panic is logged with the resource's name, its item is `null`, the other rides, and the mutation's answer stands

#### Scenario: A set that redirects
- **WHEN** a set's read redirects
- **THEN** the sets of that resource are left out, and the answer is the plain result

#### Scenario: Cookies the mutation set
- **WHEN** the function sets a cookie with `ui.SetCookie` and a riding read reads it
- **THEN** the item shows the cookie's value, as a following request would

#### Scenario: The mutation's request ends
- **WHEN** the call's context ended before the reads ran
- **THEN** no read runs and nothing rides

#### Scenario: A read that ends its request
- **WHEN** a riding resource's chain gives its request a deadline of 20 ms and the read takes 80 ms, beside another riding resource
- **THEN** the slow read's item is `null`, the other rides, and the result stands; when the slow read is the only one riding, the answer is the plain one, and the endpoint answers the same read 503 (`ui` `TestResourceRideDeadlineEndsTheRead`)

#### Scenario: A chain that cancels a riding read's context
- **WHEN** a resource's middleware cancels the context it hands on and the read rides in a procedure's answer and in a form's
- **THEN** the read runs once and is left out, the mutation's answer stands (200 `["t",""]`, 204) and no cancel is warned (`ui` `TestChainEndsItsContextOfARider`)

#### Scenario: A riding read that fails on an ended context
- **WHEN** a riding read's chain cancels the context it hands on and the read returns an error
- **THEN** the mutation answers 200 and the hook is told once with kind `resource`, the name, status 500 and the function's error (`ui` `TestEndedRequestToldOnEveryPath`: `rider`)

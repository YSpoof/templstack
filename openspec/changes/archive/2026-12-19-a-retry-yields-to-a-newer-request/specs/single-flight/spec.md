## MODIFIED Requirements

### Requirement: The runtime sends the declared instances with a mutation
When a procedure that declares shards is sent, or a form that declares
shards is submitted in place, the runtime SHALL send in the same request
the request each live instance of a declared shard would send for itself,
in document order, at most 16, within the body's limits. An instance sent so
SHALL be pending from the send. Without an instance the body SHALL stay as
before. An instance whose request waits to be sent again SHALL ride at once
and its retry SHALL be dropped; one whose retry is in flight SHALL have it
aborted, and its late answer SHALL be ignored. A ride SHALL record no values
sent: a change of an argument away and back after it SHALL send again.

#### Scenario: Call with two instances
- **WHEN** a handler calls `todos.add("milk")` on a page with two instances of `todos.list`
- **THEN** one request goes out, carrying both instances' requests, and both instances are pending

#### Scenario: No instance on the page
- **WHEN** the same call is made on a page without `todos.list`
- **THEN** its body is `[["t","milk"]]`

#### Scenario: Over the room
- **WHEN** the instances' requests would take the call body over 1 MiB, or there are more than 16
- **THEN** the call carries those that fit and the others are asked for after the answer

#### Scenario: A ride while a retry waits
- **WHEN** an instance's refresh fails without an answer and a call that declares it is made 50 ms later
- **THEN** the call carries the instance's request, the retry is never sent, the answer's entry shows and nothing is reported (`browser` `retryTurn.ride.test.mjs`: `F: a ride while a retry waits takes its place; the retry is dropped`)

#### Scenario: A ride while a retry is under way
- **WHEN** a call that declares the instance is made while its retry is in flight, and the retry's answer arrives after the call's
- **THEN** the retry was aborted, the late answer is ignored and the call's entry stays shown (`browser` `retryTurn.ride.test.mjs`: `F: a retry under way when a ride starts is aborted; its late answer is ignored`)

#### Scenario: A change after a ride
- **WHEN** an argument changes away and back after a ride landed
- **THEN** one request is sent for each change, the second of them for the old values (`browser` `retryTurn.ride.test.mjs`: `F: a ride records no values sent: a change away and back after it asks again`)

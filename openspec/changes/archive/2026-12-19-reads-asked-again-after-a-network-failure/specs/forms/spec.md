## ADDED Requirements

### Requirement: A form post that got no answer is not sent again
A form submission whose request failed without an answer SHALL NOT be sent
again by the runtime, since it may have reached the server; the form SHALL
report the failure as `network`.

#### Scenario: Post without an answer
- **WHEN** a form's post fails without an answer
- **THEN** one request was sent and the form's error shows `network` (`browser` `networkChange.reads.test.mjs`)

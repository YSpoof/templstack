## MODIFIED Requirements

### Requirement: Planned ends restart quietly
An attached attempt that the connection's planned end cut (its reconnect,
the page hidden, a changed session, live names that could not change in
place) SHALL start again when the page is visible, with no `Failed()` and
no `templstack:error`: at once after an attempt that stayed open 30 s, else
after the growing wait. An open restarting stream SHALL therefore stop
while its page is hidden.

#### Scenario: Hidden while open
- **WHEN** an attached restarting stream's page is hidden and shown again
- **THEN** the stream ends while hidden, attaches again when shown, and `Failed()` stays empty without `templstack:error`

#### Scenario: A start that ends its own connection
- **WHEN** each attach of a stream makes the connection's planned end at once
- **THEN** the attempts come after 1, 2, 4 seconds and so on, never in a loop

#### Scenario: Names changed in place
- **WHEN** the page's live names change while a restarting stream is attached
- **THEN** the stream keeps its run and its attach

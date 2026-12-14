## ADDED Requirements

### Requirement: When fetched pages are forgotten
The runtime SHALL forget every page it fetched ahead or kept when a procedure
call or a shard request is sent and again when it is answered, and when the
document becomes visible again, so that a page fetched before a sign-in or
sign-out is never shown after it.

#### Scenario: Sign-in by procedure
- **WHEN** a visitor hovers a link to `/account`, then signs in through a procedure, then clicks the link
- **THEN** `/account` is requested again after the sign-in

#### Scenario: Sign-out in another tab
- **WHEN** a tab holds a fetched page, the visitor signs out in another tab and returns to the first
- **THEN** a click on that link requests the page again

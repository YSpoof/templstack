## ADDED Requirements

### Requirement: Form submissions forget fetched pages
The runtime SHALL forget every page it fetched ahead when a form submission
in place is sent and again when it is answered, as for a procedure call.

#### Scenario: Sign-in by form
- **WHEN** a visitor hovers a link to `/account`, then signs in through an enhanced form, then clicks the link
- **THEN** `/account` is requested again after the sign-in

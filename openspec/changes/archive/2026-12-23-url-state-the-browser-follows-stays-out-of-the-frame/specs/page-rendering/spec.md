## MODIFIED Requirements

### Requirement: What the frame digest tells apart
Two renders whose layouts' output is the same SHALL announce the same frame
digest, whatever their regions hold. Any difference in the layouts' output,
the html or body attributes or the layouts' signal values SHALL give another,
save what capability `client-navigation` leaves out of the frame as the
browser keeps it current. The head digest SHALL NOT change because of the
frame.

#### Scenario: Frame digest equal
- **WHEN** two pages of one layout chain are rendered with the same data, with other content, size and identities in their regions
- **THEN** they announce the same frame digest

#### Scenario: Frame digest differs
- **WHEN** a layout's nav item, a text read from the session, an `aria-current` computed from the path, a signal's initial value, a marker's capture, or the `<body>` or `<html>` attributes differ
- **THEN** the frame digests differ

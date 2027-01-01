## MODIFIED Requirements

### Requirement: Pending resource requests
`Pending()` SHALL be true from the moment a set of the name is wanted until
its answer lands or it is dropped; a request under way SHALL count in the
page's busy mark. The sets of a request whose redirect answer is followed
SHALL stay pending until the destination is shown, its document load leaves
the page or, when another navigation takes the redirect's place first, that
one ended ("A redirect whose place another navigation takes", capability
`procedures`).

#### Scenario: Next page
- **WHEN** `page` changes to a set the page does not hold
- **THEN** `Pending()` is true until the answer lands

#### Scenario: A redirect whose place another navigation takes
- **WHEN** a refresh is answered with a redirect, another redirect takes its place, and that navigation is later refused
- **THEN** `Pending()` stays true until then and is false afterwards (`browser/test/redirectSuperseded.parts.test.mjs`: `a resource whose redirect is superseded stays pending until the other navigation ended`)

## MODIFIED Requirements

### Requirement: Clean bodies
`Clean()` SHALL return the body without the marker comments, the signal
table and the `data-ts-` attributes that carry the token of its render, or
every one when there is no token. It SHALL also remove every attribute named
in `browser/testdata/protocol.json` (`data-templstack-`), the runtime's
script element and the framework's stylesheet link. Nothing else SHALL
change.

#### Scenario: Counter page
- **WHEN** a test gets the counter page and reads `Clean()`
- **THEN** it holds `<p class="count">0</p>`, and no `<script` of the runtime, no `data-templstack-token` and no `<!--ts=` comment

#### Scenario: Marker in user data
- **WHEN** a page spreads visitor data that holds `data-ts-x="b a 1 []"`, without the render's token
- **THEN** `Clean()` keeps that attribute, as the browser ignores it

#### Scenario: Author attribute of the framework
- **WHEN** a link carries `data-templstack-reload`
- **THEN** `Clean()` removes it, and `Body` keeps it

## ADDED Requirements

### Requirement: Placed signal arguments come from the table
`a.Shard(shard, n)` SHALL give each signal argument of the placement the
identity, type and value that the signal table of the answer's render holds,
so `Refresh` without arguments sends what the runtime would send for an
untouched page.

#### Scenario: Refresh with the placed value
- **WHEN** a page places a search shard with its query signal holding `go` and a test refreshes that placement without arguments
- **THEN** the request's first argument is `[0,"t","go"]` and the answer lists the results for `go`

#### Scenario: Placement without a table entry
- **WHEN** a placement's argument refers to an identity the answer's table lacks
- **THEN** `Refresh` fails the test with a message that names the shard and the identity

## MODIFIED Requirements

### Requirement: Entries of an answer
An entry SHALL be `{"name", "instance", "html", "token", "digest",
"poll"}`: `html` the content, `token` its markers' token (left out when
empty), `digest` its digest, `poll` the interval its render asked for in
whole milliseconds (left out unless asked). An instance whose sent digest
equals its content's SHALL have an entry without `html` and `token`.
A shard's render SHALL be the same bytes whichever answer carries it, its
own or a mutation's: what the framework writes from the request, a form's
action `?_form=NAME`, is the same in each, so the digest of an entry is the
one the shard's own request gives.
`X-Templstack-Refresh` SHALL still name every refreshed shard served.

#### Scenario: Unchanged content
- **WHEN** the instance sent the digest of the content the render gives
- **THEN** its entry has the digest and no `html`

#### Scenario: A ridden render is the shard's own
- **WHEN** a live shard whose rows place a form rides in that form's stay answer at `/items/7?q=go`, or in a procedure's answer, and the page then asks for the shard with the entry's digest
- **THEN** the entry's `html` is the shard's own answer byte for byte and the shard request answers 204 (`ui` `TestRiddenRenderMatchesTheShardRequest`)

#### Scenario: Poll asked
- **WHEN** the shard's render calls `ui.PollIn` with 5 seconds
- **THEN** its entry has `"poll":5000`

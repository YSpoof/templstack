## MODIFIED Requirements

### Requirement: Failed resource requests
A set answered `[STATUS]`, a request answered with another status than
200 or 204, a network failure, a request without an answer read whole within
its time limit or a malformed answer SHALL keep the values shown, set
`Failed()` to `status N`, `stale page`, `network`, `timeout` (capability
`browser-runtime`, requirement "A resource request has a time limit") or
`malformed response`, and dispatch `templstack:error` with kind
`resource`. A success SHALL clear `Failed()`. A redirect answer SHALL be
followed as a shard's, unless none of its sets is current. That of a request
that only another tab's news of a session change caused SHALL NOT be followed
unless a handler of another cause waits for one of its current sets; the sets
then end without a value, silently ("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).

#### Scenario: One set fails
- **WHEN** an answer holds `[404]` for one set and a value for another
- **THEN** the other set shows its value and `Failed()` is `status 404`

#### Scenario: No answer within the limit
- **WHEN** a resource request has no answer for 30 seconds
- **THEN** each set of it fails with `timeout`, keeping the value shown, and one `templstack:error` with `{ kind: "resource", status: 0, reason: "timeout" }` is dispatched (`browser` `resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`)

#### Scenario: A redirect after another tab's news
- **WHEN** a live resource asked again for another tab's sign-out is answered with a redirect to `/login`, with no handler waiting
- **THEN** nothing navigates, the value shown stays and no `templstack:error` is dispatched (`browser/test/sessionNews.redirect.test.mjs`: `a live resource asked again for another tab's sign-out does not take the page to the login`)

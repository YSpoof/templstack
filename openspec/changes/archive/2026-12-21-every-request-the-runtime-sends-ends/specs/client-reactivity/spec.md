## MODIFIED Requirements

### Requirement: Failure handler
`on.Failure(func(f on.RequestFailure) { ... })`, spread on an element, SHALL
run its function for each failed request the runtime announces while the
element's part lives, after `Failed()` is set, `Pending()` ended and the
policy turn ended, and after the document's listeners of `templstack:error`.
`f.Kind`, `f.Name`, `f.Status` (an `int`, 0 without an answer, and 0 for a
`timeout` whatever arrived before it) and `f.Reason` (`status N`, `network`,
`timeout`, `malformed response`, `too large` and the others of the request's
kind) SHALL be the event's fields.

#### Scenario: Procedure answered 500
- **WHEN** a page has `{ on.Failure(func(f on.RequestFailure) { msg.Set(f.Name + " " + Format(f.Status)) })... }` and a call of `posts.remove` is answered with status 500
- **THEN** `msg` holds `posts.remove 500`

#### Scenario: No answer
- **WHEN** a shard request fails without an answer
- **THEN** the handler gets `Kind` `shard`, `Status` 0 and `Reason` `network`

#### Scenario: Form with field errors
- **WHEN** a form submission is answered 422 with field errors
- **THEN** no failure handler runs

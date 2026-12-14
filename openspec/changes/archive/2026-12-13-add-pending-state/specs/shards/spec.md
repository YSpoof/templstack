## ADDED Requirements

### Requirement: Request state of a shard
`Pending()` on a shard variable (`ui.Shard0` to `ui.Shard3`) SHALL be `false`
on the server. In the browser it SHALL be `true` while at least one instance
of that shard on the page has a request queued or under way, from the signal
change that queues it until the request for the latest values ends, and
expressions that read it SHALL update when it changes.

#### Scenario: Spinner while searching
- **WHEN** a page shows `Attr("hidden", !results.Pending())` on a spinner and the visitor types into the shard's query
- **THEN** the spinner shows from the change until the new results are shown

#### Scenario: Superseded request
- **WHEN** the query changes again while a request is under way
- **THEN** `results.Pending()` stays `true` until the answer for the latest query is shown

#### Scenario: Two instances
- **WHEN** a page places `results` twice and only the second instance's request is under way
- **THEN** `results.Pending()` is `true`

#### Scenario: Server render
- **WHEN** the page is rendered
- **THEN** `results.Pending()` is `false` and the spinner has `hidden`

### Requirement: Failure state of a shard
`Failed()` on a shard variable SHALL be the empty string on the server. In
the browser it SHALL hold, for the last request of that shard that ended in
failure, `status N` (N the HTTP status of a non-2xx answer), `network`,
`malformed response` (an answer that is not HTML), `update failed` (an answer
the browser could not put on the page) or `too large` (a request not sent:
over the server's limits). A success SHALL clear it; starting or superseding
a request SHALL NOT.

#### Scenario: Server error
- **WHEN** a render again answers 500 and the page shows `@Text(results.Failed())`
- **THEN** the text is `status 500` and the old content stays

#### Scenario: Update failed
- **WHEN** a render again answers with valid HTML but the shard's end comment was moved out of its parent
- **THEN** `results.Failed()` is `update failed`, not `malformed response`

#### Scenario: Cleared by a success
- **WHEN** the next render again succeeds
- **THEN** `results.Failed()` is empty

#### Scenario: Not sent
- **WHEN** a signal of the shard's scope grows past the server's limits and the browser does not send the request
- **THEN** `results.Failed()` is `too large` and `results.Pending()` is `false`

### Requirement: Shard state per page
Each shard name SHALL have one pending and one failure state per page,
shared by its instances. A page reached by in-place navigation SHALL start
with `false` and the empty string.

#### Scenario: Navigation resets state
- **WHEN** a render again of `results` failed on one page and the visitor navigates in place to another page that shows `results.Failed()`
- **THEN** the new page shows the empty string

## MODIFIED Requirements

### Requirement: Warnings inside a shard
Inside a shard component, structure that reads state created inside the
shard, a procedure's state or a shard's state, SHALL give a warning at the
structure that a change of that state does not render the shard again.

#### Scenario: if over state created in the shard
- **WHEN** a shard component writes `{{ open := State(ctx, false) }}` and `if open.Get() { ... }`
- **THEN** generation warns that a change of `open` does not render the shard again

#### Scenario: if over procedure state
- **WHEN** a shard component writes `if save.Pending() { ... }`
- **THEN** generation warns in the same way

#### Scenario: if over shard state
- **WHEN** a shard component writes `if results.Pending() { ... }`
- **THEN** generation warns in the same way

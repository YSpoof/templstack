## MODIFIED Requirements

### Requirement: Request state of a shard
`Pending()` on a shard variable (`ui.Shard0` to `ui.Shard3`) SHALL be `false`
on the server. In the browser it SHALL be `true` while at least one instance
of that shard on the page has a request queued or under way, from the signal
change that queues it until the request for the latest values ends, and
expressions that read it SHALL update when it changes. A request whose
redirect answer is followed ends once the destination is shown, its document
load leaves the page or, when another navigation takes the redirect's place
first, that one ended ("A redirect whose place another navigation takes",
capability `procedures`); a polled instance then goes on polling.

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

#### Scenario: A redirect whose place another navigation takes
- **WHEN** a polled shard's request is redirected, another redirect takes its place, and that navigation is later refused
- **THEN** `Pending()` stays `true` until then, no poll is sent meanwhile, `Pending()` is then `false` and the shard polls again (`browser/test/redirectSuperseded.parts.test.mjs`: `a shard whose redirect is superseded stays pending until the other navigation ended, then polls on`)

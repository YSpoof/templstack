## MODIFIED Requirements

### Requirement: Shard redirects in the browser
The browser SHALL follow a shard's redirect answer without `X-Templstack-Page`,
as for a procedure, after checking the destination's form again, and SHALL
replace the current history entry. A destination the check refuses SHALL be
logged once, and the shard SHALL keep its content. The redirect answer to a
request that only another tab's news of a session change caused SHALL NOT be
followed: "What only another tab's news makes a tab ask never navigates it"
(capability `live-shards`).

#### Scenario: Replaced entry
- **WHEN** a shard on `/inbox` answers 204 with `X-Templstack-Redirect: /login`
- **THEN** `/login` is shown and the history entry of `/inbox` now holds `/login`

#### Scenario: Asked for another tab's news
- **WHEN** a live shard asked again for another tab's sign-out answers 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates and the content stays (`browser/test/sessionNews.redirect.test.mjs`: `a live shard asked again for another tab's sign-out does not take the page to the login`)

#### Scenario: Forged destination
- **WHEN** a shard answers with `X-Templstack-Redirect: //evil.example`
- **THEN** nothing navigates, one console error is logged and the content stays

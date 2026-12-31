## MODIFIED Requirements

### Requirement: When fetched pages are forgotten
The runtime SHALL forget every page it fetched ahead or kept when a procedure
call or a shard's render again is sent and again when it is answered (not a
deferred shard's load, as "Requests that empty the cache of fetched pages"
says), when the
document becomes visible again, and at once at each news of a session change
it takes from another tab (capability `live-shards`, "What a tab does with
another tab's news"), so that a page fetched before a sign-in or
sign-out is never shown after it.

#### Scenario: Sign-in by procedure
- **WHEN** a visitor hovers a link to `/account`, then signs in through a procedure, then clicks the link
- **THEN** `/account` is requested again after the sign-in

#### Scenario: Sign-out in another tab
- **WHEN** a tab holds a fetched page, the visitor signs out in another tab and returns to the first
- **THEN** a click on that link requests the page again

#### Scenario: News from another tab
- **WHEN** a tab that holds fetched pages takes news of a session change, visible and untouched
- **THEN** it drops them at once (`browser/test/sessionNews.test.mjs`: `each news taken drops the pages fetched ahead at once, however the asks are spaced`)

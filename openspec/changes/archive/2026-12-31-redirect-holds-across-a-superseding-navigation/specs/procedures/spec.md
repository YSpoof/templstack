## ADDED Requirements

### Requirement: A redirect whose place another navigation takes
When another navigation takes the place of the one that follows a redirect
answer before the redirect's own page was shown, the `Pending()` of what was
redirected (a procedure call or stream, a form submission, a shard, a
resource) SHALL stay `true` until no navigation is under way: the last one
that took its place ended, by its page shown (a back or forward included), a
refusal, the visitor's Stop or a question of a leave guard that kept the page.
One that loads as a document (the fallback of a failed one, `ui.Go` to
another site) SHALL keep it as the redirect's own document load does, until
the page is left. A move within the page (a fragment, a change of URL state
alone) SHALL end it at once. The redirect's events SHALL NOT be dispatched
then, on the page of the navigation that took its place or any other, also
when the History driver showed that page while the redirect's page still
waited for the capture of its view transition. A redirect whose own page was
shown SHALL wait for no later navigation, one that page starts as it is shown
included, and keeps its events. A page shown from the back-forward cache
SHALL end the wait.

A link a leave guard keeps takes no place under the History driver, which
asks first: the redirect's navigation goes on. Under the Navigation API the
browser has ended the redirect's navigation before the question, so nothing
is waited for. Also under the Navigation API, a navigation the driver leaves
to the browser (a link to another site or to a page not followed in place, a
document form, a back or forward to another document) takes the redirect's
place outside the runtime: `Pending()` SHALL then be `false` at once, while
the page is still on screen.

#### Scenario: A link takes its place
- **WHEN** a call or a submission is redirected to `/b` and, while `/b` is fetched, the visitor follows a link to `/c` or another part's redirect goes to `/c`
- **THEN** `Pending()` stays `true` until `/c` is shown, and no event of the redirect is dispatched (`browser/test/redirectSuperseded.test.mjs`, per driver and sender: `<driver>, <sender>: superseded by a link, pending until that page is shown`, `… superseded by another part's redirect, pending until that page is shown`, `… the page of the navigation that took its place gets none of its events`)

#### Scenario: Superseded twice
- **WHEN** a redirect to `/c` takes the place of the one to `/b`, and a link to `/d` that of `/c`
- **THEN** `Pending()` stays `true` until `/d` is shown (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded twice, pending until the last page is shown`)

#### Scenario: The destination navigates on
- **WHEN** the redirect's destination is shown and starts a navigation as it is shown
- **THEN** the events are dispatched and nothing waits for the next page (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: a destination that navigates on as it is shown gets the events, and nothing waits for the next page`)

#### Scenario: A page shown during the view transition's capture
- **WHEN** under the History driver the redirect's page waits for the capture of its view transition and a link without one shows another page first
- **THEN** no event of the redirect is dispatched on that page (`browser/test/redirectSuperseded.test.mjs`: `history, <sender>: a page shown while the redirect's waits in its view transition gets none of its events`)

#### Scenario: The other navigation fails
- **WHEN** the navigation that took the redirect's place fails and loads as a document
- **THEN** `Pending()` stays `true` until `pagehide` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a navigation that fails, pending until the document load leaves the page`)

#### Scenario: Another site by ui.Go
- **WHEN** `ui.Go` to another site takes the redirect's place under the Navigation API
- **THEN** `Pending()` stays `true` until `pagehide` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by ui.Go to another site, pending until the page is left`)

#### Scenario: The other navigation is refused or stopped
- **WHEN** the navigation that took the redirect's place is refused, or the visitor stops it
- **THEN** the page stays, `Pending()` is `false` from then and no event is dispatched (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a navigation that is refused, pending until then`, `<driver>, <sender>: superseded by a navigation the visitor stops, pending until then`)

#### Scenario: A back
- **WHEN** the visitor goes back while the redirect's destination is fetched
- **THEN** `Pending()` stays `true` until the earlier page is shown (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a back, pending until its page is shown`)

#### Scenario: A link the leave guard keeps
- **WHEN** a leave guard is true, the visitor follows a link while the redirect's destination is fetched, and keeps the page
- **THEN** under the History driver `Pending()` stays `true` until the redirect's destination is shown, and under the Navigation API it is `false` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: a link the leave guard kept leaves nothing pending for good`)

#### Scenario: A move within the page
- **WHEN** the visitor follows a fragment link while the redirect's destination is fetched
- **THEN** `Pending()` is `false` (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a move within the page, no longer pending`)

#### Scenario: A link the browser follows itself
- **WHEN** under the Navigation API the visitor follows a link to another site while the redirect's destination is fetched
- **THEN** `Pending()` is `false` at once (`browser/test/redirectSuperseded.test.mjs`: `<driver>, <sender>: superseded by a link the browser follows itself, no longer pending`)

#### Scenario: Restored from the back-forward cache
- **WHEN** a call waits for the navigation that took its redirect's place, the page is left and then shown from the back-forward cache
- **THEN** `Pending()` is `false` (`browser/test/redirectSuperseded.parts.test.mjs`: `a call that waits for the navigation that took its redirect's place ends when the page is restored from the back-forward cache`)

## MODIFIED Requirements

### Requirement: Redirected calls in the browser
A call whose answer carries `X-Templstack-Redirect` SHALL reject with an error
named `redirected`, which stops the handler at the call and is neither
reported nor sets `Failed()`. `Pending()` SHALL stay `true` until the
destination is shown or, loaded as a document, until the page is left, as
for a form ("Redirect after an enhanced submission" of forms), or, when
another navigation takes the redirect's place first, until that one ended
("A redirect whose place another navigation takes"). A destination
the browser's check refuses SHALL end the call without navigation, with one
console error, and `Pending()` SHALL then be `false`. A call an `Effect`
makes while an answer to what another tab's news asked is put in place SHALL
NOT navigate: it stops the caller the same way, `Pending()` then `false` ("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).

#### Scenario: Handler stops
- **WHEN** a handler runs `signIn.Call(u.Get(), p.Get()); done.Set(true)` and the procedure redirects
- **THEN** `done` is not set and nothing is logged

#### Scenario: Pending until the page changes
- **WHEN** a procedure call answers with a redirect to a page that takes a moment to fetch
- **THEN** `signIn.Pending()` is `true` until the destination is shown

#### Scenario: Pending until a document load leaves the page
- **WHEN** a call of a procedure with the drop policy redirects to a page that loads as a document, and the visitor clicks again before it arrives
- **THEN** `Pending()` stays `true` until `pagehide` and the second call is not sent

#### Scenario: Failure state untouched
- **WHEN** a call redirects
- **THEN** `signIn.Failed()` is unchanged

#### Scenario: Refused destination in the browser
- **WHEN** a call answers with `X-Templstack-Redirect: javascript:alert(1)`
- **THEN** nothing navigates, one console error is logged, and `Pending()` is `false`

#### Scenario: A call that a news answer's Effect makes
- **WHEN** the values of an answer to an ask by news run an `Effect` that calls a procedure, and the call is redirected
- **THEN** nothing navigates (`browser/test/sessionNews.redirect.test.mjs`: `what is asked for while such an answer is put in place is not followed either`)

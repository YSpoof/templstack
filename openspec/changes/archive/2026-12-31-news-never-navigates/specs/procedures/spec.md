## MODIFIED Requirements

### Requirement: Redirected calls in the browser
A call whose answer carries `X-Templstack-Redirect` SHALL reject with an error
named `redirected`, which stops the handler at the call and is neither
reported nor sets `Failed()`. `Pending()` SHALL stay `true` until the
destination is shown or, loaded as a document, until the page is left, as
for a form ("Redirect after an enhanced submission" of forms). A destination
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

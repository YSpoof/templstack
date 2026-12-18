## ADDED Requirements

### Requirement: A redirect answer to a view navigation is followed in place
The runtime SHALL follow the redirect answer of a view navigation (a directory
chain's, or a resource's `cx.Redirect`) as one more navigation of the
destination, in place: a view navigation when the destination's route has a
view, a `GET` of it when it has none, each hop its own request, and never the
old page's reads sent to the new address. The address bar SHALL end on the
destination. At most `maxRedirects` (10) redirects SHALL be followed, after
which the last destination loads as a document while the page on screen stays
meanwhile. A destination of another origin SHALL load as a document with
nothing more sent, and one the form rule refuses (a backslash, a scheme-relative
address) SHALL end the navigation: the page stays, nothing loads, nothing is
sent after. A read that chose a status (`cx.Fail(403)`, `cx.Fail(410)`) SHALL
show the server's page of the `GET` navigation in place, with the route kept
for the browser.

#### Scenario: A hop
- **WHEN** a click's view navigation to `/a` is answered with a redirect to `/login?next=%2Fa`
- **THEN** `POST /login?next=%2Fa` is sent with the login page's own reads, the browser renders it, the address is the destination and no document loads (`browser` `navigate.viewRedirect.test.mjs`: `a redirect answer to a view navigation is followed in place…`)

#### Scenario: A destination without a view, and a chain of hops
- **WHEN** `/a` redirects to `/x/y`, a route with no view, and when `/a` redirects to `/c` and `/c` to `/x/y`
- **THEN** a `GET /x/y` follows with the navigate header and no data header, and every hop is its own request (`browser` `navigate.viewRedirect.test.mjs`: `a redirect to a page whose route has no view…`, `a redirect met after another one is followed too…`)

#### Scenario: Two pages that redirect to each other
- **WHEN** `/a` and `/b` redirect to each other
- **THEN** 11 requests are sent, each reading for its own page, and the destination of the last loads as a document (`browser` `navigate.viewRedirect.test.mjs`: `redirects that bounce between two view pages…`)

#### Scenario: Another origin and a refused destination
- **WHEN** the answer redirects to `https://other.example/x`, and to `//evil.example/x`, `/login?next=a\b` and `/a\b`
- **THEN** the first loads as a document and the others end the navigation with the page on screen (`browser` `navigate.viewRedirect.test.mjs`: `a destination of another origin…`, `a destination the form rule refuses…`)

#### Scenario: A chosen status
- **WHEN** a view navigation is answered with the page of a `cx.Fail(403)` or `cx.Fail(410)`
- **THEN** the page is shown in place, the address is the page's, a later click renders in the browser (`browser` `navigate.viewRedirect.test.mjs`: `a read that chose a status…`)

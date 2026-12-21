## ADDED Requirements

### Requirement: A flash survives a navigation shown as a document
A navigation request (`X-Templstack-Navigate: 1`), a view navigation included,
names the head digest of the page on screen in `X-Templstack-Head`. The server
SHALL render the page; when the render ended with status 200, without a
redirect, and the page's head digest differs from the header's (a page marked
`csr=false` has none), the answer SHALL be `204 No Content` with
`X-Templstack-Page: BUILD` and `Cache-Control: no-store`, no body, none of the
cookies the render set (those a middleware set before it and those of a
`ui.OncePerRequest` function stay), and the flash cookie the request carried
SHALL NOT be deleted, also when a middleware or the render read the flash. The
runtime loads the address as a document on that answer, whose render shows the
flash and deletes the cookie. Every other outcome (an error page, `ui.Fail`,
`ui.NotFound`, a redirect, a request without the header, the same head)
SHALL be answered as without the header, so a page a guard hides and a path
that names no page answer alike. A prefetch SHALL never be answered so: with a
flash waiting it is answered as "A page with a flash waiting is not fetched
ahead" says, else with the page, which its click compares. The header only makes
the answer shorter: it never changes what a visitor may read.

#### Scenario: A csr=false page
- **WHEN** a navigation to a `csr=false` page names a head digest and carries a flash cookie, as a `GET` and as a `HEAD`
- **THEN** each is a 204 with no body, no cookie, `X-Templstack-Page` and `Cache-Control: no-store`, the page ran once, and the document load that follows shows the flash and deletes its cookie (`ui` `TestFlashSurvivesNavigationToCSRFalse`)

#### Scenario: A page of another head
- **WHEN** a navigation to a page whose render sets the cookie `seen` names another head digest, with a flash cookie
- **THEN** the answer is that 204, without the cookie `seen` and without a deletion of the flash (`ui` `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: The same head
- **WHEN** the navigation names the page's own head digest, with a flash cookie
- **THEN** the page is answered with the flash shown and the cookie deleted, as before (`ui` `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: No head named
- **WHEN** a navigation names no head, with a flash cookie
- **THEN** the page is answered with the flash shown and the cookie deleted, as before (`ui` `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: A prefetch
- **WHEN** a prefetch to either page names another head and carries no flash cookie
- **THEN** it is answered with the page, 200 with its body, and no flash is consumed (`ui` `TestFlashSurvivesNavigationToCSRFalse`, `TestFlashSurvivesNavigationToAnotherHead`)

#### Scenario: A view navigation
- **WHEN** the page data request of a page with a view names another head and carries a flash cookie
- **THEN** the answer is the 204 of a `GET` navigation, with no body, no cookie, the build and `Cache-Control: no-store` (`ui` `TestFlashSurvivesViewNavigationToAnotherHead`)

#### Scenario: A failed page answers as without the header
- **WHEN** a navigation naming another head reaches a page that fails and the application's error page answers
- **THEN** the answer is the 500 with the error page and its `<script` (`ui` `TestCSRFalseErrorPageKeepsTheRuntime`)

#### Scenario: A page a guard hides and a path that names no page
- **WHEN** a navigation, with and without a head named, reaches a `csr=false` page its guard refuses with `ErrorPage(404)` and a path that names no page
- **THEN** both answers are the same status, body and headers; a page the guard lets through is answered 204 when a head is named (`ui` `TestRefusedCSRFalseNavigationAnswersAsUnknown`)

#### Scenario: Sign-out
- **WHEN** a visitor of `examples/gate` signs out by a procedure whose redirect leads to `/login`, a `csr=false` page, and the runtime fetches `/login` naming the head of `/` on screen
- **THEN** the fetch is a 204 with no body and `Cache-Control: no-store`, the document load of `/login` shows `Signed out.` once, and the next load does not (`examples/gate` `TestSignOutFlashInPlace`)

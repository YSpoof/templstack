## ADDED Requirements

### Requirement: Navigating in place from a page on screen
`c.NavigateFrom(from, path)` SHALL send the runtime's navigation in place of
`path` from the page `from` (an answer on screen): `Navigate`'s request plus
`X-Templstack-Head` with the head digest read from `from`'s body as the
runtime reads it (the one script element that carries `data-templstack-head`),
and no such header when the page carries none (a `csr=false` page). A `from`
that is nil, or a path that is no path, SHALL fail the test. A destination of
another head than `from`'s SHALL answer the short answer: `204`, the build in
`X-Templstack-Page`, `Cache-Control: no-store`, no redirect and no body, on
which the runtime loads the address as a document. `a.LoadsDocument()` SHALL
report it: true for a `204` that carries the page's build and no redirect
only, false for a redirect answer, a `204` of no page (the prefetch's "not
fetched ahead", which `uitest` never sends), a whole page and a frame
document. For the short answer `Redirect()` SHALL be `""` and `Viewed()` false,
and it SHALL have consumed nothing: a flash set before it is shown by the
`Get` that follows. A redirecting destination SHALL still answer its redirect.

#### Scenario: The same head
- **WHEN** a test navigates from `/signin` to `/welcome`, a page of the same head
- **THEN** the answer is `200` with the page whole, `LoadsDocument()`, `Viewed()` and `Redirect()` are false, and the request is a `GET` with `X-Templstack-Navigate: 1` and one `X-Templstack-Head` equal to the digest of `/signin` (`ui/uitest` `TestNavigateFromSameHead`)

#### Scenario: Another head
- **WHEN** a client with a flash cookie navigates from `/signin` to `/data`, a page of another head
- **THEN** the answer is `204` with `LoadsDocument()` true, `Redirect()` empty, `Viewed()` false, no body, `X-Templstack-Page` and `Cache-Control: no-store`, the flash cookie is still set, and `Get("/data")` answers the page (`TestNavigateFromOtherHead`)

#### Scenario: A redirect, and Navigate
- **WHEN** a view navigation from a page naming another head goes to a page that redirects, and then `Navigate("/welcome")` is sent with a flash waiting
- **THEN** the first answer is `204` with `Redirect()` equal to `/signin`, `LoadsDocument()` and `Viewed()` false; the second is `200` whole, not `LoadsDocument()`, and carries no `X-Templstack-Head` (`TestNavigateFromRedirectAndNavigate`)

#### Scenario: No head on screen, nil and no path
- **WHEN** the page on screen carries no head digest, and `NavigateFrom` is called with a nil `from` or with `welcome`
- **THEN** the page comes whole and no `X-Templstack-Head` is sent; the two calls fail the test naming `uitest.NavigateFrom` and `nil` and `not a path` (`TestNavigateFromNoHead`)

#### Scenario: What LoadsDocument reads
- **WHEN** `LoadsDocument()` reads a `204` with the build, one with the build and a redirect, a `204` without a build, a `200` with the build, and a `200` with the build and `X-Templstack-View: 1`
- **THEN** it is true for the first only (`TestLoadsDocument`)

## MODIFIED Requirements

### Requirement: Loading pages
`Get(path)` SHALL request the page as a document load, and `Navigate(path)`
as the runtime's fetch, so a page that redirects answers 204 with
`X-Templstack-Redirect`. `path` is a string: a typed link is passed as
`string(link)`. `Navigate` names no page on screen, so it SHALL always get the
page whole; `NavigateFrom` is the runtime's request from a page on screen
(requirement "Navigating in place from a page on screen").

#### Scenario: Guarded page as a document
- **WHEN** a client that is not signed in gets a guarded page with `Get`
- **THEN** the answer is 303 and `Redirect()` returns the sign-in page

#### Scenario: Guarded page in place
- **WHEN** the same client requests it with `Navigate`
- **THEN** the answer is 204 and `Redirect()` returns the sign-in page

#### Scenario: Navigate names no head
- **WHEN** `Navigate("/welcome")` is sent
- **THEN** the request carries no `X-Templstack-Head` and the page comes whole (`ui/uitest` `TestNavigateFromRedirectAndNavigate`)

### Requirement: Sending the view navigation from a page on screen
`c.ViewNavigate(from, path, uitest.Read(res, args...)...)` SHALL send the view
navigation of `path` from the page `from` (an answer on screen) as the runtime
sends it for a navigation in place the browser renders: the page data request of
`PageData` with `X-Templstack-Navigate: 1` and the frame digest in
`X-Templstack-Frame`, the visitor's tag in `X-Templstack-Visitor` (`""` for none)
the build in `X-Templstack-Page` and the head digest in `X-Templstack-Head`
(none when `from` carries none), each read from the runtime's own script
element of `from` and from no other element. `a.Viewed()` SHALL report whether the
answer is the frame document (the page rendered with its region empty), whose
`Item(i)` reads the result of read i as `PageData`'s answer does, which the
server answers for a destination of the same frame whatever head is named (the
runtime compares the document's head itself); any other answer
SHALL be the one the runtime gets: the page's answer to its navigation in place,
which for a destination of another head is the short answer (`LoadsDocument()`,
requirement "Navigating in place from a page on screen"), else whole, when the frame digest or the visitor's tag differ from the page's, a read
failed, a flash waits, or the page fails, redirects or places a form behind
middleware that did not run; a redirect answer, which `Redirect` reads; a refusal
as its status, as the page's navigation gets it; or `412` with the server's build
in `X-Templstack-Page` for a page on screen of another build. The helper SHALL
send the request whether or not the runtime would make it. A `from` that is nil,
announces no build, or a path that is no path SHALL fail the test. While
navigations are the server's (the default of `ui.ServerNavigation`) the page
SHALL answer the request as a `POST` without `X-Templstack-Data`.

#### Scenario: The same frame
- **WHEN** a client navigates from `/data/guarded/login` to `/data` with `Read(data.Posts, 1)` while views are on
- **THEN** the answer is `200`, `Viewed()` is true, its `X-Templstack-Page` is the build of `from`, `Item(0)` equals the resource's endpoint answer, the frame document holds no `<li>`, and `Item(1)` fails the test with `holds 1 items` (`ui/uitest` `TestViewNavigate`)

#### Scenario: Another frame
- **WHEN** the page on screen is `/signin`, of another frame and another head than `/data`, and then the same page with no head digest
- **THEN** the first answer is `204` with `LoadsDocument()` true and `Viewed()` false, and `Item(0)` fails the test with `holds 0 items`; the second is `200`, `Viewed()` is false and its clean body equals `Navigate("/data")`'s (`TestViewNavigateOtherFrame`)

#### Scenario: The head on screen
- **WHEN** a client navigates to `/data` from `/data` naming its own head, from `/data` with the head of another page, from `/data` with no head, and from `/signin`
- **THEN** the first sends one `X-Templstack-Head` equal to the digest on screen and gets the frame document; the second gets the frame document too; the third sends no head and gets the frame document; the last gets `204` with `LoadsDocument()` true, `Viewed()` false, no redirect and no body (`TestViewNavigateHead`)

#### Scenario: A guarded page
- **WHEN** a client without the cookie `member` navigates to `/data/guarded`, then with it, and a read answers with a redirect
- **THEN** the first answer is `403` as its navigation's, with no secret and `Viewed()` false; the second is the frame document with `the members' secret`; the redirect is `204` with `Redirect()` equal to `/signin` (`TestViewNavigateGuarded`)

#### Scenario: Another build, another visitor, no build
- **WHEN** the page on screen announces build `0`, or the tag of another visitor, or no build
- **THEN** the first answer is `412` with the server's build, the second is `200` with the whole page, and the third, a nil `from` and a path without a slash fail the test with `no build`, `nil` and `not a path` (`TestViewNavigateStale`)

#### Scenario: Navigations are the server's
- **WHEN** `ui.ServerNavigation` has its default
- **THEN** the answer is `405` with `Allow: GET, HEAD`, `Viewed()` is false and `RendersInBrowser("/data")` is false (`TestViewNavigateServerNavigation`)

#### Scenario: The request
- **WHEN** a page on screen holds, besides the runtime's script element, an element with `data-templstack-frame="forged"` and `data-templstack-visitor="forged"`
- **THEN** the request is a `POST` to `/data` with `Content-Type: application/json`, `X-Templstack-Request`, `X-Templstack-Data`, `X-Templstack-Navigate` equal to `1`, the frame digest and build of the runtime's element, an empty `X-Templstack-Visitor`, `Origin: https://localhost` and `Sec-Fetch-Site: same-origin` (`TestViewNavigateRequest`)


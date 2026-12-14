## ADDED Requirements

### Requirement: Redirect answers shown in place
A page fetched for navigation in place whose answer is 204 with
`X-Templstack-Redirect` SHALL be followed only when the answer also carries
`X-Templstack-Page` equal to the page's own build value. The destination SHALL
then be handled by the one function of "One function for every navigation".
An answer with the header but without the build value, or with another one,
SHALL load the original URL as a document.

#### Scenario: Link to a page that redirects
- **WHEN** a visitor clicks a link to `/private`, which redirects to `/login`, a listed page
- **THEN** `/login` is shown in place, the address is `/login`, and no document was loaded

#### Scenario: Header without the build value
- **WHEN** a fetched answer carries `X-Templstack-Redirect` but no `X-Templstack-Page`
- **THEN** the link's URL loads as a document and the redirect is not followed

#### Scenario: Another build
- **WHEN** the answer carries `X-Templstack-Page` with another build value
- **THEN** the link's URL loads as a document

### Requirement: A framework redirect answer is not an HTTP redirect
The 204 answer with `X-Templstack-Redirect` SHALL NOT count as an HTTP
redirect or as a response that is not HTML: the requirements "Redirects are
never shown in place" and "Fallback to a document load" concern other answers.

#### Scenario: HTTP redirect still not followed
- **WHEN** a link to a listed path answers with a 302 from another handler
- **THEN** the destination loads as a document

#### Scenario: Not HTML, no header
- **WHEN** a link to a listed path answers with a 204 without `X-Templstack-Redirect`
- **THEN** the destination loads as a document

### Requirement: One function for every navigation
Links, redirect answers and `ui.Go` SHALL share one function, `go(dest,
{replace})`. A same-origin path that is a page of the page list, with the
same build and head digest, SHALL be shown in place. Anything else SHALL load
as a document: a path that is not a page, another head digest, a build
mismatch, a network error. An absolute `http` or `https` URL SHALL be loaded
with `location.assign`. Any other scheme SHALL be refused with one console
error and no navigation.

#### Scenario: Destination is not a page
- **WHEN** a redirect points to `/files/report.pdf`, which matches no page pattern
- **THEN** it loads as a document

#### Scenario: Other head digest
- **WHEN** a redirect points to a page whose head digest differs from the current page's
- **THEN** it loads as a document

#### Scenario: External URL
- **WHEN** a redirect points to `https://pay.example/checkout`
- **THEN** the browser calls `location.assign` with it

#### Scenario: Script scheme
- **WHEN** `ui.Go` is handed `javascript:alert(1)` at run time
- **THEN** nothing navigates and one console error is logged

### Requirement: The browser checks destinations again
Before it navigates, the browser SHALL check every destination from a
redirect header or from `ui.Go` against the form rule of the destination rule
("Destination rule" of page-rendering), and SHALL refuse a destination of an
accepted form that it cannot parse as a URL. The JavaScript check SHALL give
the verdict that the Go check gives for every case of
`browser/testdata/redirects.json`.

#### Scenario: Port above 65535
- **WHEN** an answer's `X-Templstack-Redirect` holds `https://pay.example:99999/`
- **THEN** the browser refuses it with one console error and stays on the page

#### Scenario: Shared table
- **WHEN** the browser's check runs over `browser/testdata/redirects.json`
- **THEN** it gives the table's verdict for every entry

#### Scenario: Forged header
- **WHEN** an answer's `X-Templstack-Redirect` holds `//evil.example`
- **THEN** the browser refuses it with one console error and stays on the page

### Requirement: History of a redirect
A redirect met by a link click SHALL use the one pending history entry, as an
HTTP redirect would: the entry added is the destination's and the redirecting
URL never appears. A redirect from a procedure and `ui.Go` SHALL push an
entry; a redirect from a shard and `ui.Replace` SHALL replace the current one;
`ui.Back` SHALL go back one entry. Scroll and focus SHALL be as for any new
navigation.

#### Scenario: Link that redirects
- **WHEN** a visitor on `/` clicks a link to `/private`, which redirects to `/login`, and then goes back
- **THEN** history held `/` and `/login` only, and back shows `/`

#### Scenario: Procedure redirect pushes
- **WHEN** a procedure called from `/login` redirects to `/account` and the visitor goes back
- **THEN** `/login` is shown

#### Scenario: Shard redirect replaces
- **WHEN** a shard on `/inbox` redirects to `/login` and the visitor goes back
- **THEN** the page before `/inbox` is shown

#### Scenario: Replace from a handler
- **WHEN** a handler runs `ui.Replace("/done")` on `/form` and the visitor goes back
- **THEN** the page before `/form` is shown

### Requirement: Redirects on traversal and under both drivers
A redirect met on back or forward SHALL show the destination in place and
replace that entry. Both drivers SHALL behave alike for every redirect, but
for the one exception of "A refused redirect after a committed push".

#### Scenario: Both drivers
- **WHEN** the same steps run in a browser with and in one without the Navigation API
- **THEN** each step shows the same page, address and history

#### Scenario: Redirect on back
- **WHEN** the visitor goes back to an entry whose page now redirects to `/login`
- **THEN** `/login` is shown in place and that entry holds `/login`

### Requirement: A refused redirect after a committed push
On the Navigation API driver without a precommit handler, a link whose
redirect destination is refused has already committed its push, which the
API cannot remove. The driver SHALL give that entry the current page's
address and, once the navigation is done, go back to the entry the visitor
was on, so the current entry, page and address match the History driver; the
refused entry SHALL stay as the one forward entry.

#### Scenario: Refused redirect without a precommit handler
- **WHEN** on the Navigation API driver without a precommit handler a visitor on `/a` clicks a link whose answer redirects to `//evil.example`
- **THEN** `/a` stays on screen, the current entry is the one of `/a` the visitor was on, and one forward entry holds `/a`

### Requirement: Redirect chains are capped
A navigation that meets redirect answers SHALL follow at most 10 of them in
place; after the tenth the last destination SHALL load as a document.

#### Scenario: Loop of redirects
- **WHEN** two pages redirect to each other
- **THEN** after 10 hops the destination loads as a document and the server's own limits apply from there

### Requirement: Prefetch keeps a redirect answer
A prefetched destination whose answer is a redirect SHALL keep that answer in
the prefetch cache for 30 seconds, for one use, and SHALL NOT fetch the
redirect's destination itself. A click SHALL follow the kept answer without
a second request for the original URL.

#### Scenario: Hover, then click
- **WHEN** a visitor hovers a link whose destination redirects and then clicks it
- **THEN** the runtime requested the link once and the click follows the kept redirect

#### Scenario: Destination not prefetched
- **WHEN** the prefetched answer redirects to `/login`
- **THEN** `/login` is not requested before the click

#### Scenario: Used once
- **WHEN** the visitor clicks the link a second time within 30 seconds
- **THEN** the runtime requests it again

### Requirement: Redirects without JavaScript
A page redirect SHALL work without JavaScript, as a plain HTTP 303 or 308 to
a document load. Procedure and shard redirects SHALL need JavaScript, as the
calls themselves do.

#### Scenario: Link without JavaScript
- **WHEN** JavaScript is disabled and a visitor follows a link to a page that redirects
- **THEN** the browser follows the 303 and shows the destination

## MODIFIED Requirements

### Requirement: The page header
A response whose body is a page rendered by the framework SHALL carry
`X-Templstack-Page: BUILD`, whatever its status: a page (200), a page that used
`ui.NotFound` (404), and the error page (404 or 500). A page an
application renders itself through the framework, such as
`ui.Page(ui.NotFound(nil))`, SHALL carry it too. It SHALL be sent only for
`GET` and `HEAD`. The 204 redirect answer of a page fetched with
`X-Templstack-Navigate: 1` SHALL carry it too; a 303 or 308 SHALL NOT.

#### Scenario: Page and not-found page
- **WHEN** `GET /` renders with status 200 and a page renders `ui.NotFound(...)` with status 404
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

#### Scenario: Error page
- **WHEN** the error page renders for a path that names no page (404) and for a failed page (500)
- **THEN** both responses carry `X-Templstack-Page` with the build value the script element announces

#### Scenario: HEAD request
- **WHEN** `HEAD /` is requested
- **THEN** the response carries the header

#### Scenario: Other methods
- **WHEN** a page is requested with `POST`
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Not-found page rendered by the application
- **WHEN** an application serves `ui.Page(ui.NotFound(nil))` for unknown paths
- **THEN** that 404 is rendered through the framework and carries `X-Templstack-Page`

#### Scenario: Plain 404 of a tree without an error page
- **WHEN** a route tree without any error page receives a path that names no page
- **THEN** the plain 404 carries no `X-Templstack-Page`

#### Scenario: Plain error answer
- **WHEN** a page's render fails and no error page is declared, or the error page itself fails, and the response is the plain 500
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Framework files
- **WHEN** `/_templstack/runtime.js` or a procedure endpoint answers
- **THEN** the response carries no `X-Templstack-Page`

#### Scenario: Redirect fetched for navigation in place
- **WHEN** a page that renders `@ui.Redirect("/login")` is requested with `X-Templstack-Navigate: 1`
- **THEN** the 204 answer carries `X-Templstack-Page` with the build value

#### Scenario: Redirect of a document load
- **WHEN** the same page is requested without `X-Templstack-Navigate`
- **THEN** the 303 answer carries no `X-Templstack-Page`

### Requirement: What does not carry the page header
Nothing but a rendered page and the 204 redirect answer of a page fetched
for navigation in place SHALL carry the header: not a plain answer (the plain
404 of a tree without an error page, the plain 500 of a page that fails
without an error page or of an error page that fails), not the 303 or 308
answer of a page that redirected on a document load, not a refused
redirect's 500, not the framework's files and endpoints (their redirect
answers included), not another handler's response.

#### Scenario: Another handler
- **WHEN** a path matched by a page pattern is served by another handler
- **THEN** its response carries no `X-Templstack-Page`

#### Scenario: Procedure redirect
- **WHEN** a procedure calls `cx.Redirect("/account")`
- **THEN** its 204 answer carries no `X-Templstack-Page`

### Requirement: Fallback to a document load
When the destination cannot be shown in place, the browser SHALL load it as a
normal document. This applies to a network failure, a response that is not
HTML, and a response that was redirected to another origin. The framework's
redirect answer (204 with `X-Templstack-Redirect` and the page's own build in
`X-Templstack-Page`) is not a response that is not HTML: it is followed as
"Redirect answers shown in place" says. A response with an error status that
is HTML SHALL be shown in place.

#### Scenario: Not HTML
- **WHEN** a link to a listed page answers with a file download
- **THEN** the browser handles it as a normal navigation

#### Scenario: Not-found page of a listed pattern
- **WHEN** a link matches a listed pattern and the server answers with an HTML 404 page
- **THEN** that page is shown in place and the address is the link's URL

#### Scenario: Framework redirect answer
- **WHEN** a link to a listed page answers with 204, `X-Templstack-Redirect: /login` and the page's build in `X-Templstack-Page`
- **THEN** no document is loaded for the link and `/login` is handled by the one function of every navigation

### Requirement: Redirects are never shown in place
The runtime SHALL fetch pages without following HTTP redirects (status 3xx),
so a destination that answers with an HTTP redirect SHALL load as a document,
with or without a hover first. The framework's redirect answer to a page
fetched for navigation in place (204 with `X-Templstack-Redirect`) is not an
HTTP redirect: the runtime follows it as "Redirect answers shown in place"
says.

#### Scenario: Redirect to another listed page
- **WHEN** a link to `/old` is answered by another handler's HTTP redirect to `/new` within the origin
- **THEN** the runtime does not follow it and `/old` loads as a document, which ends on `/new`

#### Scenario: Redirect after a hover
- **WHEN** a visitor hovers a link whose destination answers with an HTTP redirect and then clicks it
- **THEN** it loads as a document, as without the hover

### Requirement: Redirecting destinations are remembered
A fetched-ahead destination that answered with an HTTP redirect SHALL be
remembered as loading as a document for the lifetime of fetched-ahead pages,
so a hover followed by a click costs one request by the runtime and the
document load, not a second request by the runtime. A fetched-ahead
destination that answered with the framework's redirect answer SHALL be kept
as "Prefetch keeps a redirect answer" says.

#### Scenario: Hover then click on a redirecting link
- **WHEN** a visitor hovers a link whose destination answers with an HTTP redirect and then clicks it
- **THEN** the runtime made one request for it and the document load follows without another

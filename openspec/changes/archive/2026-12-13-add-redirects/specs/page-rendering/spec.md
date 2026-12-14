## ADDED Requirements

### Requirement: Redirect from a component
`ui.Redirect(to)` and `ui.Moved(to)` SHALL be components that, when rendered
anywhere in a page, layout, error page or shard placed in a page, or returned
by a Go page function, end the render with a redirect: `Redirect` with status
303 and `Moved` with status 308. The render SHALL stop at any depth. Because
the page is buffered whole, nothing SHALL have been sent, and the buffered
page SHALL be dropped.

#### Scenario: Redirect in a nested component
- **WHEN** a component three levels below a page renders `@ui.Redirect("/login")`
- **THEN** the response is a 303 redirect to `/login` and none of the page's HTML was sent

#### Scenario: Redirect in a layout
- **WHEN** a layout renders `@ui.Redirect("/login")` before its content
- **THEN** the response is a 303 redirect to `/login`

#### Scenario: Permanent move
- **WHEN** a page renders `@ui.Moved("/new")`
- **THEN** the response is a 308 redirect to `/new`

#### Scenario: Go page function
- **WHEN** a Go page function returns `ui.Redirect("/login")` as its component
- **THEN** the response is a 303 redirect to `/login`

### Requirement: A redirect is not an error
A redirect recorded by the render SHALL be honoured when a component
swallowed the error that stopped it. A render that returns an ordinary error
or panics SHALL stay a 500, never a redirect.

#### Scenario: Swallowed error
- **WHEN** a component renders `@ui.Redirect("/login")` and its parent ignores the error templ returns
- **THEN** the response is still a 303 redirect to `/login`

#### Scenario: Panic is not a redirect
- **WHEN** a component panics
- **THEN** the response is a 500, as before

### Requirement: Redirect answers by request kind
A page that redirected SHALL answer according to how it was requested. A
document load (`GET` or `HEAD`) SHALL get the status 303 or 308, the header
`Location` and `Vary: X-Templstack-Navigate`. A request with the header
`X-Templstack-Navigate: 1` SHALL get status 204 with `X-Templstack-Redirect`
holding the destination, `X-Templstack-Page: BUILD` and the same `Vary`, and
no body. A page request with another method SHALL get the document form
without `X-Templstack-Page`.

#### Scenario: Document load
- **WHEN** `GET /private` renders `@ui.Redirect("/login?next=/private")`
- **THEN** the response is a 303 with `Location: /login?next=/private` and `Vary: X-Templstack-Navigate`

#### Scenario: Fetched for navigation in place
- **WHEN** the same request carries `X-Templstack-Navigate: 1`
- **THEN** the response is a 204 with `X-Templstack-Redirect: /login?next=/private`, `X-Templstack-Page` with the build value, `Vary: X-Templstack-Navigate`, and no body

#### Scenario: Head request
- **WHEN** `HEAD /private` is requested
- **THEN** the response is the same 303 and has no body

### Requirement: A redirect wins over the status
A redirect SHALL win over any status the render set: a page that rendered
`ui.NotFound(...)` and then a redirect SHALL answer with the redirect. A
redirect inside the error page, or inside a layout around it, SHALL be
honoured as for any page.

#### Scenario: Not found, then redirect
- **WHEN** a page renders `ui.NotFound(nil)` and later `@ui.Redirect("/")`
- **THEN** the response is a 303 redirect to `/`

#### Scenario: Redirect in an error page
- **WHEN** the error page renders `@ui.Redirect("/")` for a path that names no page
- **THEN** the response is a 303 redirect to `/`

#### Scenario: Redirect in a layout around the error page
- **WHEN** the layout of the error page renders `@ui.Redirect("/login")` and a failed page renders the error page inside it
- **THEN** the response is a 303 redirect to `/login`

### Requirement: Destination rule
A redirect destination SHALL be accepted when it is a path that starts with
exactly one `/`, query and fragment kept as written, or an absolute URL
`http://` or `https://`, host and optional port up to 65535, of an origin
`ui.AllowRedirect` admitted, at most 4096 bytes long as written. Anything
else SHALL be refused: empty, longer than 4096 bytes, a `//` start, a
backslash, a space, a control or non-ASCII character, a relative form,
another scheme, user information, an origin not admitted.

#### Scenario: Destination too long
- **WHEN** a guard redirects to `/signin?next=` followed by a request URI that makes the destination longer than 4096 bytes
- **THEN** the response is a 414, not logged, with no `Location`, and a destination of exactly 4096 bytes is accepted

#### Scenario: Path with query and fragment
- **WHEN** a page redirects to `/search?q=a%20b#top`
- **THEN** `Location` holds exactly `/search?q=a%20b#top`

#### Scenario: Character outside ASCII
- **WHEN** a page redirects to `/café`
- **THEN** the response is a 500, and `/caf%C3%A9` is accepted

### Requirement: A refused destination is an error
A refused destination SHALL give a 500 that is logged, with no `Location`
and no part of the page. One refused for its length alone SHALL give a 414
that is not logged: a destination built from the request is as long as the
visitor made it.

#### Scenario: Protocol-relative destination
- **WHEN** a page redirects to `//evil.example/x`
- **THEN** the response is a 500 and the log names the refused destination

#### Scenario: Backslash
- **WHEN** a page redirects to `/\evil.example`
- **THEN** the response is a 500

#### Scenario: Relative and scheme forms
- **WHEN** a page redirects to `login`, `javascript:alert(1)` or `/a b`
- **THEN** each response is a 500

### Requirement: One rule, one table
The destination rule SHALL be the same for pages, procedures, shards and for
the browser's own check, and one table of cases,
`browser/testdata/redirects.json`, SHALL pin the Go and the JavaScript
implementations.

#### Scenario: Shared table
- **WHEN** the Go validator and the JavaScript validator run over `browser/testdata/redirects.json`
- **THEN** both give the table's verdict for every entry

### Requirement: Checking a destination from the visitor
`ui.LocalPath(to)` SHALL report whether `to` is a path that the destination
rule accepts, independent of `ui.AllowRedirect`: the same form rule, pinned
by the same table, so that code can test a value from the visitor (the page
to return to after a sign-in) before it redirects to it. The redirect
components and `cx.Redirect` SHALL use it for paths, so there is one rule.

#### Scenario: Value from the visitor
- **WHEN** a sign-in procedure receives `next` as `//evil.example` and runs `if !ui.LocalPath(next) { next = "/" }` before `cx.Redirect(next)`
- **THEN** the call answers with a redirect to `/`, not a 500

#### Scenario: Admitted origin is not a local path
- **WHEN** the program called `ui.AllowRedirect("https://pay.example")`
- **THEN** `ui.LocalPath("https://pay.example/x")` is false

#### Scenario: Shared table
- **WHEN** `ui.LocalPath` runs over `browser/testdata/redirects.json`
- **THEN** it is true exactly for the entries of the form `path`

### Requirement: Admitting external origins
`ui.AllowRedirect(origin)` SHALL admit redirects to absolute URLs of one
origin of the form `https://host` or `http://host`, a port up to 65535 allowed, compared
without regard to case, and SHALL return an error for anything else: a path
(`/` included), a query, a fragment, user information or another scheme. It
SHALL be safe for concurrent use. `ui.TrustOrigin` SHALL NOT admit a redirect
destination.

#### Scenario: Admitted origin
- **WHEN** the program called `ui.AllowRedirect("https://pay.example")` and a page redirects to `https://pay.example/checkout?id=1`
- **THEN** the response is a 303 with that `Location`

#### Scenario: Origin not admitted
- **WHEN** a page redirects to `https://other.example/` and only `https://pay.example` was admitted
- **THEN** the response is a 500

#### Scenario: Not an origin
- **WHEN** `ui.AllowRedirect("https://pay.example/checkout")` is called
- **THEN** it returns an error and admits nothing

#### Scenario: Trusted origin is not an allowed destination
- **WHEN** the program called `ui.TrustOrigin("https://app.example")` only and a page redirects to `https://app.example/x`
- **THEN** the response is a 500

#### Scenario: Local development origin
- **WHEN** the program called `ui.AllowRedirect("http://localhost:3000")` and a page redirects to `http://localhost:3000/x`
- **THEN** the response is a 303 with that `Location`

## MODIFIED Requirements

### Requirement: Page handler
`ui.Page(render)` SHALL take a function from the request to a
`templ.Component` and return an HTTP handler that creates a render context
for the request, renders the component and responds with
`text/html; charset=utf-8`. When the component returns an error or panics,
the response SHALL be status 500 with no partial page, except that a render
that recorded a redirect SHALL answer with it whatever error it returned,
without logging a failure. A panic SHALL stay a 500.

#### Scenario: Successful page
- **WHEN** a request reaches a page handler
- **THEN** the response has status 200 and the rendered HTML

#### Scenario: Failing component
- **WHEN** a component returns an error
- **THEN** the response has status 500 and none of the page's HTML

#### Scenario: Redirecting component
- **WHEN** a component renders `@ui.Redirect("/login")`
- **THEN** the response is the redirect, not a 500, and no failure is logged

#### Scenario: Panic after a redirect
- **WHEN** a component renders `@ui.Redirect("/login")`, its parent swallows the error, and a later component panics
- **THEN** the response has status 500

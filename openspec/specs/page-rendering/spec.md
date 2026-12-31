# page-rendering Specification

## Purpose

Renders views to HTML on the server, safely escaped, with the information the
browser needs to make the page interactive, and serves pages over HTTP.

## Requirements

### Requirement: Render context
Every render SHALL have its own render context, carried in the
`context.Context` that templ passes to every component, which gives access to
the request when rendering for HTTP. A signal SHALL be created with
`State(ctx, initial)` and belong to that render. Signals of one render SHALL
have distinct identities, assigned in order of creation.

#### Scenario: Two signals
- **WHEN** a component creates two signals from the same context
- **THEN** the rendered page lets the browser tell them apart

#### Scenario: Two renders
- **WHEN** the same page is rendered for two requests
- **THEN** a signal change in one browser does not affect the other

### Requirement: Escaping by context
Values SHALL be escaped for the place they are written to: `&`, `<` and `>`
in text; `&` and `"` in attribute values. Attribute values are always written
inside double quotes. Unescaped output SHALL be possible only through
`templ.Raw`; no function of the framework SHALL write an unescaped value.

#### Scenario: Attribute breakout
- **WHEN** `<a title={ t }>` is rendered with `t` holding `" onmouseover="x`
- **THEN** the output holds one `title` attribute and no `onmouseover` attribute

#### Scenario: Reactive value escaped
- **WHEN** `@Text(s.Get())` is rendered with `s` holding `<b>`
- **THEN** the output shows the text `<b>` and holds no `b` element

### Requirement: Unsafe URLs are neutralized
A server or reactive value written to a URL attribute SHALL be replaced on
the server by templ's URL sanitizer unless it is a relative URL or has a
scheme templ accepts. When the browser updates `href`, `src`, `action`,
`formaction`, `poster`, `ping`, `cite`, `data` or `xlink:href`, it SHALL
write `#` instead of a value that is not relative and does not have the
scheme `http`, `https`, `mailto` or `tel`.

#### Scenario: Script URL on the server
- **WHEN** `<a href={ u }>` is rendered with `u = "javascript:alert(1)"`
- **THEN** the output's `href` holds templ's replacement and no `javascript:` URL

#### Scenario: Relative URL
- **WHEN** `<a href={ u }>` is rendered with `u = "/posts/1"`
- **THEN** the output is `<a href="/posts/1">`

#### Scenario: Script URL in the browser
- **WHEN** a reactive `href` changes to `javascript:alert(1)`
- **THEN** the browser sets the attribute to `#`

### Requirement: Bindings in the HTML
For each reactive value, reactive attribute and event handler, the HTML SHALL
carry the rendered initial value, a reference to the expression's JavaScript,
and the values the expression captured. In a `ui.Page` page or a shard
answer, a captured signal, derived value or form SHALL be written as a
reference to the render's signal table; elsewhere with its value, as before.
None of this SHALL be executable script, and none SHALL be able to end the
comment or attribute that holds it.

#### Scenario: Initial value without JavaScript
- **WHEN** a page with `@Text(count.Get())` is loaded with JavaScript disabled
- **THEN** the initial count is visible

#### Scenario: Hostile captured string
- **WHEN** a reactive expression captures a string holding `--><script>alert(1)</script>`
- **THEN** the HTML holds no `script` element from that string and the browser receives the string unchanged

#### Scenario: Hostile signal value
- **WHEN** a signal captured by a handler of a page holds `--><script>alert(1)</script>` and U+2028
- **THEN** the signal table holds no `-->`, `<` or `>` from that value, the HTML holds no `script` element from it, and the browser's signal holds the string unchanged

#### Scenario: Signal in a page binding
- **WHEN** a button's handler on a page captures the signal of identity 0 holding `3`
- **THEN** the button's marker holds `[0]` and the page's signal table holds `[0,"i","3"]` under `s`

#### Scenario: Static output
- **WHEN** a component with `@ui.Scripts()` and a counter is rendered through `ui.NewContext` into a string
- **THEN** its markers hold `[0,"i","0"]` as before this change, it holds no signal table, and served as a page it binds

### Requirement: Binding information named by reference
The attribute that announces a reactive attribute or a handler on an element
SHALL be named after the expression reference, with the kind and the bound
name in its value, so that its name never depends on the bound attribute's
name and the bound name keeps its letter case.

#### Scenario: Attribute name with capitals
- **WHEN** an SVG element has a reactive `viewBox`
- **THEN** the browser learns the name `viewBox` with its capital letter

#### Scenario: Bound name that templ would sanitize
- **WHEN** an element has a reactive `src`
- **THEN** only the `src` attribute itself goes through templ's URL sanitizing, and the binding works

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

### Requirement: Browser files
`ui.Assets()` SHALL return an HTTP handler, to be mounted at `/_templstack/`, that
serves the browser runtime and the JavaScript of every reactive expression
compiled into the program. `ui.Scripts()` SHALL be a component that renders
the script element loading them. Responses SHALL carry a validator so
unchanged files are not downloaded again.

#### Scenario: Page loads the runtime
- **WHEN** a page includes `@ui.Scripts()` and the handler is mounted
- **THEN** the browser loads the runtime from the runtime directory and the page becomes interactive

#### Scenario: Unchanged file
- **WHEN** the browser asks again with the validator it received
- **THEN** the response is 304 without a body

#### Scenario: Plain path
- **WHEN** `/_templstack/runtime.js` or another module is requested at its plain path
- **THEN** it is served with the body of the runtime directory, `Cache-Control: no-cache` and an ETag

#### Scenario: Page that loads the plain path
- **WHEN** a page's own script element loads `/_templstack/runtime.js` with the token and build attributes
- **THEN** the runtime starts from the plain path and binds the page, as before this change

### Requirement: Scoped signal identities
A signal created while a shard renders SHALL get an identity made of the
shard's place in the page and the signal's order inside the shard. A signal
created outside any shard SHALL keep an identity by order of creation in the
page. Two shards placed in one page SHALL never share a signal identity.

#### Scenario: Two instances of one shard
- **WHEN** a page places the same shard twice and each creates a signal
- **THEN** the two signals have different identities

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

### Requirement: Failing a render with a status
`ui.Fail(status)` SHALL be a component that, when rendered anywhere in a page,
layout, error page or shard placed in a page, or returned by a Go page
function, ends the render with that status. The render SHALL stop at any
depth, and nothing of the page SHALL be sent: the answer SHALL be the error
page for that status as the `routing` capability selects it.

#### Scenario: Guard in a nested component
- **WHEN** a component three levels below a page renders `@ui.Fail(403)`
- **THEN** the response has status 403, holds the nearest error page rendered with `status` 403, and none of the page's HTML

#### Scenario: Go page function
- **WHEN** a Go page function returns `ui.Fail(410)`
- **THEN** the response has status 410 and holds the error page rendered with `status` 410

#### Scenario: Swallowed error
- **WHEN** a component renders `@ui.Fail(403)` and its parent ignores the error templ returns
- **THEN** the response still has status 403 and none of the page's HTML

### Requirement: Accepted statuses
`ui.Fail` and `cx.Fail` SHALL accept every status from 400 to 599. Any other
status SHALL make the render or the call fail as an error: a 500, logged with
the refused status.

#### Scenario: Unregistered status
- **WHEN** a page renders `@ui.Fail(499)`
- **THEN** the response has status 499

#### Scenario: Status outside the range
- **WHEN** a page renders `@ui.Fail(302)` or `@ui.Fail(200)`
- **THEN** the response has status 500 and the log names the refused status

### Requirement: Precedence of outcomes
A redirect recorded by the render SHALL win over a failure with a status, and
a failure SHALL win over the status `ui.NotFound` set. Among failures the last
one recorded SHALL decide. A panic SHALL stay a 500.

#### Scenario: Not found, then failure
- **WHEN** a page renders `ui.NotFound(nil)` and later `@ui.Fail(403)`
- **THEN** the response has status 403 and holds the error page

#### Scenario: Failure, then redirect
- **WHEN** a component renders `@ui.Fail(401)`, its parent swallows the error, and a later component renders `@ui.Redirect("/login")`
- **THEN** the response is the redirect to `/login`

#### Scenario: Panic after failure
- **WHEN** a component renders `@ui.Fail(403)`, its parent swallows the error, and a later component panics
- **THEN** the response has status 500

### Requirement: A chosen status is not logged
A failure with a status from 400 to 599 SHALL NOT be logged, neither for the
page nor for an error page that failed by one; render errors and panics SHALL
be logged as before.

#### Scenario: Forbidden page
- **WHEN** a page renders `@ui.Fail(403)` and the error page renders
- **THEN** the log holds no entry for the request

### Requirement: Failing outside a route tree
A handler made with `ui.Page`, which has no error pages, SHALL answer a
failure with the plain answer of that status: its status text as Go's
`http.StatusText` gives it, or the number when there is none, as
`http.Error` writes it (`text/plain`, one line), without the page header and without any of the page.

#### Scenario: Plain answer
- **WHEN** a component served by `ui.Page` renders `@ui.Fail(503)`
- **THEN** the response has status 503, the text `Service Unavailable`, and no `X-Templstack-Page`

#### Scenario: Status without a text
- **WHEN** a component served by `ui.Page` renders `@ui.Fail(499)`
- **THEN** the response has status 499 and the text `499`

### Requirement: Page head from a component
`ui.Head()` SHALL be a component that a page, a layout or an error page
places anywhere, with children. In a page render it SHALL write nothing where
it stands; its children SHALL render with the render's context and be placed
in the document's head after the whole page has rendered. Values in the
children SHALL be escaped as anywhere else. Outside a page render (no page
handler around it) it SHALL write nothing and not fail.

#### Scenario: Title set by a page
- **WHEN** a page inside the root layout of `examples/page_head` renders `@ui.Head() { <title>{ t }</title> }` with `t` holding `First post`
- **THEN** the document's head holds `<title>First post</title>` and the body holds nothing from `ui.Head`

#### Scenario: Escaped value
- **WHEN** a page renders `@ui.Head() { <meta name="description" content={ d }/> }` with `d` holding `"><script>x</script>`
- **THEN** the head holds one `meta` element whose `content` is that text, and no `script` element from it

#### Scenario: Go page function
- **WHEN** a Go page function returns `ui.Wrap(ui.Head(), title)` with `title` rendering `<title>Report</title>`
- **THEN** the document's title is `Report`

#### Scenario: Component rendered alone
- **WHEN** a component holding `ui.Head` is rendered with templ outside a page handler
- **THEN** the output holds nothing from `ui.Head` and the render succeeds

### Requirement: What page head may hold
The content of `ui.Head` SHALL hold only `title` elements, `meta` elements
that the head digest leaves out, and `link` elements that the head digest
leaves out, with white space and comments between them, which SHALL be
dropped. Attribute values SHALL be classified after decoding character
references, as the browser reads them.

#### Scenario: Canonical and Open Graph accepted
- **WHEN** a page renders `@ui.Head()` with `<link rel="canonical" href="/posts/1"/>`, `<meta property="og:title" content="A"/>` and a comment
- **THEN** the head holds both elements, no comment from it, and the page's head digest equals that of the same page without `ui.Head`

### Requirement: Refused page head content
Any other content of `ui.Head` SHALL fail the render, answered as any failing
page (500, the error page), with an error naming it: an element the digest
counts, saying it counts toward the head digest and belongs in the layout's
head; another element, text, or an unclosed tag or comment, listing what is
allowed; a reactive value, saying the head does not update it.

#### Scenario: Stylesheet refused
- **WHEN** a page renders `@ui.Head() { <link rel="stylesheet" href="/a.css"/> }`
- **THEN** the response has status 500, the log names `<link rel="stylesheet"` and the head digest, and the error page is shown

#### Scenario: Script refused
- **WHEN** a page renders `@ui.Head() { <script src="/x.js"></script> }`
- **THEN** the render fails with an error naming `<script>`

#### Scenario: Body element refused
- **WHEN** a page renders `@ui.Head() { <div>x</div> }`
- **THEN** the render fails with an error naming `<div>` and listing title, descriptive meta and link

#### Scenario: Reactive attribute refused
- **WHEN** a page renders `@ui.Head() { <meta name="description" content={ s.Get() }/> }` with `s` a signal
- **THEN** the render fails with an error saying the head does not update a reactive value

#### Scenario: Behavior meta refused
- **WHEN** a page renders `@ui.Head() { <meta http-equiv="refresh" content="5"/> }`
- **THEN** the render fails with an error naming the `meta` element and the head digest

#### Scenario: Encoded stylesheet refused
- **WHEN** a page renders `@ui.Head() { <link rel="&#115;tylesheet" href="/a.css"/> }`
- **THEN** the render fails with an error naming the `link` element and the head digest

#### Scenario: Link with an event attribute refused
- **WHEN** a page renders `@ui.Head() { <link rel="canonical" href="/x" onload="go()"/> }`
- **THEN** the render fails with an error naming the `link` element and the head digest

### Requirement: Precedence in the page head
Each `ui.Head` SHALL be one block, in render order. A document SHALL hold at
most one `title` from the head and blocks: the last one rendered. A block
SHALL replace every earlier element with a key it holds and keep its own
repeated elements. A `title` or a descriptive `meta` written directly in the
head SHALL be the earliest block. A `link` written directly in the head
SHALL stay where it is.

#### Scenario: Page overrides the layout
- **WHEN** the root layout's head holds `@ui.Head() { <title>Site</title> }` before `{ children... }` and the page renders `@ui.Head() { <title>Post</title> }`
- **THEN** the document holds one `title`, `Post`

#### Scenario: Default kept
- **WHEN** the layout's `ui.Head` sets a `description` and the page's `ui.Head` sets only a `title`
- **THEN** the document holds the page's title and the layout's description

#### Scenario: Literal title in the layout
- **WHEN** the layout writes `<title>Site</title>` directly in its head and the page renders `@ui.Head() { <title>Post</title> }`
- **THEN** the document holds one `title`, `Post`

#### Scenario: Repeated property in one block
- **WHEN** the layout's block holds one `og:image` and the page's block holds two
- **THEN** the document holds the page's two `og:image` elements and not the layout's

#### Scenario: Nested layouts
- **WHEN** the root layout, the `posts` layout and the page each set a `title` with `ui.Head`
- **THEN** the document's title is the page's

### Requirement: Keys in the page head
The key of a `meta` element SHALL be its `name`, else its `property`, else
its `itemprop`, compared in ASCII lower case without surrounding white space.
The key of a `link` element SHALL be its `rel` tokens, compared the same way.

#### Scenario: Name in another case
- **WHEN** the layout's block holds `<meta name="Description" content="A"/>` and the page's block `<meta name="description" content="B"/>`
- **THEN** the document holds one description, `B`

#### Scenario: Property and name differ
- **WHEN** the layout's block holds `<meta property="og:title" content="A"/>` and the page's block `<meta name="title" content="B"/>`
- **THEN** the document holds both elements

### Requirement: Head region
When a page render placed `ui.Scripts` or `ui.Head`, the server SHALL write
the head's `title` and descriptive `meta` elements, merged with the blocks of
`ui.Head` by precedence, as one region at the end of the head, between two
marker comments that carry the render's token; the elements SHALL NOT remain
at their former places. The region SHALL NOT change the head digest. A page
render with neither SHALL be written unchanged.

#### Scenario: Region at the end of the head
- **WHEN** the home page of `examples/page_head` is rendered
- **THEN** the head ends with a start marker, `<title>Page head</title>`, the root layout's description `meta` and an end marker, both markers carrying the token the script element announces, and the head holds no other `title`

#### Scenario: Digest unchanged
- **WHEN** two pages of one layout set different titles and descriptions with `ui.Head`
- **THEN** their head digests are equal

#### Scenario: Plain render unchanged
- **WHEN** a page whose head has neither `ui.Scripts` nor `ui.Head` is rendered
- **THEN** its output equals the output without this feature

### Requirement: Template content in the head
The content of a `template` in the head SHALL NOT be read as head elements:
it SHALL stay in the template and count toward the head digest as written.

#### Scenario: Title inside a template
- **WHEN** a layout's head holds `<template><title>In</title></template>` and `<title>Out</title>`
- **THEN** the region holds `<title>Out</title>` only and the template keeps its title

### Requirement: Page head needs a readable head
When `ui.Head` was used and the document has no head element before its
body, or a head the server cannot read (an unclosed comment, tag or raw
text, or text other than white space in the head), the render SHALL fail with an error
saying so. Without `ui.Head`, such a document SHALL render as before.

#### Scenario: Unreadable head
- **WHEN** a layout's head holds an unclosed comment and the page renders `@ui.Head() { <title>x</title> }`
- **THEN** the render fails with an error saying the head cannot be read

#### Scenario: Text in the head
- **WHEN** a layout writes text in its head and the page renders `@ui.Head() { <title>x</title> }`
- **THEN** the render fails with an error saying the head cannot be read

#### Scenario: No head element
- **WHEN** a `bare` page without a head element renders `@ui.Head() { <title>x</title> }`
- **THEN** the render fails with an error saying the document has no head element

### Requirement: Where page head is refused
`ui.Head` inside a shard SHALL fail the render, in a page render and in a
shard request alike, with an error saying a shard cannot change the head.
`ui.Head` inside the children of another `ui.Head` SHALL fail the render.

#### Scenario: Shard in a page
- **WHEN** a shard placed in a page renders `@ui.Head() { <title>x</title> }`
- **THEN** the page render fails with an error saying a shard cannot change the head

#### Scenario: Shard request
- **WHEN** a shard request renders a shard component that holds `ui.Head`
- **THEN** the shard response is a failure and holds none of the content

#### Scenario: Nested
- **WHEN** a page renders `@ui.Head() { @ui.Head() { <title>x</title> } }`
- **THEN** the render fails with an error naming `ui.Head` inside `ui.Head`

### Requirement: Page head of error pages
An error page SHALL set its head with `ui.Head` as a page does. The blocks of
a page that failed or named no page SHALL NOT reach the error page's
document.

#### Scenario: Not-found title
- **WHEN** a path names no page and the error page renders `@ui.Head() { <title>Not found</title> }`
- **THEN** the 404 response's title is `Not found`

#### Scenario: Failed page's title dropped
- **WHEN** a page renders `@ui.Head() { <title>Post</title> }` and then fails
- **THEN** the 500 response's error page holds no `Post` title

### Requirement: The render's request is the one middleware handed on
A page render SHALL derive its render context from the request that reaches
the page handler, so the values a wrapper around it put in the request's
context SHALL be in the `ctx` of every component and in the request
`ui.Request(ctx)` returns. This SHALL hold for the route tree's middleware
and for any handler a program wraps around `ui.Page` or `Handler()`.

#### Scenario: Wrapper around ui.Page
- **WHEN** a program serves `auth(ui.Page(page))` and `auth` hands on a request whose context holds `u` under its key
- **THEN** a component of the page reads `u` from `ctx`, and `ui.Request(ctx).Context()` holds it too

#### Scenario: Render outside HTTP
- **WHEN** a component is rendered with `ui.NewContext(context.Background())`
- **THEN** `ui.Request(ctx)` is nil and no value of a middleware is present

### Requirement: Registering the error hook
`ui.OnError(hook)` SHALL make `hook` the program's one error hook. A second
registration SHALL panic with a message that names `ui.OnError`, and so SHALL
a nil hook. Registration SHALL be safe for concurrent use with requests that
are being served.

#### Scenario: One hook
- **WHEN** a program calls `ui.OnError(report)` once and a page panics
- **THEN** `report` is called once for that request

#### Scenario: Second registration
- **WHEN** a program calls `ui.OnError` a second time
- **THEN** the call panics and the message names `ui.OnError`

#### Scenario: Nil hook
- **WHEN** a program calls `ui.OnError(nil)`
- **THEN** the call panics

### Requirement: Page failures reach the error hook
The error hook SHALL be told of every failure the framework logs at level
error for a page request, once per log line and in the order of the log: a
page, layout or Go page function that returns an error or panics (kind
`page`), an error page or a layout around it that returns an error or panics
(kind `error page`), a refused redirect destination, and a status outside
400 to 599 given to `ui.Fail`. The log SHALL hold the same lines with and
without a hook.

#### Scenario: Panicking page
- **WHEN** a page's component panics with `boom` and the error page renders with 500
- **THEN** the hook is told once, with kind `page`, an empty name, status 500 and the panic value `boom`

#### Scenario: Failing page and failing error page
- **WHEN** a page returns an error, its nearest error page panics, and the next error page up renders
- **THEN** the hook is told twice, first with kind `page`, then with kind `error page`, both with status 500

#### Scenario: Refused destination
- **WHEN** a page renders `@ui.Redirect("//evil.example")`
- **THEN** the answer is 500 and the hook is told once, with kind `page`, status 500 and an error that names the destination

### Requirement: Answers the application chose are not failures
The error hook SHALL NOT be told of a redirect, a status chosen with
`ui.Fail`, `ui.NotFound`, a path that names no page, an error page passed
over because it failed with a chosen status, a render that returns the
context's error once the request's context is done, or a redirect destination
refused for its length alone, which is answered 414 and not logged.

#### Scenario: Chosen status
- **WHEN** a layout renders `@ui.Fail(403)` and the error page renders with 403
- **THEN** the hook is not told

#### Scenario: Redirect
- **WHEN** a page renders `@ui.Redirect("/signin")`
- **THEN** the hook is not told

#### Scenario: Client gone during the render
- **WHEN** the client goes away while a page renders and the page returns the context's error
- **THEN** the hook is not told, the failure is logged at debug level, and no error page is tried

#### Scenario: Unknown path
- **WHEN** a path that names no page is requested and the error page renders with 404
- **THEN** the hook is not told

#### Scenario: Destination made too long by the visitor
- **WHEN** a guard redirects to `/signin?next=` followed by a request URI of 4100 bytes
- **THEN** the answer is 414 without `Location`, nothing is logged and the hook is not told

### Requirement: What a failure holds
A failure SHALL hold its kind (`page`, `error page`, `procedure`, `shard`,
`stream`, `resource`, `form`, `event`, `middleware` or `live`), the name of
the procedure, shard, stream, resource, form or event (empty
otherwise), the status of the answer (for a failure of a function whose
request's context ended, the status `A page render that fails with its
context ended`, `resources`, `single-flight` and `procedures` name, also
where nothing is answered), the
error as the log writes it, the value of a panic (none for an error), and a
panic's stack as the log writes it: one function and file:line per frame,
without argument values (empty for an error). An error carried by a panic
SHALL be reachable from the failure's error with `errors.Is` and `errors.As`.

#### Scenario: Panic with an error value
- **WHEN** a page panics with `context.DeadlineExceeded`
- **THEN** `errors.Is(f.Err, context.DeadlineExceeded)` is true, `f.Panic` is that error and `f.Stack` names the panicking function

#### Scenario: No argument values in the stack
- **WHEN** a Go page function called with the path value `secret` panics
- **THEN** neither the stack of the failure nor the log contains `secret`

#### Scenario: Panic in an Effect's value
- **WHEN** the value expression of an `Effect` panics while the page renders
- **THEN** the failure's error names the binding and the value, and its panic value and stack are empty

#### Scenario: Error, not a panic
- **WHEN** a component returns an error
- **THEN** the failure's panic value is none and its stack is empty

### Requirement: The error hook runs after the answer
The error hook SHALL be called after the whole answer is written, before the
framework's outermost handler (`Assets`, a page, a route's middleware chain,
a path rule's redirect) returns, with the request at the place of the
failure. It SHALL receive no means to write the answer, and the answer
(status, headers and body) SHALL be the same with and without a hook. The
hook MAY be called by several requests at the same time.

#### Scenario: Answer complete before the hook
- **WHEN** a page fails and the hook records the response writer's state when it is called
- **THEN** the status and the whole body of the error page were already written

#### Scenario: Same answer with and without a hook
- **WHEN** the same failing page is requested once without a hook and once with one
- **THEN** both answers have the same status, headers and body

#### Scenario: Values from middleware
- **WHEN** a handler around the page puts a request ID in the request's context and the page fails
- **THEN** the hook reads that request ID from `r.Context()`

#### Scenario: No cookie from the hook
- **WHEN** the hook calls `ui.SetCookie` with the request's context
- **THEN** the call panics, the panic is logged as the hook's, and the answer carries no `Set-Cookie`

### Requirement: A failing error hook
A panic in the error hook SHALL be recovered and logged once with its value
and stack, SHALL NOT be reported to the hook, and SHALL NOT change the
answer. A later failure of the same request SHALL still be reported.

#### Scenario: Hook panics
- **WHEN** the hook panics while it is told of a failed page
- **THEN** the client receives the error page with 500 and the log names the hook's panic

#### Scenario: Two failures, first report panics
- **WHEN** a page and its error page fail and the hook panics on the first report
- **THEN** the hook is still called for the second

### Requirement: Compressed framework files
A `GET` or `HEAD` of a runtime module, `exprs.js`, `pages.js` or the
stylesheet, at any of their paths, whose `Accept-Encoding` names `gzip` or
`*` with a weight other than 0, SHALL be answered gzip-compressed with
`Content-Encoding: gzip` and the compressed length, when that is shorter
than the file. Its ETag SHALL be the SHA-256 of the compressed bytes. Every
answer of these files SHALL carry `Vary: Accept-Encoding`.

The framework SHALL compress each of its files at most once, when it is
first asked for with gzip, and SHALL run at most one compression at a time
in the whole program; requests for other files not yet compressed wait their
turn, and the compressed bytes and ETags are those of a compression run
alone. The runtime's modules SHALL be served from the program's own embedded
bytes: the program keeps no uncompressed copy of them on the heap, only
their compressed copies.

#### Scenario: Browser accepts gzip
- **WHEN** `/_templstack/runtime-HASH/runtime.js` is requested with `Accept-Encoding: gzip, deflate, br`
- **THEN** the body is the served `runtime.js` gzip-compressed, with `Content-Encoding: gzip`, `Vary: Accept-Encoding` and `Content-Length` of the compressed body

#### Scenario: Gzip refused
- **WHEN** the same file is requested with `Accept-Encoding: gzip;q=0` or without the header
- **THEN** the body is the file as is, with `Vary: Accept-Encoding` and no `Content-Encoding`

#### Scenario: ETag of the compressed bytes
- **WHEN** the file is served compressed
- **THEN** its ETag is the quoted hexadecimal SHA-256 of the compressed body, and differs from the uncompressed answer's

#### Scenario: Revalidation of the compressed file
- **WHEN** `/_templstack/runtime.js` is requested with gzip accepted and `If-None-Match` holding the compressed answer's ETag
- **THEN** the answer is 304

#### Scenario: Both validators listed
- **WHEN** the file is requested with `If-None-Match` listing the ETags of both answers, once with gzip accepted and once without
- **THEN** both answers are 304

#### Scenario: Validator of the other encoding
- **WHEN** the file is requested without gzip and `If-None-Match` holds only the compressed answer's ETag
- **THEN** the answer is 200 with the file as is

#### Scenario: HEAD
- **WHEN** the file is requested with `HEAD` and gzip accepted
- **THEN** the headers are those of the compressed `GET`, without a body

#### Scenario: Range
- **WHEN** the file is requested with gzip accepted and `Range: bytes=0-9`
- **THEN** the answer is 206 with the first ten bytes of the compressed body

#### Scenario: Tiny file
- **WHEN** `pages.js` is `export default null;` and is requested with gzip accepted
- **THEN** it is sent uncompressed, as gzip would make it longer

#### Scenario: Stylesheet
- **WHEN** `/_templstack/styles-HASH.css` is requested with gzip accepted
- **THEN** it is sent gzip-compressed with the immutable cache header

#### Scenario: Worker files
- **WHEN** `/_templstack/serviceWorker.js` or `/_templstack/serviceWorkerBuild.js` is requested with gzip accepted
- **THEN** it is sent uncompressed, as before this change

#### Scenario: Every module asked for at once
- **WHEN** every module that has a compressed copy is requested twice with gzip accepted, all requests at the same time, none compressed before
- **THEN** no two compressions run at a time, each module is compressed once, both answers for a module are equal, and each is a 200 whose body decompresses to the module, with the ETag a compression of that module alone gives

#### Scenario: Bytes of a compression run alone
- **WHEN** every module, an empty file, a file of one byte, 100 KiB of noise, a text of 1 MiB and a short text after it are compressed one after another
- **THEN** each compressed copy is byte for byte what a gzip writer of its own writes at the best level, with the SHA-256 of those bytes as its ETag, and a file that this would not shorten has none

#### Scenario: No uncompressed copy kept
- **WHEN** every module has been sent as it is and with gzip accepted, and the start-up import graph has been read
- **THEN** what stays on the heap for the modules is their compressed copies, no copy of their content

#### Scenario: Answers as from bytes held in memory
- **WHEN** each module is requested without gzip with `GET` and `HEAD`, whole, by ranges, with `If-Range`, `If-None-Match` and `If-Match`
- **THEN** status, headers and body are those `http.ServeContent` gives for the module's bytes held in memory, the ETag being the SHA-256 of the embedded file, but that a refused precondition or range carries `Cache-Control: no-store` ("Every failure answer is no-store" of `routing`) (`ui` `TestEmbeddedAssetsAnswerAsHeldBytes`)

### Requirement: Runtime directory named by content
`ui.Assets()` SHALL also serve every runtime module, `exprs.js` and
`pages.js` at `/_templstack/runtime-HASH/NAME`, HASH being 24 hexadecimal
digits over the embedded modules, the same in every mode. A module SHALL be
cached for a year (immutable); `exprs.js` and `pages.js` SHALL be those of
the plain path, `no-cache`; `exprs-X.js` and `pages-X.js` SHALL be those
files when X starts the SHA-256 of the bytes sent, cached like a module,
else 404 with `no-store`.

#### Scenario: Module in the directory
- **WHEN** `/_templstack/runtime-HASH/dom.js` is requested with the current HASH
- **THEN** the answer is the served `dom.js` with the immutable cache header and an ETag

#### Scenario: Expressions in the directory
- **WHEN** `/_templstack/runtime-HASH/exprs.js` is requested
- **THEN** the answer equals that of `/_templstack/exprs.js` through the same handler, with `Cache-Control: no-cache`

#### Scenario: Expressions by their content name
- **WHEN** `/_templstack/runtime-HASH/exprs-X.js` is requested, X naming the handler's `exprs.js`
- **THEN** the answer is that file with the immutable cache header, and the SHA-256 of its decoded body starts with X

#### Scenario: Name of other content
- **WHEN** `exprs-X.js` is requested with an X of an older table, of another tree, in upper case, of 23 or 25 digits, or spelled with a percent-escape
- **THEN** the answer is 404 with `Cache-Control: no-store` and no ETag

#### Scenario: Table registered while requests arrive
- **WHEN** tables are registered while `exprs-X.js` is requested under names read from earlier and later tables
- **THEN** every 200 answer carries the bytes whose SHA-256 starts with the X it was asked for

#### Scenario: Same runtime, new build
- **WHEN** a program is rebuilt with other Go code or another expression table and the same framework version
- **THEN** HASH stays the same and the build value changes

#### Scenario: Development mode
- **WHEN** the same program runs with `TEMPLSTACK_DEV=1`
- **THEN** HASH and the served module bodies equal those of production mode

#### Scenario: Second visit
- **WHEN** a browser loads a page of the program a second time, the runtime and the build unchanged
- **THEN** it sends no request for a runtime module, `exprs.js` or `pages.js`

### Requirement: Missing hashed names are never cached
A request below `/_templstack/` that names another runtime HASH, a deeper
path or an unknown name in the runtime directory (an unknown code or view
name, a file the runtime lacks), or a stylesheet hash that is not the current
one, SHALL be answered 404 with `Cache-Control: no-store`, so no cache keeps
the 404 of a name a newer server will serve. The body is `http.NotFound`'s,
and that 404 SHALL carry no `X-Templstack-Page`: the same status, body and
headers as the 404 of a guard's `ui.ErrorPage(w, r, 404)` for an existing
code or view module (routing, "A refused name answers as an unknown name"). The
one exception is the runtime's reserved build probe name, `code-` and 24 zeros
in the current runtime directory, which no module has: for every method, before
any lookup and any middleware, it SHALL be answered 404 with `Cache-Control:
no-store` and the server's build in `X-Templstack-Page`, as a page answer
carries it (browser-runtime, "A start-up module that fails to load reloads
once"). The same name in another runtime's directory, or spelled with an
escape, is an unknown name like any other. The runtime SHALL ask for exactly
that name.

#### Scenario: Old or future runtime
- **WHEN** a request names a HASH that is not the current runtime's
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: Unknown name in the directory
- **WHEN** `/_templstack/runtime-HASH/none.js` or `/_templstack/runtime-HASH/a/dom.js` is requested with the current HASH
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: Old stylesheet
- **WHEN** a request names a stylesheet hash that is not the current one
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: The 404 names the build
- **WHEN** a `GET` and a `HEAD` ask for the reserved probe name in the current runtime directory, for another code name, a view name, `none.js` and the stylesheet of another build, for a code module of another runtime's directory, for the probe name under another runtime's HASH and spelled with `%2E`, and for a missing or escaped file of a `ui.Files` set
- **THEN** every answer is 404 with `Cache-Control: no-store`, and `X-Templstack-Page` holds the server's build on the probe name alone (`ui` `TestOnlyTheBuildProbeNamesTheBuild`)

#### Scenario: The probe answers every method
- **WHEN** the reserved probe name is requested with `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `OPTIONS` or `PATCH`
- **THEN** each answer is 404 with `Cache-Control: no-store`, the server's build in `X-Templstack-Page` and no `Allow` (`ui` `TestBuildProbeAnswersEveryMethodAlike`)

#### Scenario: The runtime asks for the reserved name
- **WHEN** `browser/code.js` is read
- **THEN** it declares `buildProbe` as the name the server reserves (`ui` `TestBuildProbeNameIsTheRuntimes`)

### Requirement: The script element names the runtime directory
The script element of `ui.Scripts()` SHALL load
`/_templstack/runtime-HASH/runtime.js`, with the current HASH, in every mode.
Its other attributes SHALL stay as they are.

#### Scenario: Script element
- **WHEN** a page with `@ui.Scripts()` is rendered
- **THEN** its script element starts with `<script type="module" src="/_templstack/runtime-HASH/runtime.js"`

#### Scenario: Token found
- **WHEN** the runtime loaded from the directory starts on a page with a token
- **THEN** it reads the token from its own script element and binds the page

#### Scenario: Runtime of another version missing
- **WHEN** a page's script element names a HASH the server does not serve, and its runtime cannot load
- **THEN** the page stays plain HTML, its links load documents, and the next document load gets the served runtime

### Requirement: Preload links for the start-up modules
For a request without `X-Templstack-Navigate: 1`, `ui.Scripts()` SHALL
write before its script element a `modulepreload` link in the runtime
directory per start-up module but `runtime.js` (the static imports of
`runtime.js`, then the navigation module's graph, breadth-first), then one
each for `exprs.js` and `pages.js` under the names the page loads them by.
Each link SHALL carry the render's nonce, if any, and no `crossorigin`.

#### Scenario: Links of a page
- **WHEN** a page with `@ui.Scripts()` is rendered for a request without `X-Templstack-Navigate: 1`
- **THEN** one preload link per module of the start-up graph but `runtime.js` precedes the script element, each in the runtime directory, among them `dom.js` and `navigate.js`, then `exprs-X.js` and `pages-X.js`, and no link to the plain `exprs.js` or `pages.js`

#### Scenario: Modules not preloaded
- **WHEN** the same page is rendered, in any mode
- **THEN** no link names `runtime.js`, `dev.js`, `debug.js`, `workerRegister.js`, `workerCache.js` or `workerRemove.js`

#### Scenario: Nonce
- **WHEN** the page is rendered with a templ nonce
- **THEN** every preload link carries the same `nonce` attribute as the script element

#### Scenario: Strict policy
- **WHEN** the page is served under `script-src 'nonce-N' 'strict-dynamic'`
- **THEN** the browser fetches every preloaded module without a policy violation

#### Scenario: Head digest
- **WHEN** two pages of one build differ only in their preload links' nonces
- **THEN** their head digests are equal

#### Scenario: Preload and import are one request
- **WHEN** a browser with an empty cache loads a page with its preload links
- **THEN** the server gets one request for `exprs-X.js` and one for `pages-X.js`

### Requirement: Navigation answers leave out the preload links
`ui.Scripts()` SHALL write no preload link when the request carries
`X-Templstack-Navigate: 1`, a prefetch included: the runtime that asked has
its modules loaded. The rest of the page, the head digest included, SHALL be
the same as in the answer to a document load. A page answer to GET or HEAD,
an error page included, SHALL carry `Vary: X-Templstack-Navigate`, once.

#### Scenario: Navigation in place
- **WHEN** a page is requested with `X-Templstack-Navigate: 1`, with or without `X-Templstack-Prefetch: 1`
- **THEN** the answer holds no preload link, and its script element and head digest are those of the document answer

#### Scenario: Document load
- **WHEN** the same page is requested without the header
- **THEN** its preload links are written as before

#### Scenario: Vary
- **WHEN** a page, or an error page, is answered to GET, and a middleware set `Vary: Cookie` before
- **THEN** `Vary` holds `Cookie` and `X-Templstack-Navigate`, the latter once

### Requirement: Preload list follows the import graph
The preload list SHALL be computed once from the import and
re-export statements of the embedded modules, ignoring comments, starting
at `runtime.js` and the modules its start-up imports by name. Outside
development mode and without a service worker, a page SHALL request at
start exactly `runtime.js`, the classic script `recover.js` and the
preloaded modules.

#### Scenario: Module added to the graph
- **WHEN** a framework change adds a static import of a new embedded module to `bind.js`
- **THEN** the new module appears in the preload links without another change

#### Scenario: Import in a comment
- **WHEN** a module holds the comment line `// import { x } from "./ghost.js";`
- **THEN** no link names `ghost.js`

#### Scenario: Loaded equals preloaded
- **WHEN** a page is loaded in a browser outside development mode and without a service worker
- **THEN** the files it requests at start in the runtime directory are `runtime.js`, `recover.js` and the preloaded modules, none more and none fewer

#### Scenario: Development mode or a worker
- **WHEN** the page is in development mode or under a service worker
- **THEN** it also loads `dev.js` or `workerRegister.js`, which are not preloaded

### Requirement: One signal table per page or shard answer
A page that `ui.Page` renders, whose markers captured a signal, derived value
or form, or whose shards created a signal with `State`, SHALL hold one signal
table, a comment `ts= TOKEN TABLE` with the render's token, just before the
body's real end tag (else before `</html>`, else at the end). A shard answer
SHALL end with its own. A render that captured none and created no signal in
a shard SHALL write none.

#### Scenario: Counter page
- **WHEN** the counter page is rendered
- **THEN** it holds exactly one `<!--ts= TOKEN` comment, with the page's token, directly before `</body>`

#### Scenario: Page without captures
- **WHEN** a page whose markers capture no signal, derived value or form, and that places no shard creating a signal, is rendered
- **THEN** it holds no signal table and its bytes are those of today

#### Scenario: Page signal no marker captures
- **WHEN** a page outside every shard creates `State(ctx, 1)` that no marker captures
- **THEN** its table has no entry for that signal

#### Scenario: Body end tag in raw text
- **WHEN** a `script`, a `textarea` or a `noscript` element after the body's content holds the text `</body>`
- **THEN** the table stands before the body's real end tag

#### Scenario: Body end tag the search cannot see
- **WHEN** an author writes `</body>` as text inside a `plaintext` element and no real body end tag follows
- **THEN** the browser receives the table as text, no marker that refers to it binds, and one console error says the signal table is missing

### Requirement: Each value written once per render
A signal, derived value or form SHALL have one entry in its render's
table, whatever the number of markers that capture it, so the size of a
page or answer grows with the number of markers plus the size of these
values, not with their product.

#### Scenario: Rows captured by every row
- **WHEN** the rows shard of `examples/form_rows` renders 1000 rows whose buttons each capture the rows' signal and the form
- **THEN** the rows' value and the form's errors occur once in the answer, which is under 4 MB where it was 130 MB, and the handler takes under 2 seconds

#### Scenario: Failing rows
- **WHEN** a submission of 50 rows of `examples/form_rows` fails with an error on every row
- **THEN** the form's error map occurs once in the 422 page, which is under 300 KB where it was 2 MB

#### Scenario: Linear size
- **WHEN** a page render writes N handler markers that capture one signal whose encoded value has S bytes
- **THEN** doubling N adds less than N times the size of one marker without its value, and doubling S adds less than 2S bytes

### Requirement: The table holds the value the render first wrote
A table entry SHALL hold the signal's value, or the form's errors, as they
were when the render wrote the first marker capturing it. A `Set` or a
change in place later in the render SHALL NOT change the entry; content
rendered after it shows the new value as rendered text.

#### Scenario: Set between two markers
- **WHEN** a page writes a reactive text of `n` holding `1`, calls `n.Set(2)`, and writes a second reactive text of `n`
- **THEN** the table holds `1`, the second text shows `2` as rendered, and the browser's `n` starts at `1` without rewriting either text

#### Scenario: Marker of a discarded fallback
- **WHEN** a shard rendered again places a deferred shard whose fallback captures a signal no other marker captures
- **THEN** the answer's table holds no entry for that signal

### Requirement: Uncaptured shard state in the table
A signal created with `State` in a shard scope that no marker captures SHALL
have an entry after those of the captured values, holding the value it has
when the render ends. One created while the render writes into nothing (a
discarded fallback) SHALL have none.

#### Scenario: Uncaptured state set during the render
- **WHEN** a shard creates `n := State(ctx, 1)`, no marker captures it, and the render calls `n.Set(2)`
- **THEN** the table's last entry holds `n` with `2`

#### Scenario: State of a discarded fallback
- **WHEN** a shard rendered again places a deferred shard whose fallback creates a signal no marker captures
- **THEN** the answer's table holds no entry for that signal

### Requirement: Identities of the page region
A signal or derived value created in the page region SHALL get the identity
`"0:N"`, N its order in the region, and a shard placed in the region the
instance `"0.M"`; the identities outside the region SHALL NOT depend on
what the region creates. The region SHALL NOT be a shard: its signals take
any type, are not held for shard requests, and may be URL state or
snapshots.

#### Scenario: Layout identities apart from the page
- **WHEN** two pages of one layout create 1 and 30 signals, and the layout creates one after `{ children... }`
- **THEN** the layout's signal has the same identity on both pages, and the pages' signals are `"0:0"`, `"0:1"`, ...

#### Scenario: A shard in the region
- **WHEN** a page inside a layout places a shard
- **THEN** its instance is `"0.1"` and its signals `"0.1:N"`

### Requirement: The page region
The generated route handler SHALL render every page and error page inside
`ui.PageRegion`, which writes `<!--ts& TOKEN page-->` before the page's output
and `<!--/ts& TOKEN-->` after it: inside its layouts, or, when it has none,
inside the framework's default document. Visitor text cannot form the
comments, and markup without the render's token is not a region.

#### Scenario: Region around the page
- **WHEN** a page inside the root layout is rendered
- **THEN** its output stands between the two region comments of the render's token

#### Scenario: A page that writes the document
- **WHEN** a page without layouts is rendered, and it writes no document of its own
- **THEN** the document starts with the default document's `<!DOCTYPE html>` and the page's output stands between the region comments in `<body>`

### Requirement: The frame digest
A page with exactly one region SHALL announce on the framework's script
element `data-templstack-frame`, 128 bits of SHA-256 in hex over the bytes
before the head, the body outside the region and the layouts' entries of
the signal table, without the render's token and nonce. A page whose
layouts place their children twice or not at all SHALL announce none.

#### Scenario: Children twice or not at all
- **WHEN** a layout places `{ children... }` twice or not at all
- **THEN** the page announces no frame digest

### Requirement: What the frame digest tells apart
Two renders whose layouts' output is the same SHALL announce the same frame
digest, whatever their regions hold. Any difference in the layouts' output,
the html or body attributes or the layouts' signal values SHALL give another,
save what capability `client-navigation` leaves out of the frame as the
browser keeps it current. The head digest SHALL NOT change because of the
frame.

#### Scenario: Frame digest equal
- **WHEN** two pages of one layout chain are rendered with the same data, with other content, size and identities in their regions
- **THEN** they announce the same frame digest

#### Scenario: Frame digest differs
- **WHEN** a layout's nav item, a text read from the session, an `aria-current` computed from the path, a signal's initial value, a marker's capture, or the `<body>` or `<html>` attributes differ
- **THEN** the frame digests differ

### Requirement: Frame digest sections
The frame digest SHALL hash each of its parts (before the head, between the
head and the region, after the region, the layouts' table entries) after
its length, so no content can stand for a boundary between them.

#### Scenario: Boundary moved
- **WHEN** two documents hold the same bytes outside their regions, split differently around them
- **THEN** their frame digests differ

### Requirement: Pages name the code files by their content
In a render for a request whose handler serves `exprs.js` and `pages.js` (a
tree's handler, or any handler without trees), the script element SHALL
end with `data-templstack-exprs="exprs-X.js"` and
`data-templstack-pages="pages-Y.js"`, the content names of those files.
Elsewhere it SHALL carry neither, and the links SHALL name the plain files.

#### Scenario: Page of a program
- **WHEN** a page with `@ui.Scripts()` is rendered, in any mode
- **THEN** its script element names the current files by their content, and a navigation answer keeps the attributes and the head digest

#### Scenario: Equal on every page of a build
- **WHEN** two pages of one layout chain whose regions differ are rendered
- **THEN** both carry the same attributes, and their head and frame digests are equal

#### Scenario: Page outside the tree's handler
- **WHEN** a `ui.Page` mounted outside every tree's handler, or a render without a request, writes `@ui.Scripts()`
- **THEN** the script element carries neither attribute and the links name `runtime-HASH/exprs.js` and `runtime-HASH/pages.js`

### Requirement: The default document
`ui.Document` SHALL write, around its children, `<!DOCTYPE html><html lang="en-US"><head>`,
`<meta charset="utf-8">`, `<meta name="viewport" content="width=device-width,
initial-scale=1">`, `ui.Styles()` only in a program with a stylesheet, then
`ui.Scripts()`, `</head><body>`, the children and `</body></html>`, with no line
breaks and no title. The `lang` SHALL be `en-US` until `ui.Lang(tag)` sets
another tag, and `ui.Lang("")` SHALL restore the default: the document is never
written without a `lang`. A tag SHALL be of the form of a BCP 47 language tag:
subtags of 1 to 8 ASCII letters or digits joined by single hyphens, at most 35
characters in all; nothing else is checked and no registry is read. `ui.Lang`
SHALL panic at the call, naming the tag, with `ui.Lang: "TAG" is not a BCP 47
language tag: subtags of 1 to 8 letters or digits joined by hyphens, at most
35 characters`, and the document SHALL keep its earlier language. The language
is one for the whole application and only for pages in the default document: a
page under a layout of its own SHALL be written as before, the layout writing
its own `html` element. The head region, the head digest and the frame digest
SHALL work as under a layout, and not depend on the title or the page's
content; the frame digest SHALL change with `ui.Lang`, the head digest SHALL
NOT. A page whose route is `csr=false` SHALL have no script element, no preload
link and no head or frame attribute in it.

#### Scenario: The document of a page
- **WHEN** a page without layouts sets its title with `ui.Head`, on a document load and on a server navigation
- **THEN** the head holds the charset, the viewport and the runtime's modules, the head region holds the title, the page stands in a region in `<body>`, and a navigation's head carries the script element instead of the preload links; the document starts `<!DOCTYPE html><html lang="en-US"><head>`

#### Scenario: The digests do not depend on the page
- **WHEN** two pages without layouts have another title and another content
- **THEN** their head digests and frame digests are equal

#### Scenario: A program with a stylesheet
- **WHEN** the program has a stylesheet
- **THEN** its link stands after the viewport and before the runtime's preload links

#### Scenario: A page that renders no runtime
- **WHEN** a `csr=false` page without layouts is requested
- **THEN** the answer starts with the default document and holds no `<script` and no `modulepreload`

#### Scenario: Another language
- **WHEN** the program calls `ui.Lang("pt-BR")`
- **THEN** the document starts `<!DOCTYPE html><html lang="pt-BR"><head>` and is otherwise the same as with the default

#### Scenario: The default restored
- **WHEN** `ui.Lang("pt-BR")` is called and then `ui.Lang("")`
- **THEN** the document is as it was before the first call, with `lang="en-US"`

#### Scenario: A tag outside the form
- **WHEN** `ui.Lang` is called with `" "`, `"pt_BR"`, `"pt--BR"`, `"-pt"`, `"pt-"`, `"pt BR"`, `"\"><x"`, `"pt-é"`, a subtag of nine characters or a tag of 36 characters
- **THEN** each call panics with a message that names the tag quoted, and `en`, `pt-BR`, `zh-Hant-TW`, `de-CH-1996`, `x-private`, `en-US-x-twain`, `es-419` and a tag of 35 characters are accepted

#### Scenario: A page under a layout of its own
- **WHEN** `ui.Lang("pt-BR")` is called and a page under a root layout that writes its own `html` element is requested, and a page without layouts too
- **THEN** the layout's page is written as before the call, without a `lang`; the other page's `html` element carries `lang="pt-BR"`, its head digest is the one it had before the call, and its frame digest is another

### Requirement: Pages do not write the document
Children of `ui.Document` whose output starts, after white space and
comments (the page region's start comment among them), with a doctype or an
`html`, `head` or `body` element, in any case, SHALL fail the render with
`pages do not write the document: the root layout or the framework's default
document writes it; remove <!DOCTYPE>, <html>, <head> and <body> and set the
title with ui.Head`, and nothing is written. Any other output, an empty one,
`<htmlx>`, `<header>`, `<bodyx>` and a doctype inside a comment included, SHALL
be written as it is. A page that fails so answers 500 with the error page,
which renders in the default document, once.

#### Scenario: A document in the children
- **WHEN** the children are `<!DOCTYPE html><html>...`, ` <!doctype html>`, `<HTML lang=en>`, `<!-- x --> <html>`, `<html>`, `<head><title>t</title></head>`, `<!-- x -->\n<BODY class=x>`, `<body>` or `<head/>`
- **THEN** the render fails with that message and writes nothing

#### Scenario: Anything else
- **WHEN** the children are empty, `<p>a</p>`, `<htmlx>`, `<!-- <html> -->text`, `<!--`, `<header>`, `<bodyx>` or `<p><body></p>`
- **THEN** they are written inside `<body>` as they are

#### Scenario: A page function that writes the document
- **WHEN** a Go page returns `<!DOCTYPE html><html>...` and is requested
- **THEN** the answer is 500, the error page `oops 500` in the default document, and the body holds one doctype

### Requirement: The stylesheet and the runtime are written once per render
`ui.Styles` and `ui.Scripts` SHALL write once in a page render: the first call
in a render writes, a second call writes nothing. `ui.Document` SHALL claim
both before it renders the page, so that a Go page that calls them inside the
framework's default document writes nothing of its own and the document keeps
the stylesheet and the runtime in its head; under a layout that writes them,
the page's calls SHALL write nothing. A render without a page's handler (no head
state) SHALL write every call.

#### Scenario: A page that calls them in the default document
- **WHEN** a layout-less Go page calls `ui.Styles()` and `ui.Scripts()` in the framework's document in a program with a stylesheet
- **THEN** the answer holds one stylesheet link and one runtime element, both in the head

#### Scenario: Under a layout that writes them
- **WHEN** a layout writes `ui.Scripts()` in its head and its page calls it again
- **THEN** the answer holds one runtime element, the layout's

### Requirement: A data block in ui.Head is refused with its own message
A `<script>` element of the type `application/ld+json` or `application/json`
(the type stripped of ASCII white space and read without case, a character
reference decoded) inside `ui.Head` SHALL fail the render as any refused head
content does, with the error `ui.Head holds <script type="TYPE">, a data block;
put it in the page's body: a head that differs from page to page makes every
navigation a document load`, TYPE in lower case. Any other script SHALL keep
its error, saying it counts toward the head digest.

#### Scenario: Data blocks and other scripts
- **WHEN** a head holds `<script type="application/ld+json">{}</script>`, `<SCRIPT TYPE="application&#47;json">{}</SCRIPT>` and `<script type=" Application/JSON ">{}</script>`, and then `<script type="text/plain">x</script>` and `<script src="/x.js"></script>`
- **THEN** the first three are refused with the data block's message, the last two with `ui.Head holds <script>, which counts toward the head digest` (`ui` `TestPageHeadRefused`, `TestPageHeadDigestTwin`)

### Requirement: A page writes structured data as the server's bytes
A resource that returns a whole data block, built with the JSON encoder and
`EscapeForHTML(true)`, written in the page's body with `templ.Raw`, SHALL be
rendered with the bytes the resource returned: for hostile data (`</script>`,
`<!--`, `&`, quotes, `</SCRIPT`) the data between the element's tags holds no
`<`, `>` or `&`, so it can neither end the element nor open a comment, and
U+2028 and non-ASCII characters stay as they are.

#### Scenario: Hostile data
- **WHEN** the pages case `/structureddata` is got, whose resource returns a product with the name `</script><script>alert(1)</script> <!-- &amp; "q" 'q' U+2028 é😀 </SCRIPT` and a description `<b>&</b>`
- **THEN** the document holds the exact data block with `</script><script>...`, `&` for each `&`, the U+2028 and `é😀` unescaped, and its data holds none of `<`, `>`, `&` (`internal/coherence/pages` `TestStructuredDataBytes`)

### Requirement: The table echoes the request's values, and cannot be broken out of
The page's signal table SHALL carry the value of a `Query` key that is a render
key although no marker reads it (requirement "Render keys" in `url-state`), and
a `State` whose initial value comes from the request (a query value, a path
parameter, a header) once a marker captures it or a shard makes it. Whatever
the request holds SHALL be written in the table as data and SHALL NOT end the
comment that holds it: the table is JSON inside one comment `<!--ts= ...-->`
whose `-`, `<`, `>` and `&` are written as `\u002d`, `\u003c`, `\u003e` and
`\u0026`, so that no `-->`, `--!>`, `<!--` or `</script>` occurs in it, and the
JSON decodes to the values as they were.

#### Scenario: A hostile query value
- **WHEN** a page whose render key `q` seeds a `State` that a marker captures is rendered for `/?q=` followed by `--><script>alert(1)</script>`, `--!>`, `<!--`, `<!-->`, `</script>`, `a&amp;b`, U+2028 and U+2029, the control characters U+0000, U+0001, U+001F and U+007F, a carriage return and a line feed, or `"\`
- **THEN** the table is one comment that holds no `-`, `<`, `>` or `&` after its first brace, and its entries hold the seeded state's value (the query value and `!`) and the key's value, decoded unchanged (`rx` `TestRenderKeyHostileValueInTheTable`)

### Requirement: A payload in an HTML comment is JSON after unescaping
A payload carried in an HTML comment (the signal table `<!--ts= TOKEN TABLE-->`
with the payloads of its derived values, its descriptors and its outcome, and a
shard's start comment with its payload) is written with `-`, `<`, `>` and `&`
as `\u002d`, `\u003c`, `\u003e` and `\u0026` (requirement "The table echoes the
request's values, and cannot be broken out of"). Those escapes are valid only
inside a JSON string, so no writer SHALL emit a negative bare number: a number
that can be negative travels as a string (an integer or a float in a payload),
and a time limit travels as a whole number from 0, `0` for no limit
(`ui.NoLimit`), so that the escaping of `-`, `<`, `>` and `&` only ever falls
inside strings and the comment's text, after the browser's unescaping, is JSON
that the runtime and the test client parse.

#### Scenario: A procedure without a limit in a table comment
- **WHEN** procedures of every shape of a time limit (`ui.NoLimit` with a policy, with `ui.Refreshes` of a resource, with `ui.Refreshes` of a shard, a limit of 180000 ms, the longest limit, a policy alone) are captured inline and by a derived value in a table comment
- **THEN** each entry is `["a","drop",0]`, `["c","queue",[],["s"],0]`, `["d","overlap",["sh"],0]`, `["b","overlap",180000]`, `["e","latest",2147483647]` or `["f","drop"]`, the comment's text holds none of `-`, `<`, `>` and `&` after the escaping, it is JSON, and the server's reader takes it (`internal/render` `TestProcLimitInComment`)

#### Scenario: A form without a limit in a table comment
- **WHEN** forms declared with `ui.TimeLimit(ui.NoLimit)`, with `300` ms and without a limit are used in a render with a table comment
- **THEN** the member `d` is `[["f",false,0,null,null,null,null,0],["g",false,0,null,null,null,null,300],["h",false,0,null,null,null,null]]`, it is JSON and the server's reader takes it, and the marker of the first has `0` as its eighth member (`internal/render` `TestFormLimitInComment`)

#### Scenario: Every number that can be negative
- **WHEN** a render with a table comment holds captures of every kind that writes a number (signals and plain values of every encoded kind, among them `-5`, `-2.5`, `-0`, `1e-7`, negative infinity, `NaN`, `math.MinInt` and slices of negative integers; procedures of every limit; a resource with `limit=0`; references; a shard; a form with errors, with an upload limit and with a time limit; derived values), resource results read with arguments and values that hold `-`, a view recorded for the page, and a failed submission whose input and texts hold negative numbers and `-`
- **THEN** the table comment is one comment whose text holds none of `-`, `<`, `>` and `&` and is JSON, holds the members `s`, `f`, `r`, `v`, `d` and `o`, and each marker payload stays JSON once escaped as a comment (`internal/render` `TestCommentPayloadsStayJSON`)

#### Scenario: The test client reads the table
- **WHEN** the table comment of a page holds a procedure entry and a form descriptor of `ui.TimeLimit(ui.NoLimit)`, written by the writers through the escaping
- **THEN** the test client reads the table and resolves a shard's placement from it (`ui/uitest` `TestNoLimitProcedureInTable`)

#### Scenario: The runtime reads a limit that was escaped
- **WHEN** the runtime parses the tables of `TestProcLimitInComment` and `TestFormLimitInComment` as the page writes them, and the text `[["a","drop",\u002d1]]`, and reads procedure entries whose limit is `-1`, `-2`, `1.5` or `2^31`
- **THEN** the tables are read, an entry with `0` reads as no limit and one without a limit as the default, the text with `\u002d1` bare is a syntax error, and the entries with the other limits are refused as `procedure expected` (`browser` `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`)

#### Scenario: A wire 0 arms no timer
- **WHEN** a procedure's entry ends with `0` and a form's marker ends with `0`, and time passes: ten minutes for the call, 2^31-1 ms for the form and for the call, ten minutes after its body is sent for a submission with files
- **THEN** no timer is set, they stay pending and nothing failed or was aborted (`browser` `procedure.limit.test.mjs`: `an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer`; `form.limit.test.mjs`: `a marker's limit of 300 ms fails then; 0 sets no timer`; `limit.rest.test.mjs`: `files under ui.NoLimit: once the body is sent no answer timer runs`)

#### Scenario: A page in a real browser
- **WHEN** the coherence pages, whose procedure `Rename` and form `Profiles` are declared with `ui.TimeLimit(ui.NoLimit)`, are rendered and loaded in a browser
- **THEN** their markers bind and the table is read (`internal/coherence/pages` `TestPagesCoherence`, run at integration)

### Requirement: The script element carries a test's time cap
The script element of `ui.Scripts()` SHALL carry the attribute
`data-templstack-timecap="MS"`, MS the cap in whole milliseconds, only while
`uitest.CapTimeLimits` is on in the process, and SHALL carry none otherwise:
with the cap off every page SHALL be what it was without the feature. Every
page SHALL carry it that carries the runtime: an application's error page, and
a page rendered for a navigation in place, as well as a document. It is a
test's option and SHALL NOT be set from outside the process.

#### Scenario: An error page carries the option
- **WHEN** a test calls `CapTimeLimits(t, 2*time.Second)` and a client gets a page the application answers 404 with its own error page
- **THEN** the answer carries `data-templstack-timecap="2000"` on its script element, and after the test's cleanup the same request's answer carries none (`ui/uitest` `TestCapTimeLimitsOnAnErrorPage`)

#### Scenario: A navigation in place carries the option
- **WHEN** a test calls `CapTimeLimits(t, time.Second)` and a client navigates to `/`
- **THEN** the answer's body carries `data-templstack-timecap="1000"` (`ui/uitest` `TestCapTimeLimitsOnANavigation`)

#### Scenario: Without a cap the page has no option
- **WHEN** a client gets a page with no cap on, and again after a capped test's cleanup
- **THEN** neither page contains `data-templstack-timecap`, and the second is the first byte for byte but for its token (`ui/uitest` `TestCapTimeLimitsAnnouncesTheCapOnPages`)

### Requirement: The cut of a document reads an svg or a math as markup
The cut of a document, by which the server places the signal table and reads
markers, SHALL read the content of an `svg` or `math` as markup, where a start
tag ending in `/>` closes its element and no element holds raw text, and SHALL
apply HTML's rules again inside the elements whose children are HTML
(`foreignObject`, `desc` and `title` of an `svg`; `mi`, `mo`, `mn`, `ms`,
`mtext`, and `annotation-xml` with an HTML encoding, of a `math`). A start tag
of HTML that breaks out of foreign content, and the end tag of an element
around it, SHALL end it. It is no whole HTML parser: past 512 open elements it
SHALL read all as text up to the end tag of the outermost `svg` or `math`, and
it SHALL take time linear in the page. The scan for password inputs reads in
its own way (capability `forms`).

#### Scenario: After an icon
- **WHEN** a page holds an `svg` or a `math` with a self-closed `title`, `style`, `script`, `textarea` or `template`, before or around a shard
- **THEN** the signal table is placed before the body's end tag and the shard's marker is read (`internal/render` `TestForeignContent`)

#### Scenario: Markup and HTML inside it
- **WHEN** a marker stands in a `title`, `style` or `template` of an `svg`, in a CDATA section, or in a `textarea` of a `foreignObject`
- **THEN** it is read in the first three and not in the CDATA section or the `textarea` (`TestForeignContent`)

#### Scenario: HTML outside an svg
- **WHEN** a page holds `<title/>` outside an `svg` and a `math`
- **THEN** what follows is that title's text (`TestForeignContent`)

#### Scenario: A placement inside an svg
- **WHEN** a shard stands in the `title` of an `svg` of an answer
- **THEN** `ui/uitest` `Shard` finds it (`TestSVGTitleIsMarkup`)

#### Scenario: Elements never closed
- **WHEN** an `svg` holds 131072 elements never closed and as many end tags of nothing open
- **THEN** the table is placed within 2 s (`internal/render` `TestForeignContentDeep`)

### Requirement: A value that cannot travel as text fails the page
A page render that would send a value holding text that is not valid UTF-8
(capability `typed-values`, "Strings are well formed") SHALL fail as one with a
value of a type that cannot travel: 500 with the error page, logged, the error
hook told with kind `page`. So SHALL a consumer read of a resource whose result
holds such text, the error starting `ui: resource "NAME": `. Neither the
answer, the error nor the log SHALL hold the text.

#### Scenario: A signal, a local, an argument, state and a read
- **WHEN** a page captures a signal or a local with such text, places a shard with such an argument, places a shard whose state with such text no marker reads, or makes a consumer read of a resource that returns it
- **THEN** each answers 500, the hook is told once with kind `page` and an error naming the place, and neither the answer, the error nor the log holds the text (`ui` `TestInvalidTextFailsThePage`)

### Requirement: A held signal that cannot be written fails the render
A signal that no marker captured and that the signal table holds, such as a
shard's state, SHALL fail the render when its value cannot be written, for its
text or its type. It SHALL NOT be left out of the table. A shard's render again
SHALL fail the same way (capability `shards`, "Shard failures reach the error
hook").

#### Scenario: A held value that cannot be written
- **WHEN** a table holds state with text that is not UTF-8, or of a type outside the vocabulary, that no marker captured
- **THEN** the render has the error, naming the signal, and a render with a valid value writes it and has none (`internal/render` `TestTableErrorOfHeldState`)

#### Scenario: A shard's state no marker reads
- **WHEN** a shard whose component creates a state with such text and reads it in no marker is rendered again
- **THEN** the answer is 500 and the hook is told with kind `shard` (`ui` `TestInvalidTextFailsTheEndpoint`)

### Requirement: A page render that fails with its context ended
A page render that fails while the request's context is done, whatever the
failure, SHALL try no error page. With the client still there (a deadline
passed, or a middleware of the chain cancelled the context it handed on) the
answer SHALL be 503 `503 service unavailable`, written through the
framework's writer, so that it carries the cookies an answer with a 5xx
status carries: those a kept function of `ui.OncePerRequest` set and a
deletion of the session's cookie (`sessions`, "Failed answers carry no
cookies"). It SHALL carry `Cache-Control: no-store`, whatever the chain set.
For a middleware's cancel one `WARN` SHALL be logged per answer, as
`ui: a middleware handed on a context it cancelled: answered 503` with the
request's path; a deadline SHALL not be warned. Neither ended context SHALL
be told to the error hook. A failure of the page's own on such a request (a
panic, an error that is not the context's, a status outside 400 to 599 given
to `ui.Fail`) SHALL be told, with the error and the panic as ever and with
the status 503 while the client is there, and 500 when it went away. A
status chosen with `ui.Fail` SHALL be answered 503 there and not told.
Whether the client went away SHALL be read once, for the status told and for
the answer. What a chain writes after that 503 SHALL NOT
change its status; its text follows the body. When the client went away
nothing SHALL be written. The client SHALL count as gone when the context its
request arrived with at the framework's outermost handler was cancelled, not
only one a middleware derived from it; a handler around the framework's that
cancels its own context counts as the client, and so does a context of
`http.Server.BaseContext` that the application cancels at a shutdown.

#### Scenario: A chain that ends the context it hands on
- **WHEN** a page's middleware sets a cookie inside `ui.OncePerRequest` and hands the request on with a context it cancelled, or one whose deadline passed, the client still reading, and a read inline in the page fails the render
- **THEN** the answer is 503 `503 service unavailable`, carries the cookie and `Cache-Control: no-store` although the chain set `public, max-age=60`, and the cancel is warned once with the path, the deadline not (`ui` `TestChainEndsItsContextAnswered`: `cancelled/inline_render`, `deadline/inline_render`)

#### Scenario: Behind such a chain, a client that went away
- **WHEN** the client's context is cancelled and the page's middleware cancels its own too
- **THEN** nothing is written, no cookie either, and no cancel is warned (`ui` `TestChainEndsItsContextClientGone`: `inline_render`)

#### Scenario: A chain that writes after the 503
- **WHEN** a page's middleware cancels the context it hands on and writes a 504 of its own after `next`, with no buffer between, and the page's read fails the render
- **THEN** the status stays 503, the chain's text follows the body and the page rendered once (`ui` `TestChainAnswersAfterItsCancel`)

#### Scenario: A page that fails by itself on an ended context
- **WHEN** a page panics, or returns an error of its own, behind a chain that cancelled the context it handed on or whose deadline passed, once with the client still there and once with the client gone
- **THEN** the hook is told once with kind `page`, the function's panic or error, and status 503 with the 503 answered, or status 500 with nothing written (`ui` `TestFailureOfAnEndedRequestToldAsAnswered`: `page,_panic`, `page,_error`)

#### Scenario: A chosen and a refused status on an ended context
- **WHEN** such a page, the client there, renders `ui.Fail(403)`, and another `ui.Fail(302)`
- **THEN** both are answered 503; the hook is not told of the 403, and is told of the 302 once with kind `page`, status 503 and an error naming the status (`ui` `TestEndedRequestToldOnEveryPath`: `page,_chosen`, `page,_outside`)

#### Scenario: A client that leaves while the failure is logged
- **WHEN** the client leaves between the log's line of a page's, a resource's or a direct stream's own error on an ended request and the answer
- **THEN** the hook is told status 503 and the 503 is written (`ui` `TestClientLeavesWhileTheFailureIsTold`)

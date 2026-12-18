## ADDED Requirements

### Requirement: Sending the view navigation from a page on screen
`c.ViewNavigate(from, path, uitest.Read(res, args...)...)` SHALL send the view
navigation of `path` from the page `from` (an answer on screen) as the runtime
sends it for a navigation in place the browser renders: the page data request of
`PageData` with `X-Templstack-Navigate: 1` and the frame digest in
`X-Templstack-Frame`, the visitor's tag in `X-Templstack-Visitor` (`""` for none)
and the build in `X-Templstack-Page`, each read from the runtime's own script
element of `from` and from no other element. `a.Viewed()` SHALL report whether the
answer is the frame document (the page rendered with its region empty), whose
`Item(i)` reads the result of read i as `PageData`'s answer does; any other answer
SHALL be the one the runtime gets: the page's answer to its navigation in place,
whole, when the frame digest or the visitor's tag differ from the page's, a read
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
- **WHEN** the page on screen is `/signin`, of another frame
- **THEN** the answer is `200`, `Viewed()` is false, its clean body equals `Navigate("/data")`'s, and `Item(0)` fails the test with `holds 0 items` (`TestViewNavigateOtherFrame`)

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

### Requirement: A client that forges a request from another origin
`c.From(origin)` SHALL return a client that shares everything with `c`, the
cookie jar included, whose helpers send their requests as a page of `origin` would
in a browser: `Origin: origin` where a browser sends `Origin` (a `POST`, a fetch
of a page from another origin; not a document load) and the `Sec-Fetch-Site` a
browser computes: `same-origin` for the client's own origin, `same-site` for its
host on another port, `cross-site` for any other host or scheme and for `null`.
A client of `NewPlain` on a host outside the local machine SHALL send no
`Sec-Fetch-Site`, so `Origin` alone tells; a loopback address is `same-site` for
another port of the host and `cross-site` for `localhost`. `Do` SHALL NOT change.
An origin a browser never sends (empty, no scheme, a path, a query, another
scheme than http or https, credentials, upper case, the default port written,
`nul`) SHALL fail the test before any request, and so SHALL a host under
`.localhost` of which the client's is a subdomain, or the reverse, since the site
depends on the browser's list of public suffixes. `Live` SHALL name the status of
a refused connection.

#### Scenario: Another site or an opaque origin
- **WHEN** a client `From("https://evil.example")`, `From("null")` or `From("https://localhost:8443")` calls a procedure, a stream, `Submit` (also in place), `Refresh`, `Resource`, `PageData`, `ViewNavigate`, a `Showing` call and a `ShowingResources` call
- **THEN** every answer is `403`, the function did not run (no event emitted, no note recorded), `Live` fails the test with `status 403`, a page from there still answers `200`, and the client it was made of, with its cookies, is not refused (`ui/uitest` `TestFromRefused`)

#### Scenario: Its own origin
- **WHEN** a client `From` its own origin calls a procedure
- **THEN** the call passes (`TestFromOwnOrigin`)

#### Scenario: The headers
- **WHEN** clients `From` `https://evil.example`, `http://localhost`, `https://app.localhost`, `https://localhost:8443`, `null` and their own origin, and plain clients `From` `http://evil.example`, `null`, `http://127.0.0.1:3000` and `http://localhost:47600`, call `Get`, `Navigate`, a procedure and `Do`
- **THEN** `Sec-Fetch-Site` is `cross-site`, `cross-site`, `cross-site`, `same-site`, `cross-site` and `same-origin` for the first six, none, none, `same-site` and `cross-site` for the plain ones; `Get` sends no `Origin`, `Navigate` sends it except from the client's own origin, the call sends it, and `Do` sends neither (`TestFromHeaders`)

#### Scenario: An origin that fails
- **WHEN** `From` gets `""`, `evil.example`, `https://evil.example/`, `https://evil.example/x`, `https://evil.example?q`, `ftp://evil.example`, `https://user@evil.example`, `https://Evil.example`, `https://localhost:443`, `https://` or `nul`, or a plain client on `app.localhost:3000` gets `http://x.app.localhost:3000`
- **THEN** each fails the test (`uitest.From` and the origin, or `public suffixes`) and no request reaches the handler (`TestFromRefusesOrigins`)

### Requirement: The readers read a page as a browser parses it
`Shard`, `Clean`, the page token, the server events and the table readers SHALL
cut a document by the browser's ten raw text elements (`script`, `style`,
`textarea`, `title`, `xmp`, `noembed`, `noframes`, `noscript`, `iframe` and the
text after `plaintext`) and SHALL skip the content of a `<template>` element
(nested, with an end tag shown as text, unclosed, in any case), which the
runtime's walk of the document does not reach: a marker there is bound by nothing,
so no reader SHALL report a shard, a handler, a table or a script element there.
`Clean` SHALL leave what a visitor reads as text as written, with its framework
attributes, marker comments and script element; the template element itself, with
its attributes, SHALL stay in the document. A script start tag shown as text before
the runtime's script element SHALL announce no token: the markers of the page are
of another token, `Shard` finds none and `Clean` keeps them all.

#### Scenario: A marker inside a raw text element
- **WHEN** a shard's start comment, a handler attribute, a table comment or the runtime's script element is written inside `<xmp>`, `<noscript>`, `<noembed>`, `<noframes>`, `<iframe>` or after `<plaintext>`
- **THEN** `ShardStarts`, `ServerEvents`, `PageToken`, `TableEntries` and `TableLive` report none, `StripFramework` leaves the text as written, and `PlaceTable` sees no end tag in the text (`internal/render` `TestReadersSkipWhatTheBrowserReadsAsText`); `Shard` fails with `the answer holds 0` (`ui/uitest` `TestRawTextShardIsNoPlacement`)

#### Scenario: Text a visitor reads
- **WHEN** markup is shown as text in `<xmp>`
- **THEN** `Clean` keeps its framework attributes, its script element and its marker comments (`ui/uitest` `TestRawTextCleanKeepsVisibleText`)

#### Scenario: A template's content
- **WHEN** the runtime's script element, a shard, a handler and a table are inside `<template>`, `<template><template></template>`, a template with `</template>` in a comment and in a script, an unclosed template, or `<TEMPLATE>`
- **THEN** no reader reports any of them (`internal/render` `TestReadersSkipTemplateContent`)

#### Scenario: A token shown as text
- **WHEN** a script start tag with another token is written as text before the runtime's script element
- **THEN** the page's token is the runtime element's, and every marker reads as of another token (`ui/uitest` `TestRawTextTokenIsNotThePagesToken`)

### Requirement: A page data answer must be JSON
`Item(i)` of an answer of status 200 to a page data request SHALL fail the test with
`the answer is of type "T", not application/json` when its content type is not
`application/json`, whatever its body: the status an item states (`[404]`) SHALL
NEVER be read as 200 from an answer of another type.

#### Scenario: HTML that looks like items
- **WHEN** `PageData` is answered `200` `text/html` with the body `[["s","a"],[404]]`
- **THEN** the test fails, naming `uitest.PageData` and `application/json` (`ui/uitest` `TestPageDataAnswerNotJSON`)

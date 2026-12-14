## ADDED Requirements

### Requirement: Declaring path rules
`ui.Rules(h, rules...)` SHALL return a handler that applies the rules around
`h`. A rule SHALL have a `Path`, a path pattern of `http.ServeMux` without
method or host, and either a `Redirect` destination with a `Status` of 301,
302, 303, 307 or 308, or a `Header`. Any other rule SHALL make `Rules` panic,
naming the rule, and so SHALL a `Path` under the framework prefix and two
redirect patterns the mux finds conflicting.

#### Scenario: Redirect and header rules
- **WHEN** a program serves `ui.Rules(Handler(), ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: 308}, ui.Rule{Path: "/docs/", Header: http.Header{"X-Robots-Tag": {"noindex"}}})`
- **THEN** `GET /blog/a/b` answers 308 to `/posts/a/b` and `GET /docs/intro` carries `X-Robots-Tag: noindex`

#### Scenario: Status missing
- **WHEN** a program calls `ui.Rules(h, ui.Rule{Path: "/old", Redirect: "/new"})`
- **THEN** the call panics and the message names the rule `/old` and the statuses it accepts

#### Scenario: Both kinds in one rule
- **WHEN** a rule has a `Redirect` and a `Header`
- **THEN** `Rules` panics naming the rule

#### Scenario: Framework prefix
- **WHEN** a rule's `Path` is `/_templstack/old`
- **THEN** `Rules` panics naming the rule

#### Scenario: Conflicting redirects
- **WHEN** two redirect rules have the paths `/a/{x}` and `/{y}/b`
- **THEN** `Rules` panics naming both

### Requirement: Order of path rules
The rules SHALL pass the request target `*`, an escaped path that is not
clean, and a path under the framework prefix (decoded, with or without its
slash) to `h` untouched. Otherwise every matching header rule SHALL set its
headers in the order given, then the most specific matching redirect rule
SHALL answer, and without one `h` SHALL serve the request. A redirect rule
SHALL win over a page of `h` with the same path.

#### Scenario: Unclean path
- **WHEN** `POST //blog/a` is requested and a redirect rule matches `/blog/{rest...}`
- **THEN** the answer is the framework's 307 to `/blog/a`, not the rule's redirect

#### Scenario: Framework paths
- **WHEN** a header rule has the path `/` and `/_templstack/runtime.js` or `/%5Ftemplstack/runtime.js` is requested
- **THEN** the answer is the framework's file without the rule's header

#### Scenario: Most specific redirect
- **WHEN** redirect rules have the paths `/blog/` and `/blog/feed` and `/blog/feed` is requested
- **THEN** the rule of `/blog/feed` answers

#### Scenario: Rule over a page
- **WHEN** `/about` is a page and a redirect rule has the path `/about`
- **THEN** `GET /about` answers with the rule's redirect

#### Scenario: Rule before a guard
- **WHEN** the directory `admin` has middleware that redirects a visitor without a session to `/signin` and sets a cookie, a redirect rule maps `/admin/old` to `/admin`, and a header rule sets `X-Robots-Tag` for `/admin`
- **THEN** `GET /admin/old` answers the rule's 308 without the middleware running and without a cookie, and `GET /admin` answers the middleware's 303 carrying `X-Robots-Tag`

#### Scenario: Later header rule wins
- **WHEN** two header rules match `/admin/users`, the first setting `X-Frame-Options: SAMEORIGIN` and the second `X-Frame-Options: DENY`
- **THEN** the answer carries `X-Frame-Options: DENY` only

### Requirement: Matching path rules
A rule SHALL match the paths its pattern matches in `http.ServeMux`. A path
that only the mux's trailing-slash redirect would reach SHALL NOT match. A
path holding an encoded slash, backslash or NUL (`%2F`, `%5C`, `%00`, any
case), or a segment that decodes to `.` or `..`, SHALL match no rule and
SHALL go to `h`.

#### Scenario: Subtree root without its slash
- **WHEN** a redirect rule has the path `/docs/` and `GET /docs` is requested
- **THEN** `h` serves the request and no redirect to `/docs/` is answered

#### Scenario: Encoded slash
- **WHEN** a redirect rule maps `/old/{rest...}` to `/{rest...}` and `GET /old/%2Fevil.example` is requested
- **THEN** no rule answers and `h` serves the request

### Requirement: Redirect destinations of path rules
A redirect rule SHALL build its destination by replacing each `{name}` with
the wildcard's value escaped as one path segment, and `{name...}` with its
value's segments, each escaped, joined with `/`. The request's query SHALL be
kept when the destination has none; a destination with its own query SHALL
keep only its own. A destination so built that is longer than 4096 bytes
SHALL be answered with 414 URI Too Long, without a redirect and without an
error in the log.

#### Scenario: Escaped values
- **WHEN** a rule maps `/blog/{rest...}` to `/posts/{rest...}` and `GET /blog/a%20b/c%3Fd` is requested
- **THEN** the destination is `/posts/a%20b/c%3Fd`, with no query

#### Scenario: Query kept
- **WHEN** a rule maps `/old` to `/new` and `GET /old?page=2` is requested
- **THEN** the destination is `/new?page=2`

#### Scenario: Destination with its own query
- **WHEN** a rule maps `/old` to `/new?from=old` and `GET /old?page=2` is requested
- **THEN** the destination is `/new?from=old`

#### Scenario: Destination too long
- **WHEN** a rule maps `/old` to `/new` and `GET /old?q=` is requested with a query of 4092 bytes
- **THEN** the answer is 414 with no `Location` and nothing is logged as an error

### Requirement: Destinations are checked when the rules are made
Wildcards SHALL stand only in the path part of a destination, a rest
wildcard only at its end, and each SHALL name a wildcard of the rule's
pattern. Every destination, built with sample values, SHALL pass the
redirect destination rule, an absolute one only for an origin
`ui.AllowRedirect` admitted before `Rules` is called. Otherwise `Rules` SHALL
panic, naming the rule.

#### Scenario: Unknown wildcard
- **WHEN** a rule maps `/blog/{rest...}` to `/posts/{slug}`
- **THEN** `Rules` panics naming the rule and `slug`

#### Scenario: Destination that leaves the site
- **WHEN** a rule's destination is `//evil.example/{x}` or `javascript:{x}`
- **THEN** `Rules` panics naming the rule

#### Scenario: Origin not admitted
- **WHEN** a rule's destination is `https://pay.example/{x}` and `ui.AllowRedirect("https://pay.example")` was not called before `Rules`
- **THEN** `Rules` panics and the message names `ui.AllowRedirect`

### Requirement: Redirect loops among path rules
`Rules` SHALL follow each rule's sample destination, when it is a path,
through the redirect rules, at most one hop per rule and one more, and SHALL
panic, naming the rules of the loop, when a rule is met twice or a rule
matches its own destination.

#### Scenario: Redirect loop
- **WHEN** rules map `/a` to `/b` and `/b` to `/a`, or `/{rest...}` to `/new/{rest...}`, or `/old` to `/old?x=1`
- **THEN** `Rules` panics with `redirect loop:` and the rules met, such as `rule 1 (Path "/a") -> rule 2 (Path "/b") -> rule 1`

### Requirement: Answers of redirect rules
A redirect rule SHALL answer as a page that redirects: a document load with
the rule's status and `Location`; a `GET` or `HEAD` with
`X-Templstack-Navigate: 1` with 204, the destination in
`X-Templstack-Redirect` and the program's build in `X-Templstack-Page`; any
other method with the status and `Location`; each with `Vary:
X-Templstack-Navigate` and a private cache. `ui.Rules` SHALL NOT add to the
page list: the runtime follows a rule in place only for a path a page
pattern covers.

#### Scenario: Document load
- **WHEN** a browser loads `/blog/a` and a 308 rule maps it to `/posts/a`
- **THEN** the answer is 308 with `Location: /posts/a`

#### Scenario: Link followed in place
- **WHEN** the runtime fetches `/blog/a` with `X-Templstack-Navigate: 1`
- **THEN** the answer is 204 with `X-Templstack-Redirect: /posts/a` and `X-Templstack-Page` naming the build, and the runtime shows `/posts/a` in place

#### Scenario: Rule over a page pattern in the browser
- **WHEN** a 307 rule maps `/posts/latest` to `/posts/3`, `/posts/{id}` is a page, and a visitor clicks a link to `/posts/latest`
- **THEN** the runtime shows `/posts/3` in place, without a document load

#### Scenario: Link to a path no page covers
- **WHEN** a 308 rule maps `/blog/{rest...}` to `/posts/{rest...}`, no page pattern covers `/blog/1`, and a visitor clicks a link to `/blog/1`
- **THEN** the browser loads `/blog/1` as a document and follows the 308 to `/posts/1`

#### Scenario: Form post to an old path
- **WHEN** `POST /blog/a` is requested with `X-Templstack-Navigate: 1`
- **THEN** the answer is 308 with `Location: /posts/a` and without `X-Templstack-Page`

### Requirement: Headers by path
A header rule SHALL set its headers on the response before `h` serves the
request, and on a redirect rule's answer for the same path; `h` MAY replace
them. A rule's `Content-Security-Policy` and `X-Frame-Options` SHALL count
in the page's head digest as headers set around the page do.

#### Scenario: Policy in the head digest
- **WHEN** a header rule sets `Content-Security-Policy` for `/admin/` only, and a visitor on `/` follows a link to `/admin/users`
- **THEN** the head digests of the two pages differ and `/admin/users` loads as a document

#### Scenario: Header on a redirect
- **WHEN** a header rule sets `Strict-Transport-Security` for `/` and a redirect rule answers `/blog/a`
- **THEN** the redirect answer carries `Strict-Transport-Security`

### Requirement: Cache headers a rule may not set
`Rules` SHALL panic, naming the rule and the header, for `Cache-Control`,
`Surrogate-Control`, `Edge-Control` and any name ending in `-Cache-Control`
(the targeted cache fields of RFC 9213, such as `CDN-Cache-Control`).

#### Scenario: Shared cache refused
- **WHEN** a header rule sets `Cache-Control: public, max-age=600`
- **THEN** `Rules` panics naming the rule and `Cache-Control`

#### Scenario: CDN cache refused
- **WHEN** a header rule sets `CDN-Cache-Control: public, max-age=600`, `Cloudflare-CDN-Cache-Control`, `Surrogate-Control` or `Edge-Control`
- **THEN** `Rules` panics naming the rule and the header

### Requirement: Headers a rule may not set
`Rules` SHALL panic, naming the rule and the header, for `Content-Type`,
`Content-Length`, `Content-Encoding`, `Content-Range`, `Content-Location`,
`Location`, `Vary`, `ETag`, `Last-Modified`, `Accept-Ranges`, `Allow`,
`Set-Cookie`, any name starting with `X-Templstack-`, a hop-by-hop header, an
empty name, and a value holding CR, LF or NUL.

#### Scenario: Content-Location refused
- **WHEN** a header rule sets `Content-Location: /docs/`
- **THEN** `Rules` panics naming the rule and `Content-Location`

#### Scenario: Framework header refused
- **WHEN** a header rule sets `X-Templstack-Page`
- **THEN** `Rules` panics naming the rule and the header

#### Scenario: Line break in a value
- **WHEN** a header rule's value holds `\r\n`
- **THEN** `Rules` panics naming the rule and the header

## MODIFIED Requirements

### Requirement: Clean paths first
A request whose path is not in its canonical spelling SHALL be redirected
with status 307, once, before anything else reads it, whatever the method. The canonical spelling SHALL be the RFC 3986
normal form of each segment (escapes upper case, escapes of unreserved
characters decoded, all else as written; an escaped `.` or `..` segment
kept escaped), then the path cleaned: no dot elements or repeated slashes. The target SHALL be that
path plus the query only: never another scheme or host.

#### Scenario: Dot element
- **WHEN** `GET /posts/../about` is requested
- **THEN** the response is a 307 redirect to `/about`

#### Scenario: Repeated slash with a query
- **WHEN** `POST //about?x=1` is requested
- **THEN** the response is a 307 redirect to `/about?x=1`

#### Scenario: Path that looks like a host
- **WHEN** `GET //evil.example/x` is requested
- **THEN** the response is a 307 redirect to `/evil.example/x`, on the same host

#### Scenario: Absolute request line
- **WHEN** the request line is `GET http://other.example/a/../b HTTP/1.1`
- **THEN** the `Location` of the 307 redirect is `/b`

#### Scenario: Encoded letter
- **WHEN** `GET /%61bout?x=1` or `POST /%61bout` is requested
- **THEN** the response is a 307 redirect to `/about?x=1` or `/about`, and `Serves` is true

#### Scenario: Unclean and another spelling
- **WHEN** `GET /posts/../%61bout` is requested
- **THEN** the response is one 307 redirect to `/about`

#### Scenario: Lower-case escapes
- **WHEN** `GET /users/caf%c3%a9/settings` is requested
- **THEN** the response is a 307 redirect to `/users/caf%C3%A9/settings`

#### Scenario: Escaped tilde
- **WHEN** `GET /users/a%7Eb/settings` is requested
- **THEN** the response is a 307 redirect to `/users/a~b/settings`

#### Scenario: Reserved character raw or escaped
- **WHEN** `GET /users/a$b/settings` or `GET /users/a%24b/settings` is requested
- **THEN** each is answered 200 without a redirect, the page receiving the value `a$b`

#### Scenario: Malformed escape
- **WHEN** the request line is `GET /%zz HTTP/1.1`
- **THEN** the response is 400

#### Scenario: Encoded slash alone
- **WHEN** `GET /%2F` is requested
- **THEN** the tree's not-found page answers 404, and `Serves` is false

### Requirement: Browser files outside the page routes
The framework's path prefix (`/_templstack/`) SHALL be served by the browser files
handler before page routes are considered, and so SHALL the prefix without
its trailing slash. No page SHALL receive a path under that prefix, also not
a page whose first segment is a parameter. The prefix SHALL be matched on the
canonical path's segments: a segment holding an encoded slash is not the
prefix.

#### Scenario: Prefix beside a root parameter page
- **WHEN** the root holds a page with a file parameter and `GET /_templstack` is requested
- **THEN** the browser files handler answers and the page is not rendered

#### Scenario: Prefix in another spelling
- **WHEN** `GET /%5Ftemplstack/exprs.js` or `GET /_templstack/%65xprs.js` is requested
- **THEN** the response is a 307 redirect to `/_templstack/exprs.js`

#### Scenario: Encoded slash after the prefix name
- **WHEN** `GET /_templstack%2Fexprs.js` is requested
- **THEN** the browser files do not answer, the tree's not-found page answers 404, and `Serves` is false

#### Scenario: Service worker files in another spelling
- **WHEN** the tree's `ServiceWorker` wrapper gets `GET /%5Ftemplstack/serviceWorker.js` or `GET /_templstack/%73erviceWorkerBuild.js`
- **THEN** the wrapper does not answer it: the tree redirects it to the plain spelling, and `Serves` agrees

#### Scenario: Assets mounted alone
- **WHEN** `ui.Assets()` serves `GET /_templstack/%72untime.js` without a generated handler around it
- **THEN** it answers 404 with `Cache-Control: no-store`

### Requirement: Paths judged as escaped
Unclean paths SHALL be judged on the escaped path, as the standard mux does:
an encoded slash or dot inside a segment is data. A parameter value (single,
optional, typed, each rest element) that decodes to exactly `.` or `..` SHALL
name no page.

#### Scenario: Encoded slash
- **WHEN** `GET /posts/a%2Fb` is requested for a page with a `string` parameter
- **THEN** the page is rendered with the value `a/b`

#### Scenario: Dot segment as a value
- **WHEN** `GET /files/%2E%2E` or `GET /posts/%2E` is requested
- **THEN** the path names no page

#### Scenario: Encoded dot in another spelling
- **WHEN** `GET /users/%2e./settings` is requested
- **THEN** the response is a 307 redirect to `/users/%2E%2E/settings`, which names no page

#### Scenario: Encoded slash is not a literal route
- **WHEN** `GET /posts%2Fmembers` is requested beside the page `/posts/members` and a root page `/{name}`
- **THEN** the root page receives the one segment `posts/members`, not the page `/posts/members`

### Requirement: Link values escaped and checked
A link function SHALL return the component package's `SafeURL` holding a
path that starts with `/`, every segment escaped as a URL path segment. It
SHALL panic, naming the function and the parameter, for a value the page's
handler refuses: a `string` or rest value that is empty, `.` or `..`, or
holds `/`, `\` or a NUL byte; a named type whose `MarshalText` fails or gives
an empty text, `.`, `..` or `/`, or a text its `UnmarshalText` refuses. Its
doc comment SHALL say so.

#### Scenario: Escaped value
- **WHEN** `UsersUserLikes("a b?#%é")` is called
- **THEN** it returns `/users/a%20b%3F%23%25%C3%A9/likes`

#### Scenario: Refused value
- **WHEN** `UsersUserLikes("a/b")` is called
- **THEN** it panics with a message naming `UsersUserLikes` and `user`

#### Scenario: Text the type does not read back
- **WHEN** `TagsTag(tags.Name(s))` is called with a 21-byte `s`, which `Name`'s `UnmarshalText` refuses
- **THEN** it panics with a message naming `TagsTag` and `name`

#### Scenario: Slash alone
- **WHEN** `TagsTag(tags.Name("/"))` is called
- **THEN** it panics with a message naming `TagsTag` and `name`

### Requirement: Links reach the page they name
A link function SHALL panic, with a message naming the function and the
parameter, for a value that gives a URL which a more specific route serves,
or a path whose first segment is `_templstack`, which the framework's browser
files serve. Its doc comment SHALL say so.

#### Scenario: More specific sibling
- **WHEN** page `Post(slug Slug)` is at `/{slug}` and page `Docs` at `/docs`, and `Post(Slug("docs"))` is called
- **THEN** it panics with a message naming `Post` and `slug`

#### Scenario: Browser files
- **WHEN** `Post(Slug("_templstack"))` or the root rest link `Home("_templstack")` is called
- **THEN** it panics with a message naming the function and its parameter

#### Scenario: Encoded slash after the prefix name
- **WHEN** `Post(Slug("_templstack/x"))` is called
- **THEN** it returns `/_templstack%2Fx`, which the page serves with the value `_templstack/x`

### Requirement: Order of path rules
A path not in its canonical spelling SHALL get the handler's 307 from the
rules themselves. The rules SHALL pass the request target `*` and a path
under the framework prefix to `h` untouched. Otherwise every matching header rule
SHALL set its headers in the order given, then the most specific matching
redirect rule SHALL answer, and without one `h` SHALL serve the request. A
redirect rule SHALL win over a page of `h` with the same path.

#### Scenario: Unclean path
- **WHEN** `POST //blog/a` is requested and a redirect rule matches `/blog/{rest...}`
- **THEN** the answer is the framework's 307 to `/blog/a`, not the rule's redirect

#### Scenario: Framework paths
- **WHEN** a header rule has the path `/` and `/_templstack/runtime.js` or `/%5Ftemplstack/runtime.js` is requested
- **THEN** the answer is the framework's (its file, or its 307 to the canonical spelling) without the rule's header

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

#### Scenario: Another spelling
- **WHEN** a redirect rule has the path `/about` and `GET /%61bout` is requested
- **THEN** the answer is the framework's 307 to `/about`, not the rule's redirect

#### Scenario: Another spelling of a route beside the tree
- **WHEN** a mux holds `GET /healthz` beside the tree, wrapped in `ui.Rules` with a header rule on `/`, and `GET /%68ealthz` is requested
- **THEN** the answer is a 307 to `/healthz`, and `GET /healthz` carries the rule's header

### Requirement: Matching path rules
A rule SHALL match the paths its pattern matches in `http.ServeMux`. A path
that only the mux's trailing-slash redirect would reach SHALL NOT match. A
path holding an encoded slash, backslash or NUL (`%2F`, `%5C`, `%00`), or a
segment that decodes to `.` or `..`, SHALL match no redirect rule; header
rules SHALL match it on its segments.

#### Scenario: Subtree root without its slash
- **WHEN** a redirect rule has the path `/docs/` and `GET /docs` is requested
- **THEN** `h` serves the request and no redirect to `/docs/` is answered

#### Scenario: Encoded slash
- **WHEN** a redirect rule maps `/old/{rest...}` to `/{rest...}` and `GET /old/%2Fevil.example` is requested
- **THEN** no rule answers and `h` serves the request

#### Scenario: Header rule on an encoded slash
- **WHEN** a header rule has the path `/admin/`, a redirect rule maps `/docs/` to `/manual/`, and `GET /admin/a%2Fb` and `GET /docs/a%2Fb` are requested
- **THEN** `h` serves both, the first with the header rule's headers, the second without a redirect

#### Scenario: Encoded slash alone beside a file server
- **WHEN** a file server at `/static/` sits beside the tree in a mux wrapped in `ui.Rules` with a header rule on `/`, and `GET /static/%2F/x.html` is requested
- **THEN** the file server answers with the header rule's headers

#### Scenario: Request without a path
- **WHEN** `CONNECT example.com:443` reaches `ui.Rules`
- **THEN** `h` serves it untouched, without a redirect or a rule's header

### Requirement: Redirect loops among path rules
`Rules` SHALL follow each rule's sample destination, when it is a path,
through the redirect rules in its canonical spelling, at most one hop per rule
and one more, and SHALL panic, naming the rules of the loop, when a rule is
met twice or a rule matches its own destination. A destination path of the
site not in its canonical spelling, or with a malformed escape, SHALL make
`Rules` panic, naming the rule and the spelling to write.

#### Scenario: Redirect loop
- **WHEN** rules map `/a` to `/b` and `/b` to `/a`, or `/{rest...}` to `/new/{rest...}`, or `/old` to `/old?x=1`
- **THEN** `Rules` panics with `redirect loop:` and the rules met, such as `rule 1 (Path "/a") -> rule 2 (Path "/b") -> rule 1`

#### Scenario: Destination in another spelling
- **WHEN** a rule maps `/a` to `/%61`, or `/a/` to `/a//`
- **THEN** `Rules` panics naming the rule and the canonical spelling to write, `/a` or `/a/`

# Proposal

## Why

Sites move pages and need headers on parts of a site: `/blog/...` now lives
at `/posts/...`, `/docs/` wants `X-Robots-Tag`, the admin pages want
`X-Frame-Options: DENY`. Today an application writes its own handler around
`Handler()`. The obvious ten lines of it are wrong in ways that matter here:

- An outer `http.ServeMux` cleans paths with its own 301 before the
  framework's 307, so a `POST //about` arrives as a `GET`.
- `r.PathValue("rest")` is decoded: `"/new/" + rest` turns `%3F` into a
  query and `%2F` into a separator, and `"/" + rest` with `/old/%2Fevil.example`
  is the open redirect `//evil.example`, which the destination rule of
  `add-redirects` exists to stop.
- A broad pattern also catches `/_templstack/`, the framework's files, calls
  and shards.
- A header rule that sets `Cache-Control: public` on a page lets a shared
  cache give one render, with its marker token, to every visitor
  (`docs/security.md`, The marker token).
- A plain 3xx to a page fetched for navigation in place costs a wasted fetch
  and a document load, where the framework's 204 answer is followed in place.

The framework already owns the clean-path rule, the framework prefix, the
destination rule and the 204 answer, so it is the one place where these are
right once. The honest alternative, a documented wrapper, is in the design
(decision 1) and the open questions.

## What Changes

- `ui.Rules(h, rules...)` wraps a handler, normally `Handler()`, with
  redirects and headers by path. `ui.Rule` has four fields: `Path` (a path
  pattern of `http.ServeMux`, no method or host), and either `Redirect`
  (a destination that may name the pattern's wildcards in braces) with
  `Status` (301, 302, 303, 307 or 308, required), or `Header`.
- A redirect destination is built by replacing each wildcard with its value
  escaped segment by segment, the request's query kept when the destination
  has none. Every destination is checked against the destination rule when
  `Rules` is called (a wildcard stands for a sample value); an absolute
  destination needs `ui.AllowRedirect` of its origin before. A path holding
  an encoded slash, backslash or NUL, or a `.` or `..` segment, matches no
  rule.
- A redirect answers as a page redirect of `add-redirects`: status and
  `Location` for a document load, 204 with `X-Templstack-Redirect` and the page
  header for a page fetched in place, so the runtime follows it in place.
- Order: unclean paths and the request target `*` go to `h` (its 307 and 400
  come first), the framework prefix goes to `h` untouched, then header rules
  (every match, in the order given), then the most specific redirect rule
  (the mux's precedence), then `h`. Rules win over pages.
- Header rules may not set headers the framework or the handler owns:
  `Cache-Control` and the cache fields CDNs obey in its place
  (`*-Cache-Control`, `Surrogate-Control`, `Edge-Control`), `Content-Type`,
  `Content-Length`, `Content-Encoding`, `Content-Range`, `Content-Location`,
  `Location`, `Vary`, `ETag`, `Last-Modified`, `Accept-Ranges`, `Allow`,
  `Set-Cookie`, `X-Templstack-*` and hop-by-hop headers. A rule's `Content-Security-Policy` or `X-Frame-Options` is part of
  the page's head digest, so pages with different policies load as documents.
- Every mistake in a rule panics when `Rules` is called, naming the rule;
  a redirect loop among the rules panics naming the rules of the loop.

Not in this change: rewrites (serving another path's content), host or
method conditions, rules read from a file, rules that depend on cookies or
headers, a `Cache-Control` rule for answers other than pages (open
question).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `routing`: path rules around the generated handler: form, order, redirect
  destinations, answers to a page fetched in place, headers, refusals.

## Impact

- Code: new `ui/rules.go`; `ui/redirect.go` (the page redirect answer is
  reused, unchanged); `examples/hello/main.go` (`app()`: two redirect rules and
  one header rule).
- Docs: `docs/routing.md` (a section "Redirects and headers by path"),
  `docs/security.md` (open redirects through wildcards, headers a rule may
  not set), `docs/reference.md`.
- Needs `add-redirects` (built): `answerPageRedirect`, `redirectAllowed`,
  `currentBuild`. Independent of `add-middleware` and `add-error-hook`.
- Compatibility: additive.

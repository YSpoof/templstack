# Design

## Context

The generated `Handler()` (`internal/routes/emit.go`,
`examples/hello/routes_templstack.go`) does, in order: the request target `*`
to the mux; an unclean escaped path (`templstackClean`) to a 307 with the
query kept; the framework prefix (`/_templstack/` and `/_templstack`, matched on
the decoded path, so `/%5Ftemplstack` too) to `ui.Assets()`; a path no
pattern matches (`mux.Handler` with each served method) to the error pages;
the rest to the mux. `add-redirects` (built) gives one destination rule
(`redirectAllowed`: a local path, or an absolute URL of an origin
`ui.AllowRedirect` admitted) and `answerPageRedirect`, which answers a
document load with the status and `Location`, a page fetched for navigation
in place (`GET` or `HEAD` with `X-Templstack-Navigate: 1`) with 204,
`X-Templstack-Redirect` and the page header, and any other method with the
status and `Location`; all with `Vary: X-Templstack-Navigate` and a private
cache. `servePage` reads `Content-Security-Policy` and `X-Frame-Options` from
the response headers before it renders, for the head digest
(`responsePolicy`). Directory middleware (`add-middleware`, designed) wraps
the pages, endpoints, procedures and shards of a directory of the route
tree.

Status: the decisions are drafts; the open questions at the end are
**open**, and the specs follow the recommended answers.

## Goals / Non-Goals

**Goals:** redirects of old paths and headers by path, declared in one list
beside `Handler()`; safe destinations whatever the path holds; the framework's
own paths and answers untouched; mistakes at start-up.

**Non-Goals:** rewrites, conditions on host, method, cookie or header,
rules from a file, per-page headers from a template (directory middleware
covers a directory's pages), caching policy.

## Decisions

### 1. In the framework, small

The honest case for "document a wrapper instead":

```go
func rules(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/blog/{rest...}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/posts/"+r.PathValue("rest"), http.StatusPermanentRedirect)
	})
	mux.Handle("/", next)
	return mux
}
```

It is plain `net/http`, needs no new name, and a Go programmer reads it at
once. Directory middleware already sets headers for a directory's pages. A
framework function costs two exported names, a file and its tests.

Against it, each line above is a bug in this framework's setting (proposal,
Why): the outer mux answers unclean paths with its own 301 first; the
decoded wildcard makes `%2F` a separator and `"/"+rest` an open redirect;
the catch-all reaches `/_templstack/`; a page fetched in place gets an opaque
redirect and loads as a document. A wrapper that gets all of it right is
about forty lines that repeat rules the framework owns (clean paths, the
prefix, the destination rule, the 204 answer), and would drift from them.

Chosen: build it, as one file and two names. Open question 1.

Rejected: a directive in the route tree (`//templstack:redirect`): rules are
about paths that no longer have a file; a list in Go is where they belong.
Rejected: a builder (`ui.Rules(h).Redirect(...).Header(...)`): more names
for the same list.

### 2. Form

```go
// Rule is a redirect or headers for the paths Path matches.
type Rule struct {
	Path     string      // a path pattern of http.ServeMux: "/blog/{rest...}", "/docs/", "/{$}"
	Redirect string      // the destination; {name} and {name...} stand for Path's wildcards
	Status   int         // 301, 302, 303, 307 or 308, with Redirect only
	Header   http.Header // headers added to the answers of matching paths
}

// Rules returns h behind rules. It panics, naming the rule, on a rule it
// cannot apply.
func Rules(h http.Handler, rules ...Rule) http.Handler
```

```go
http.ListenAndServe(*addr, ui.Rules(Handler(),
	ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: http.StatusPermanentRedirect},
	ui.Rule{Path: "/docs/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
))
```

A rule has `Redirect` or `Header`, never both or neither. `Status` is
required with `Redirect`: a permanent redirect is cached by browsers for
good, so the choice is written down (open question 3).

### 3. Pattern syntax: the mux's own

`Path` is a pattern of `http.ServeMux` without method or host: literal
segments, `{name}`, a last `{name...}`, a trailing `/` for a subtree, `{$}`
for an exact path ending in `/`. Precedence between redirect rules is the
mux's (most specific wins); two redirect patterns the mux finds conflicting
panic in `Rules`, with the mux's message and both rules. A method or a host
in `Path`, or a path under the framework prefix, panics.

Matching uses `ServeMux.Handler` on registered rule values. The mux's own
trailing-slash redirect (`/docs` to `/docs/`) is not a match: the handler
it returns is not a rule, so `/docs` is passed on. Rules never answer with
a redirect the developer did not write.

A request path that holds `%2F`, `%5C` or `%00` (any case), or a segment
that decodes to `.` or `..`, matches no rule: a wildcard value never holds a
separator the client hid, as path parameters of pages never do
(`docs/security.md`, Path parameters).

### 4. Order and precedence

For each request:

1. Request target `*`, or an escaped path that is not clean: passed to `h`
   untouched, so the framework's 400 and 307 come first and the rules see
   the clean path on the next request.
2. The framework prefix, as the generated handler tests it: passed to `h`
   untouched; no rule applies to the browser files, calls or shards.
3. Header rules: every rule whose `Path` matches, in the order given, sets
   its headers on the response (a later rule's value for a name replaces an
   earlier one's).
4. Redirect rules: the most specific match answers.
5. Otherwise `h`.

Rules win over pages: a redirect rule whose pattern also matches a page
serves the redirect (open question 2). They also run before everything `h`
does first: the request record (sessions, cookies) and every directory's
middleware. A redirect rule answers a guarded path without its guard, a
header rule's header lands on the guard's own answer, and a rule's answer
carries no session cookie. Nothing warns, because `h` is opaque;
the docs say so.

### 5. Building and checking a destination

- Wildcards stand only in the path part of `Redirect`, `{name...}` only at
  its end, and each name must be a wildcard of `Path`; otherwise a panic.
- At request time a `{name}` becomes `url.PathEscape` of its value; a
  `{name...}` becomes its value split on `/`, each segment escaped, joined
  with `/`. With decision 3's refusal, the result has exactly the segments
  the client sent, in canonical escaping.
- The request's query is appended when `Redirect` has no `?`; a destination
  with its own query keeps only its own (open question 4). A fragment in
  `Redirect` stays after the query.
- When `Rules` is called, each destination is built with a sample value for
  every wildcard (`x`, and empty for a rest wildcard) and checked with the
  destination rule; an absolute destination's origin must be admitted by
  `ui.AllowRedirect` already. Escaped values cannot introduce `/` at the
  start, `\`, a space, a control or a non-ASCII byte, and an empty rest
  wildcard is last, so every built destination passes. The check runs again
  at request time anyway; a refusal there is a 500, logged as any refused
  destination (`refuseRedirect`), and cannot happen without a bug in this
  file.
- When `Rules` is called, each rule's sample destination, when it is a path,
  is followed through the redirect rules as a browser would follow the
  answers, for at most one hop per rule and one more; a rule met twice, or
  one that matches its own destination, panics naming the rules met. Without
  it, `/a` to `/b` with `/b` to `/a`, or `/old` to `/old?x=1`, loop until the
  browser gives up, and `/{rest...}` to `/new/{rest...}` grows to the 414.
  The sample values stand for every value: a pattern that matches the sample
  destination matches it for any value of the same shape. A loop through the
  handler (a rule's destination that the handler redirects back) is not
  seen: the handler is opaque.
- A destination longer than the destination rule's 4096 bytes is the
  visitor's doing: the rule's own text passed the check with one-byte sample
  values, so only a long wildcard value or query (escaping can triple it)
  makes it longer. It answers `414 URI Too Long`, plain, not logged, decided
  before the destination check, with the header rules' headers. Rejected: the
  500 of a refused destination, which logs a visitor's request as the
  application's bug; passing the request to `h`, which serves the old path the
  rule retired; cutting the query, which changes what the link means.

### 6. The answer: a page redirect

A redirect rule answers through `answerPageRedirect` with the current build,
exactly as a page that renders `@ui.Redirect`: a document load gets the
status and `Location`; a page fetched in place gets 204 with
`X-Templstack-Redirect` and `X-Templstack-Page`, so the runtime follows it in
place, with the history handling of any page redirect; another method gets
the status and `Location`. A rule never sees procedure calls or shard
requests (decision 4, step 2).

The runtime fetches a link in place only when the page list (`pages.js`)
covers its path, so the 204 serves a rule over a page pattern, such as
`/posts/latest` beside `/posts/{id}`. A link to a path no page covers, such
as `/blog/1`, loads as a document and the browser follows the status.
`Rules` adds nothing to the page list. Rejected: registering each redirect
pattern as a page pattern. The list is global and `Rules` returns a value:
calling it would change `pages.js`, and with it the build, for every
handler of the program, and a program whose tree registered none would gain
a list. The mux's and the list's patterns also differ (`/blog/{rest...}`
does not match `/blog`; `/blog/{...}` covers it). Old paths are mostly
reached from other sites, which load documents anyway.

### 7. Headers

- Set on the response before `h` runs, so `servePage` reads a rule's
  `Content-Security-Policy` and `X-Frame-Options` into the head digest: a page
  under another policy loads as a document instead of being shown in place
  under the wrong one.
- The handler may replace a rule's header; a header rule never removes one.
- Header rules apply to every answer of a matching path, a redirect rule's
  answer included (HSTS on a redirect is wanted).
- Refused names (canonical form), each a panic naming the rule:

| Names | Why |
| --- | --- |
| `Cache-Control` | pages set `private, no-cache` unless one is set before; a rule's `public` would let a shared cache serve one render and its token to everyone |
| any name ending in `-Cache-Control` (`CDN-Cache-Control`, `Cloudflare-CDN-Cache-Control`, ...), `Surrogate-Control`, `Edge-Control` | cache directives a CDN obeys in place of `Cache-Control` (RFC 9213, section 2.2: it "MUST ignore the Cache-Control ... header fields"), so the same risk; RFC 9213 names targeted fields by the suffix `-Cache-Control` by convention (section 2.4, "ExampleCDN-Cache-Control"), so the suffix is refused, not only `-CDN-Cache-Control` |
| `Content-Type`, `Content-Length`, `Content-Encoding`, `Content-Range`, `Content-Location`, `Location`, `Vary`, `ETag`, `Last-Modified`, `Accept-Ranges`, `Allow` | describe one answer; the handler sets them. `Content-Location` names the URL of the one representation an answer carries (RFC 9110, section 8.7): a constant for a path would claim that every answer below it, error pages and redirects included, is that one resource. `Content-Language` and `Content-Disposition` pass: a language or an attachment for a part of the site is a constant of its paths |
| `Set-Cookie` | state, not a constant of a path |
| any `X-Templstack-` name | the framework's protocol (`docs/security.md`: never set `X-Templstack-Page`) |
| `Connection`, `Keep-Alive`, `Proxy-Connection`, `TE`, `Trailer`, `Transfer-Encoding`, `Upgrade` | hop by hop; `net/http` manages them |

  Empty names, and values holding CR, LF or NUL, panic too.

### 8. Beside directory middleware

Middleware (`add-middleware`) is code per directory of the tree, for pages,
endpoints, procedures and shards; rules are data for paths, pages or not,
across the site. Headers for one directory's pages fit either; old paths with
no directory, and site-wide headers, fit rules. `docs/routing.md` says so.

### 9. Implementation

`ui/rules.go`, about 200 lines: validation at `Rules`, one `ServeMux` for
the redirect rules, one per header rule (a request tests each; the count is
the application's list), the clean and prefix tests as the generated handler
writes them (a shared table test keeps them equal, decision 10), the
destination builder.

### 10. Tests

A table `ui/testdata/rules.json` (pattern, destination, request path and
query, expected destination or "no match") read by `ui/rules_test.go`; the
encoded-separator and dot cases among its rows. The clean-path and prefix
cases of `internal/routes/handlertest` (`TestUncleanPathRedirects`, the
`/%5Ftemplstack` rows) run against `Rules(h)` too, so the two copies agree.
The rules are Go only, so no JavaScript reads the table.

## Risks / Trade-offs

- [A rule shadows a page] Rules win, silently. → Documented; open question
  2.
- [Many header rules] Each request tests every header rule. → Lists are
  short; a mux per rule is a map lookup and a few comparisons.
- [Two copies of the clean and prefix tests] → Pinned by running the
  handler tests against both.
- [Order of start-up] `ui.AllowRedirect` must run before `Rules` for an
  absolute destination. → The panic says so.

## Migration Plan

Additive. An application that wraps `Handler()` itself keeps working; the
docs show the rules that replace its wrapper.

## Open Questions

All **open**; the specs assume the recommendation.

1. **Build `ui.Rules`, or document a wrapper?** Options: build (two names,
   one file); document the forty-line wrapper with its traps; document only
   the traps. Recommended: build; the traps are security bugs (open redirect,
   shared cache of tokened pages) next to rules the framework already owns.
   Affects every requirement of this change.
2. **Rules before pages, or pages before rules?** Options: rules win;
   pages win (a rule applies only to paths no page matches); a `Force` field.
   Recommended: rules win; one order, as in Next.js redirects, and a rule is
   a deliberate line. Affects "Order of path rules".
3. **`Status` required, or a default?** Options: required; 308 by default;
   307 by default. Recommended: required; a permanent redirect sticks in
   browsers. Affects "Declaring path rules".
4. **The request's query on a redirect?** Options: kept when the destination
   has none; always merged; never kept. Recommended: kept when the
   destination has none. Affects "Redirect destinations of path rules".
5. **`Cache-Control` for answers other than pages?** Options: refused;
   applied only to answers without one, at `WriteHeader` (pages always carry
   one, so never to pages). Recommended: refused now; endpoints set their
   own; revisit with a use case. Affects "Headers a rule may not set".
6. **Paths with encoded separators: no match, or 404?** Options: no match
   (the handler answers); 404 from the rule. Recommended: no match; one
   behavior with or without rules for such paths. Affects "Matching
   path rules".

# Redirects and headers by path

`ui.Rules`: old paths and headers for parts of the site, as a list around
the handler; routing in general is in `docs/routing.md`, and the example is
`examples/rules`.

Old paths and headers for parts of the site are a list of rules around the
handler, in `main.go`:

```go
h := ui.Rules(Handler(),
	ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: http.StatusPermanentRedirect},
	ui.Rule{Path: "/docs/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
)
server := &http.Server{Addr: *addr, Handler: ui.Hosts(h, *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
```

A rule has `Path` and either `Redirect` with `Status` (301, 302, 303, 307 or
308, required: a permanent redirect stays in browsers for good, so it is
written down) or `Header`. `Path` is a pattern of `http.ServeMux` without method
or host: literal segments, `{name}`, a last `{name...}`, a trailing `/` for a
subtree, `{$}` for the exact path. `/docs/` does not match `/docs`: the mux's
own redirect to the slash is no rule, and the only redirects you did not write
are the one to a path's canonical spelling and the handler's to the form of a
page's address (`docs/routing.md`, Trailing slash).

For each request, in order [`ui/rules.go`]:

0. A request with an unsafe method from another site or origin is refused 403
   with the one answer of every address (`docs/securityanswers.md`), before
   the redirect to a path's canonical spelling, which the framework makes. A
   rule's own redirect (step 5) answers every request, cross-site ones too:
   the destination runs its own check, so an old address of an open endpoint
   (an identity provider's form post) keeps working.
1. A path not in its canonical spelling (`docs/routing.md`, Requests), unclean
   ones included, is redirected with 307 to it, query kept, as `Handler()`
   does, before any rule or handler sees it.
2. The request target `*`, a request without a path (`CONNECT host:port`) and
   the prefix `/_templstack/` (with or without its slash) go to the handler
   untouched: its 400 comes first, and the browser
   files, calls and shards never see a rule.
3. A path holding `%2F`, `%5C` or `%00`, or a segment that decodes to `.` or
   `..`, gets the header rules, matched on its segments (`/docs/a%2Fb` is
   below `/docs/`), and no redirect rule. A rule for one path also applies
   to that path followed by an escaped-slash segment (`/docs/%2F` for
   `/docs/{$}`), which Go's mux reads as the end of the path.
4. Every matching header rule sets its headers, in the order given; a later
   rule's value for a name replaces an earlier one's.
5. The most specific matching redirect rule (the mux's precedence) answers.
6. Otherwise the handler serves the request.

Rules win over pages: a redirect rule for `/about` serves the redirect even
when `/about` is a page, without a warning, since the handler is opaque. They
also run before the request record and every directory's middleware: a
redirect rule answers a guarded path without its guard running, a header
rule's header lands on the guard's own answer too, and a rule's answer never
carries the cookies of a session (`internal/routes/handlertest/rules_test.go`).

A destination is a path, or an absolute URL of an origin `ui.AllowRedirect`
admitted before `ui.Rules` is called. In its path, `{name}` becomes the
wildcard's value escaped as one segment, and `{name...}`, at the end only,
its value's segments, each escaped: `GET /blog/a%20b/c%3Fd` goes to
`/posts/a%20b/c%3Fd`. The request's query is kept when the destination has
none (`/old?page=2` to `/new?page=2`); a destination with its own query keeps
only its own; a fragment of the destination stays after the query. A
destination that the request's path or query makes longer than 4096 bytes, the
limit of every destination, gets `414 URI Too Long`, not logged: the visitor's
doing, not a bug. A destination path of the site must be in its canonical
spelling (`docs/routing.md`, Requests): `ui.Rules` panics at
`Redirect: "/%61"` or `"/a//"`, naming the spelling to write, since a request
would be redirected back to the canonical one and around again.

A redirect rule answers as a page that renders `@ui.Redirect` does
(`docs/redirects.md`): a document load gets the status and `Location`; the
runtime's navigation in place gets 204 with `X-Templstack-Redirect`, and
follows it in place; another method, a form post included, gets the status and
`Location`. The runtime fetches a link in place only when a page pattern covers
its path: a rule over a page (`/posts/latest` beside `/posts/{id}`) is followed
in place, while a link to `/blog/1`, which no page covers, loads as a document
and the browser follows the 308. `ui.Rules` adds nothing to the page list;
link to the new paths from your own pages.

A header rule's headers are set before the handler runs, on every answer of its
paths, a redirect rule's included (`Strict-Transport-Security` on a redirect);
the handler may replace them. A rule's `Content-Security-Policy` and
`X-Frame-Options` count in the page's head digest, so a link from a page under
another policy loads as a document. A rule may not set `Cache-Control`, the
cache fields CDNs obey in its place (any name ending in `-Cache-Control`, such
as `CDN-Cache-Control`, `Surrogate-Control`, `Edge-Control`), `Content-Type`,
`Content-Length`, `Content-Encoding`, `Content-Range`, `Content-Location`,
`Location`, `Vary`, `ETag`, `Last-Modified`, `Accept-Ranges`, `Allow`,
`Set-Cookie`, any `X-Templstack-` header or a hop-by-hop one
(`docs/securityanswers.md`). `Content-Language` and `Content-Disposition` pass.

Every mistake panics when `ui.Rules` is called, naming the rule: `ui.Rules: rule
1 (Path "/old"): Status 0: a redirect rule needs 301, 302, 303, 307 or 308`.
Also a method or host in `Path`, a path under `/_templstack/`, two redirect
patterns the mux finds conflicting, a wildcard `Path` does not have, one outside
the destination's path, a destination the redirect rule refuses and a header
above. A loop among the redirect rules panics too, naming its rules, found by
following each rule's destination through the rules: `ui.Rules: redirect loop:
rule 1 (Path "/a") -> rule 2 (Path "/b") -> rule 1`, and so do `/old` to
`/old?x=1` and `/{rest...}` to `/new/{rest...}`. A loop through the handler
(a destination the handler redirects back) is not seen.

Middleware or a rule: middleware is code for a directory of the tree, its
pages, endpoints, procedures and shards; rules are data for paths, pages or
not, across the site. Headers for one directory's pages fit either; old paths
with no directory, and site-wide headers, fit rules. Not there: rewrites, and
conditions on host, method, cookie or header.

# Design

## Context

The generated `Handler()` redirects a path in another spelling with 307
(`templstackCanonical`), serves the browser files, asks the mux whether a
pattern matches (`templstackFound`, `mux.Handler` over GET and the methods
endpoints list) and hands the request to the mux. Mux patterns never end in
`/`: a page `/about` is `GET /about`, a rest page adds `GET /about/{p...}`.
App-wide settings (`ui.Hosts`, `ui.Rules`) wrap the handler at request time;
the generator reads directives only.

## Goals / Non-Goals

**Goals:** one address form per tree, chosen at generation; one redirect for
any request; mux patterns, `pages.js`, `TreeSpec.Pages` and the conflict
checks unchanged.

**Non-Goals:** a request-time setting; form handling for `ui.Page` mounted on
an application's own mux; teaching `ui.Rules` the form (a rule matches the
path as sent).

## Decisions

- **Directive in the root package.** `//templstack:slash` is read like
  `//templstack:group` and `//templstack:links` (above the package clause).
  A setting in Go code would need the generator to evaluate code; a
  directive is what the generator already reads.
- **A step before the mux, routes marked by a wrapper type.** The generated
  file declares `templstackForms`, an `http.Handler` wrapper registered
  around every page (default tree) or around every page and endpoint that is
  not file-like (slash tree). The step asks `mux.Handler` for the path or the
  path without its final slash and recognises a marked route by a type
  assertion: the mux's own redirect handlers and unmarked routes fail it.
  Alternatives: registering a second pattern per route (`GET /about/`) would
  double the patterns and break the conflict check's assumptions and
  `pages.js`; a second mux would be a second router.
- **Serving the slash form.** A slash path whose trimmed form reaches a marked
  route is served through a copy of the request without the slash, the
  address as sent kept in the context under a key type of the generated
  file. The wrapper's `ServeHTTP` puts it back (and clears the key) before
  middleware, so everything after sees `/about/`, with the mux's path values.
- **Redirect answer.** One call, `RouteRedirect` of the support package, for
  both the spelling and the form redirect: `http.Redirect` with 307 or 308,
  or, for a `GET`/`HEAD` of navigation in place, the framework's 204 answer
  with the build, `Vary: X-Templstack-Navigate` on both. The runtime never
  fetches a path in another spelling in place (its matcher refuses it), so the
  spelling redirect's answer only changes in that unused case.
- **File-like routes** are decided at generation from the route without its
  tail: a route with a rest or optional parameter is never file-like. In a
  default tree every page is marked, file-like or not, so `/feed.xml/` is
  redirected; in a slash tree file-like routes are not marked, so
  `/robots.txt/` is a 404.
- **Encoded slash and dot.** A path holding `%2F` or `%2E` (left as data by
  the canonical step) is never redirected by the form step; serving the
  slash form of such a path still works, so a typed link like `/tags/a%2Fb/`
  is served.
- **Links** append `/` as the outermost step, after the shadow and browser
  files checks, which read segments.
- **Browser** drops one trailing slash before matching and before comparing
  current marks, in both forms of tree: the server redirects the other form,
  so the browser does not need to know the form.

## Risks / Trade-offs

- [A default tree's `/about/` changes from a 404 to a 308] → documented; the
  error page was never the intended answer.
- [308 is cached by browsers for good] → documented: changing the form of a
  deployed site leaves visitors with the old redirect.
- [Under `ui.Rules` a path in another spelling and the other form gets two
  redirects: the rules' 307 for the spelling, then the handler's 308] →
  documented; `ui.Rules` does not know the form.
- [`r.Pattern` shows the pattern without the slash in a slash tree] →
  documented.

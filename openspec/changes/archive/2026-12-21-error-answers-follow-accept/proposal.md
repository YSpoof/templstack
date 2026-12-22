# Proposal

## Why

A path value a handler cannot take (an escaped dot, slash or NUL, an int that
does not parse) answered the plain 404, while a path that names nothing in the
same directory answered the directory's error page: the two differed, so a
guarded handler's pattern showed through the middleware. And the error page was
written to every client that asked a page's address, API clients and `fetch`
included, which want the status and no markup. The answers of every failure are
now decided in one place from what the request asks for.

## What Changes

- `routing` MODIFIED "Endpoints": a handler's path value that does not decode
  answers exactly as a path that names nothing under the same directory, written
  behind the middleware that already ran (generated:
  `templstackui.RouteNotFound(templstackNotFound).ServeHTTP(…)`), whatever the
  method and `Accept`; a raw value never reaches a handler; a catch-all segment
  that is exactly `%2F` names nothing.
- `routing` MODIFIED "Endpoint methods" and "Other methods on a page URL": the
  405 of a method a route does not take keeps `Allow` and carries
  `Cache-Control: no-store` unless the chain set one; a handler that lists its
  methods shows its pattern whatever the value, a bad one included (a documented
  difference from a path that names nothing, which answers 404).
- `routing` MODIFIED "Error page": the page goes to the requests that ask for
  it.
- `routing` ADDED "An error answer follows Accept": a `GET` or `HEAD` that is no
  page data request gets the error page only with no `Accept` header or one that
  names `text/html` or `application/xhtml+xml` with a quality above 0; any other
  gets the plain no-store answer; both carry `Vary: Accept`, once. One function
  decides it for every error answer. A view navigation gets the page as before.
- `forms` ADDED "A form post's failure is plain": a failure answered to a form
  post, or to any request other than a `GET`, `HEAD` or view navigation, is the
  plain answer; a post to a page that ends in `NoPage` or `ui.Fail(404)` answers
  as a post to an unknown path.
- `client-navigation` ADDED "The runtime asks for a page document with
  Accept: text/html": in-place navigation, prefetch, refresh and the development
  check send it; data requests send none.
- `test-helpers` MODIFIED "What each request carries": `Navigate` and
  `NavigateFrom` send `Accept: text/html` as the runtime does; `Get` sends none.

Documented, no requirement: `@ui.NotFound(c)` shows the author's content `c`
with status 404 under any `Accept` (a page that renders answers whatever
`Accept` says), so a page that must answer exactly as a path that names nothing
ends in `ui.Fail(404)` (or its resource's `cx.Fail(404)`).

## Impact

Specification only: no code, no docs, no tests are changed here. Not run: no
Chrome case covers an in-place navigation to a missing page showing the error
page; the regeneration of the whole tree and the full suites happen at
integration.

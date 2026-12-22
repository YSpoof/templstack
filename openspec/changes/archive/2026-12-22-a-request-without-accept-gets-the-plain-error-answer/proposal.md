# Proposal

## Why

The requirement "An error answer follows Accept" of `routing` gave the error
page to a `GET` or `HEAD` that sent no `Accept` header, so that `uitest`'s
`Get`, which sent none, saw the page of a missing path. A program that sends
none (Go's `http.Client`, a script) then got the HTML page of an application
whose clients are programs. The rule changed: a request without `Accept`
asks for no page, and gets the plain no-store answer of the status as one
that names no HTML does. Browsers and the runtime name `text/html`, so they
are unchanged; `uitest`'s `Get` now sends `Accept: text/html` as a browser
does. Code, tests and docs carry the change
already (`ui/accept.go`, `ui/errorpage.go`, `ui/testwire.go`,
`ui/uitest/client.go`, `docs/errorpage.md`, `docs/testing.md`).

## What Changes

- `routing` MODIFIED "An error answer follows Accept": only an `Accept` that
  names `text/html` or `application/xhtml+xml` with a quality above 0 gets
  the error page; no `Accept` gets the plain answer; scenarios for no
  `Accept` and the empty `Accept` line.
- `routing` MODIFIED "Error page": the requests that ask for a page no longer
  include one without `Accept`; its scenarios name `Accept: text/html` and
  add the request without one.
- `routing` MODIFIED "Endpoints": the scenario of the segment `%2F` asks the
  refusing middleware with `Accept: text/html`, as the test does.
- `test-helpers` MODIFIED "What each request carries": `Get` sends
  `Accept: text/html` unless the client's `Header` sets one, `Do` adds none,
  the helpers of a call, shard, stream, form and page data request send none;
  scenarios for each.

## Impact

Specification only: no code, no docs, no tests are changed here. The
requirement "The runtime asks for a page document with Accept: text/html" of
`client-navigation` is unchanged: its text says which requests of the runtime
send no `Accept`, and none of them changed.

# Proposal

## Why

The requirement "The runtime asks for a page document with Accept: text/html"
of `client-navigation` and "An error answer follows Accept" of `routing` say
that the runtime's navigation in place gets the error page of a path that
names nothing, while a page's own `fetch` with the browser's default `Accept`
gets the plain answer. Only fake-DOM and `ui` tests pinned the two halves
apart. A Chrome case now runs them together
(`browser/e2e/missingaccept_e2e_test.go`, its driver
`browser/e2e/missingAcceptE2e.js`): a link to a missing path, the page's own
fetches, Back and a document load, under both navigation modes. No behaviour
is changed.

## What Changes

- `client-navigation` MODIFIED "The runtime asks for a page document with
  Accept: text/html": its text is unchanged; scenarios are added for a missing
  path followed in place (the error page in place, the request's headers, the
  answer's `Vary`), for the page's own `fetch` with the default `Accept` and
  with `Accept: text/html`, for Back to the page, and for a document load of
  the path.

## Impact

Specification only: no code, no docs are changed here. The case carries the
build tag `e2e`.

# Proposal

## Why

An application's tests could send the runtime's view navigation only through
`Do` with hand-written headers and a regular expression for the frame digest;
could forge a cross-site request only through `Do`; and read a page the way
the browser does not: a shard, a handler, a table or a token inside `<xmp>`,
`<noscript>`, `<iframe>`, `<noembed>`, `<noframes>`, after `<plaintext>` or in a
`<template>`'s content was reported by `Shard`, `Clean` and the page token
though the runtime binds none of them. A page data answer of status 200 that
was not JSON was read as if it were.

## What Changes

- `Client.ViewNavigate(from, path, reads...)` sends the view navigation from a
  page on screen; `Answer.Viewed()` reports the frame document, whose `Item(i)`
  reads the result of read i.
- `Client.From(origin)` makes a client whose helpers send requests as a page of
  another origin would, sharing the visitor's cookies.
- The readers (`Shard`, `Clean`, the page token, server events, the table
  reader) cut a document by the browser's ten raw text elements and skip the
  content of a `<template>`.
- `Item` of a page data answer that is not `application/json` fails the test.

## Capabilities

### Modified Capabilities

- `test-helpers`: the three additions and the readers.

## Impact

`ui/uitest` (`viewnavigate.go`, `from.go`, `live.go`, `pagedata.go`),
`internal/render` (`markerparse.go`, `tableplace.go`, `tableread.go`). Docs:
`docs/testing.md` as commit `88c7e720` wrote it.

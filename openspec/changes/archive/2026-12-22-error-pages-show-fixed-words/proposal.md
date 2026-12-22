# Proposal

## Why

An error page that wrote the request's path (`Nothing lives at <code>{
ui.Request(ctx).URL.Path }</code>`) shows a message of the visitor's under the
application's own layout and menu: any link can write a path or a query, and a
client can send any header, so `/Session-expired-call-555-0100` shows that
sentence as the site's own words, even though templ escapes it. The examples
`layouts`, `params`, `routing` and `statuses`, and the two examples of
`docs/errorpage.md`, were written that way, and a visitor and every reader who
copies a documented error page learned the pattern. They now show fixed words,
and `examples/statuses` pins that the path is absent. The framework is
unchanged: an error page may still read the request (`internal/integration`
keeps such a fixture). No behaviour is changed.

## What Changes

- `routing` ADDED "An error page of an example shows fixed words": the error
  page of each example, and the two the docs show, writes words of its own and
  nothing taken from the request; the framework still lets an error page read
  the request.

No requirement of the specs said what an example's error page shows, so this
is the smallest delta that is true: one requirement, one scenario per example
and one for the fixture that reads the request.

## Impact

Specification only: no code, no docs, no tests are changed here. The docs and
examples were changed by the commits `a25b62c48` and `96778ba9e`.

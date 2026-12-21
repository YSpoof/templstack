# Proposal

## Why

The runtime's navigation in place names the head on screen in
`X-Templstack-Head`, and the server answers a page of another head with the
short answer (`204`, the build in `X-Templstack-Page`, no body), on which the
runtime loads the address as a document. `uitest` sent no such header, so a
test of a navigation from a page of another head got the page whole, which
the runtime never gets, and could not tell the short answer from a redirect.

## What Changes

- `test-helpers` ADDED "Navigating in place from a page on screen":
  `Client.NavigateFrom(from, path)` sends `Navigate`'s request plus the head
  digest of `from` as the runtime reads it; `Answer.LoadsDocument()` reports
  the short answer.
- `test-helpers` MODIFIED "Loading pages": `Navigate` names no page on screen
  and always gets the page whole.
- `test-helpers` MODIFIED "Sending the view navigation from a page on
  screen": `ViewNavigate` sends the head too; a destination of another frame
  and another head gets the short answer, and the frame document comes
  whatever head is named when the frame matches.
- `client-navigation` MODIFIED "The server's short answer loads the address as
  a document": a sentence on what a test sees (`NavigateFrom`, `LoadsDocument`).
- Documentation only (no requirement): `docs/navigation.md` says that where an
  application's head depends on state, the first navigation in place after the
  state changed is a document load.

## Impact

Specification only: no code, no docs are changed here. Code and tests are in
`ui/uitest` (`client.go`, `viewnavigate.go`); the server side
(`ui/render.go` `otherHead`, `answerDocument`) is unchanged.

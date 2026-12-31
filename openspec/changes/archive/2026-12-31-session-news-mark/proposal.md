## Why

Tabs hear of a session change from an answer's header or from the visitor tag
of a document that starts. A plain `net/http` handler's answer to a document
load is seen by no script, and pages of no visitor ignore each other's tags, so
such a change may reach no other tab. The mark, a cookie the server leaves, is
what the next page reads; a page without the runtime needs a script of its own
to read it.

## What Changes

- A document that starts the runtime and finds the mark
  (`__Host-templstack-news` or `templstack-news`) deletes it and sends one
  message with the tag null instead of its page's tag; it then knows no tag.
- A page shown from the back-forward cache takes the mark too.
- `ui.SessionNewsScript()` writes the script of a page without the runtime,
  which takes the mark and tells the other tabs.
- The news script looks again on a page shown from the back-forward cache, and
  `ui.SessionNewsScript()` writes nothing in a shard's own answer.
- `ui.SessionChanged(w, r)` and `cx.SessionChanged()` tell of a change of an
  application's own session: by the header to a call of the runtime, by the
  mark to a request it did not send, and to a navigation by both from
  `ui.SessionChanged` and by the header from `cx.SessionChanged()`. `ui.SetCookie` and `ui.Cookie` refuse the mark's name.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `live-shards`: ADDED "The mark of a session change", "A page that finds the
  mark tells the other tabs", "The script element of a page without the
  runtime", "The script of a page without the runtime"; MODIFIED "Back-forward
  cache", "News of a session change between a browser's tabs", "What a tab does
  with another tab's news", "Other connections of a changed session".
- `sessions`: ADDED "An application tells of its own session change", "A
  procedure or a form tells of the session change"; MODIFIED "Failed answers
  carry no cookies", "Cookie flags", "Cookie names and values", "Cookie form
  per request".

## Impact

`browser/sessionMark.js` and `browser/sessionNewsScript.js` (new),
`browser/sessionNews.js`, `ui/sessionnewsscript.go` (new public
`ui.SessionNewsScript`), `ui/sessionchanged.go` (new public
`ui.SessionChanged` and `(*ui.Cx).SessionChanged`), `ui/cookie.go`.

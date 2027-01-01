## Why

A refresh of the page in place, and the render after a write of a render key,
carried what was entered into whatever page the server answered with. When the
session changed in another tab or ended meanwhile, that is another visitor's
page: one visitor's typed text, choices, open dialogs and focus appeared in it.

## What Changes

- Both keep what was entered, opened or focused only in a page of the same
  visitor tag, or when the page replaced named no visitor (typed while signed
  out, then signed in). `?` (a page a shared cache may keep) is a visitor of its
  own; a page whose tag cannot be read takes nothing. Pages without a tag on
  both sides are unchanged.
- A refresh into another page keeps the scroll position alone.
- A render after a write into another page keeps the address and the scroll
  alone. Where that would lose something entered that no address or storage
  holds, a render of typed text and a script's move leave the page on screen; a
  visitor's move shows the page and discards it.
- The cost: a new session of the same person changes the tag, so what they typed
  is dropped then, unless the application names the visitor with
  `ui.SnapshotVisitor` by a value that survives the renewal. An application with
  a session cookie of its own that never calls it has no tag, and nothing changes
  for it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: MODIFIED "What a refresh keeps", "What a refresh does not
  keep", "Focus after a refresh", "Open dialogs and popovers after a refresh".
- `url-state`: MODIFIED "What a render after a write keeps", "Typed text is
  rendered behind the field it was typed into", "A move is the visitor's or a
  script's".

## Impact

`browser/navigateRefresh.js`, `browser/navigatePage.js`,
`browser/navigateWritten.js`, `browser/carryView.js`, `docs/refresh.md`,
`docs/urlstatewrites.md`, `docs/reference.md`, the doc comments of
`ui.RefreshPage` and `ui.SnapshotVisitor`. No API changes.

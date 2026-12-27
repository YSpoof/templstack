## Why

The audit of the browser modules found a page that a navigation in place
showed without its content, leave guards that were not asked, or were asked
for a navigation the visitor had not been asked about, a snapshot record that
outlived the value that replaced it, and a kept element whose markers were
reported to nobody. It also found a live connection that outlived a session
ended before the connection was registered.

## What Changes

- A destination that would place a declared shadow root
  (`<template shadowrootmode>`) loads as a document, whether the server or the
  page's view rendered it. An `ssr=false` page is exempt.
- A `ui.Go` or `ui.Replace` that loads a document asks every leave guard, also
  where only the fragment goes on a page with URL state.
- A back or forward that the driver shows or loads asks every leave guard, also
  to an entry the driver does not know and, from a page that showed a flash, to
  a fragment of the address on screen.
- A refused question leaves no layout's question pending; a redirect, or a back
  or forward that is not asked, that replaces a navigation under way asks no
  layout's guard.
- A `ui.Go` whose navigation never began, and an accepted back or forward that
  never began, leave the next navigation asked.
- A session storage that refuses a snapshot record holds no record of that
  entry.
- In development a whole kept element that holds only a block, rows or the page
  region marker is reported too.
- A live connection belongs to the session its request carried from the
  request's arrival: one whose session ends during its checks connects again.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: ADDED "A destination that declares a shadow root loads
  as a document", "A document load the runtime starts asks every leave guard",
  "A navigation that never began leaves the next one asked"; MODIFIED "Leave
  guard on back and forward", "What the leave guard never asks", "Leave guards
  of the layouts".
- `snapshots`: MODIFIED "Storage of snapshots".
- `browser-runtime`: MODIFIED "A kept element is not bound".
- `live-shards`: MODIFIED "Other connections of a changed session".

## Impact

`browser/navigateSwap.js`, `browser/navigatePage.js`, `browser/navigateView.js`,
`browser/navigatePending.js`, `browser/navigateApi.js`, `browser/snapshot.js`,
`browser/keep.js`, `ui/liveserve.go`, `ui/livehub.go`.

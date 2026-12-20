# Proposal

## Why

Three branches merged after the last specification pass, with no change of
their own:

- `rx.Dispatch` in the function of an `Effect` that awaited dispatched from an
  element a live update had removed meanwhile; the earlier change `the-last-
  pieces-before-pin-39` wrote that as a limit.
- A field with a waiting write (`Debounce`, `Lazy`) and the focus lost its
  typed text, or wrote the address of the entry left, at a back or forward;
  and a stopped traversal from a flashed page to another state entry of its
  page left the address and the screen disagreeing.
- Render keys: the entries of the signal table of the page region were bound
  with the page's context, so after a navigation in place to another address
  of the same page the key was bound to the old region's signal and a write of
  another key wrote the old value back; a function literal called during the
  render was not a read; a key given to a component the generator does not read
  warned without telling the author what to do; `dropWrites` kept a change held
  back while writes were paused. The fresh-load check no longer carries the
  default-value skip (`defectDefaultMark`).

## What Changes

- `client-reactivity`: "Dispatching from an Effect": an `Effect`'s event after
  its element left the document starts at the first node of the path the run
  started with still in the document; the limit of the earlier change is gone.
- `url-state`: "Pending writes and navigation": on back or forward the waiting
  write is made first (effects of the state left run once with the typed
  text), its address write is dropped, then the entry reached is shown as it
  was; within the page, to another page, from a flashed page, to a document
  (both drivers), to another document (Navigation API); the leave guard's
  refusal; `dropWrites` drops a change held back while writes are paused.
  "Render keys": a function literal called during the render is a read; the
  region's entries are bound with the region's context. "The generator warns of
  a Set of a render key" and "...of a field bound to a render key": the warning
  for a component the generator does not read. "A flash goes with the next
  navigation": a stopped traversal loads the entry reached as a document. "A
  navigation that changes a render key shows the page": the fresh-load steps of
  the list page, none skipped.
- `browser-runtime`: "A navigation in place writes the focused field": back and
  forward make it first.
- `client-navigation`: "Which links are current": the default-value scenario no
  longer names the machinery of a known difference.

## Impact

`browser/effectMarker.js`, `browser/navigatePage.js`, `browser/navigateApi.js`,
`browser/navigateHistory.js`, `browser/handlers.js`, `browser/model.js`,
`browser/urlState.js`, `browser/region.js`, `browser/runtime.js`,
`internal/templgen/renderkeys.go`, `internal/templgen/renderkeyrewrite.go`,
`internal/templgen/implicit.go`; docs `handleroptions.md`, `urlstate.md`.
Specs `client-reactivity`, `url-state`, `browser-runtime`, `client-navigation`.
No code in this change.

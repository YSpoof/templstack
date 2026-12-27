## 1. A declared shadow root loads as a document

- [x] 1.1 A destination that declares one in its page region, or in layouts that replace those on screen, loads as a document; one in the layouts that stay is shown in place (`browser/test/navigate.regionBounds.test.mjs`: `a destination that declares a shadow root in its page region: loads as a document`, `... in layouts that replace those on screen: ...`, `... in the layouts that stay: is shown in place`)
- [x] 1.2 A view whose render declares one goes to the server, whose page loads as a document (`browser/test/navigate.viewFallback.test.mjs`: `a view whose render declares a shadow root: the server navigation, which loads the document, once`)
- [x] 1.3 An `ssr=false` page is shown by its boot, by its view and by the server's whole page (`browser/test/bootView.shadow.test.mjs`: `an ssr=false page whose view declares a shadow root is shown by its boot, and by a link to it`, `the server's whole page of an ssr=false page that declares a shadow root is shown in place too`)

## 2. The leave guard

Node cases are in `browser/test` `navigate.guard.test.mjs` unless named.

- [x] 2.1 A go that drops the fragment of the address on screen asks, on a page with URL state too, and a layout's guard before the document load (`history: go from a fragment to the same URL without it asks on a page with URL state too`, `api: ...`; `navigate.regionBounds.test.mjs`: `go from a fragment to the same URL without it asks the layout's guard before the document load`)
- [x] 2.2 A back to an unknown entry of the page's URL state asks (`api: a back to an unknown entry of the page's URL state loads a document: asked when cancelable`)
- [x] 2.3 From a flashed page a forward to a fragment asks (`browser/test/navigate.flashed.test.mjs`: `api: from a flashed page a cancelable forward to the entry of a fragment asks the leave guard; kept, nothing is fetched or loaded`, `... to an unknown entry of a fragment ...`)
- [x] 2.4 A refused question leaves nothing to ask (`navigate.regionBounds.test.mjs`: `a redirect after a refused question asks no layout's guard`)
- [x] 2.5 A redirect, or a back, that replaces a link still loading asks no layout's guard (`navigate.regionBounds.test.mjs`: `a redirect that replaces a link still loading asks no layout's guard`, `a back that replaces a link still loading asks no layout's guard`)
- [x] 2.6 A go, and an accepted back, that the page cancelled leave the next navigation asked (`api: after a go whose navigation the page cancelled, the next navigation is asked`, `api: after an accepted back to an unknown entry that the page cancelled, the next navigation is asked`, `api: after an accepted back that the page cancelled and answered with replaceState, the next navigation is asked`)

## 3. Snapshot records and kept elements

- [x] 3.1 A storage that refuses a record holds none of that entry (`browser/test/snapshot.test.mjs`: `a storage that refuses an entry's new record does not keep its old one`, `a storage that refuses the index holds no record the index does not name`, `a storage that refuses writes keeps the values in memory`, `a full storage drops the oldest records and tries again`)
- [x] 3.2 Development reports a kept element that holds a block, rows or the page region alone (`browser/test/runtime.keep.test.mjs`: `development reports a kept element that holds a block alone`, `... rows alone`, `... the page region alone`)

## 4. A live connection and a session ended under it

- [x] 4.1 A session ended during the checks, or while the body arrives, ends the connection after its open frame (`ui` `TestLiveSessionEndedDuringChecks`, `TestLiveSessionEndedDuringBody`; `TestLiveSessionEndedReconnects` for the open ones)
- [x] 4.2 One that kept no name ends without a frame, which the page takes for a loss (`ui` `TestLiveSessionEndedDuringChecksKeepsNothing`; `browser/test/live.test.mjs`: `a line over 4 KiB without its end, a bad first frame or 45 s of silence end the connection as lost`)

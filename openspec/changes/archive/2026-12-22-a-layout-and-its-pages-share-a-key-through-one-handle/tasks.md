## 1. The handles on the server

- [x] 1.1 The three constructors check the key when the package starts (`rx` `TestHandleConstructorsCheckTheKey`)
- [x] 1.2 Every `Use` of one handle is one declaration, each started from the request, the binding carrying `shared` (`rx` `TestHandleUsesShareTheKey`, `TestHandleRenderKey`)
- [x] 1.3 A handle shares only with itself, in a shard `Use` panics (`rx` `TestHandlePanics`)
- [x] 1.4 The layout's box and the list page, and a `csr=false` page, on the server (`examples/page_modes` `TestSharedQueryOnTheServer`)

## 2. The generator

- [x] 2.1 A layout and its page share keys through handles, the page's view and the render key written from the handle (`internal/templgen` `TestSharedKeyThroughOneHandle`)
- [x] 2.2 A handle beside a direct call is refused in a tree, with the handle hint (`TestSharedKeyRefusals`); every message of the checks ends with it (`TestKeyDeclaredByLayoutAndPage`, `TestKeyTwiceAfterAReturn`, `TestKeyDeclaredTwice`)
- [x] 2.3 A handle and a direct call in one template, two handles of one key, a key outside the rule (`TestErrors`: `sharedmixed`, `stateclash`, `statekey`)

## 3. The browser

- [x] 3.1 The bindings of a handle are one signal, the entry outlives the page region, the write back ends with the last declaration, the render flag is the OR (`browser/test/urlState.shared.test.mjs`: the first four tests)
- [x] 3.2 A binding that is not shared is refused with the way to share (`urlState.shared.test.mjs`: `a direct binding and a handle's, or two handle bindings of another initial, are refused with the way to share`)
- [x] 3.3 A snapshot handle's bindings, and a page's view (`urlState.shared.test.mjs`: `a snapshot handle's bindings are one signal too`, `a page's view handle follows the layout's signal both ways`)
- [x] 3.4 The list page in Chrome, with Back and Forward, and in the differential test (`examples/page_modes` `TestSharedQueryInTheBrowser`, `TestDifferPageModes`); an `ssr=false` page (`TestSharedQueryOnABrowserRenderedPage`)

## 4. The fix round

- [x] 4.1 A joining binding writes on its first run, for a region the server rendered and for one a view rendered (`browser/test/navigate.sharedKey.test.mjs`: the first two tests)
- [x] 4.2 A layout's snapshots survive a navigation in place and are restored on Back and Forward, shared or its own, in Node and in Chrome (`navigate.sharedKey.test.mjs`: the third test; `TestSharedSnapshotInTheBrowser`)
- [x] 4.3 The warning of a layout's `Set` or `Bind` of a key a template inside it reads as a render key (`internal/templgen` `TestSharedKeyLayoutEditWarns`)
- [x] 4.4 A handle the generator cannot read, a `Use` in a shard, an error page and an `ssr=false` page with a handle, a direct call on an `ssr=false` page (`TestErrors`: `statehandleshapes`, `statehandleshard`; `TestSharedKeyThroughOneHandle`, `TestSharedKeyRefusals`)
- [x] 4.5 Two handles of one key on the server (`rx` `TestHandlePanics`: `two handles`)
- [x] 4.6 A joining URL-state binding gives the entry the address's value, so a shard of the new region asks nothing (`navigate.sharedKey.test.mjs`: `a region shard that takes the shared URL state asks nothing after a swap: the region was rendered for the address's value`; `urlState.shared.test.mjs`: `a page view's handle follows the layout's signal both ways`)
- [x] 4.7 Back to an entry without a record shows the initial values (`navigate.sharedKey.test.mjs`: `back in place to an entry without a record sets the layout's snapshots to their initial values, as its document load shows`)

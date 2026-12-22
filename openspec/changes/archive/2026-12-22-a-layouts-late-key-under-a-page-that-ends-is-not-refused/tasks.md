## 1. The check of a route tree

- [x] 1.1 A layout's key after its children is left out of the chain's check under a page that ends the render unconditionally, whichever layout declares it (`internal/templgen` `TestKeyTreeEdges`: `testdata/keyedge/ends`)
- [x] 1.2 Three layouts and a page that declare one key: the later two layouts and the page are refused, each naming the first layout (`TestKeyTreeEdges`: `three`, `three/deep`)
- [x] 1.3 A `csr=false` page is refused like any (`TestKeyTreeEdges`: `csroff.templ`)
- [x] 1.4 A page written as a Go function and a key declared through a component of another package are not refused (`TestKeyTreeEdges`: `gopage.go`, `foreign.templ`, `shared`)
- [x] 1.5 A page's key after a return that may run is not refused (`TestKeyTreeEdges`: `afterreturn.templ`)
- [x] 1.6 The errors of one place come in one order, sorted by their text (`TestKeyTreeOnePlaceKeepsItsOrder`: `testdata/keyoneplace`)

## 2. Other scenarios of the same unit

- [x] 2.1 A server's 413 in place fails the form, its body neither read nor shown (`browser/test/form.test.mjs`: `a submission answered 413 fails with status 413 and its body is neither read as errors nor shown`)
- [x] 2.2 `ui.CanonicalPath` of a request `http.StripPrefix` rewrote is the path of the tree's 307, without the prefix (`ui` `TestCanonicalPathAfterStripPrefix`)
- [x] 2.3 Visible links inside a shadow tree are not watched, a press, a hover and a touch fetch them (`browser/test/navigate.shadowLink.test.mjs`: `a link inside a shadow tree is not watched for visible; a press, a hover and a touch fetch it`)

# Tasks

## 1. Peek

- [x] 1.1 On the server `Peek` gives what `Get` gives, after a `Set` and for a derived value (`rx` `TestPeekReadsAsGet`)
- [x] 1.2 `Peek` translates to `$.peek`, and an expression that only peeks is not reactive (`internal/transpile` `TestPeek`)
- [x] 1.3 In the browser an effect or a computed that peeks subscribes nothing; under an optimistic layer it reads what `get` reads (`browser/test/expr.peek.test.mjs`)
- [x] 1.4 `Peek` through a pointer is refused as `Get` is (`internal/transpile` `TestRejected`, `testdata/rejected/paths.go`)
- [x] 1.5 A peek is no read of state for a declaration from state and for a `Derived`, which then reads no state (`internal/templgen` `TestStaleDeclarations`, `testdata/staledecl/peek.templ`; `TestRenderKeys`, `renderkeys.golden`)
- [x] 1.6 A peek in markup and inside a block is an error, in a seed, a handler and an `Effect`'s function it is not (`internal/templgen` `TestErrors` case `peek`)

## 2. Render keys

- [x] 2.1 A key peeked in a seed, a helper's argument or a `Derived` is no render key; one also read with `Get` in a statement is, and its `Set` warns (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`)
- [x] 2.2 A dialog opened by its address, seeded with `Peek` and followed by an `Effect`, has no render key (`internal/templgen` `TestRenderKeyPeek`, `Dialog`)
- [x] 2.3 A search that seeds a `State` with `v.Get()` has a render key and its `Bind` warns with the seed's way out; the same with `v.Peek()` has none (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`, `renderkeys.golden`)
- [x] 2.4 A field bound to a key given to a component the generator does not read warns with the form for such a component (`internal/templgen` `TestRenderKeys`, `renderkeys.golden`, `once.templ`: `Typed`)
- [x] 2.5 The function `ui.OncePerRequest` runs counts as a read of a key (`internal/templgen` `TestRenderKeyOncePerRequest`)
- [x] 2.6 `templstack generate` prints one note per package with render keys, none for a package without, exit status and warnings as before (`cmd/templstack` `TestRenderKeysNote`)
- [x] 2.7 `-explain` lists the keys under each page and component, `-explain=all` too, `-json` carries `renderKeys` (`cmd/templstack` `TestExplainRenderKeys`, `TestExamplesExplainAll`)

## 3. Shard rides

- [x] 3.1 An instance over the call's room takes over nothing: a debounced change keeps its wait, a request under way is not aborted, the refresh follows once (`browser/test/shard.rideNotes.room.test.mjs`)
- [x] 3.2 A ride covers a request under way that it aborts, and sends the values once when it shows nothing or fails (`browser/test/pins.rideTakesOver.test.mjs`)
- [x] 3.3 A ride that ends after its owner was released schedules nothing (`browser/test/shard.rideNotes.test.mjs`: `a covering ride of a released owner schedules nothing when it ends`)
- [x] 3.4 A deferred load or a poll that a ride took over goes out again as a load (`browser/test/shard.rideNotes.test.mjs`)

## 4. Constant option values

- [x] 4.1 A constant option value reads CRLF and a lone CR as LF and NUL as U+FFFD, but not what a numeric reference writes (`internal/templgen` `TestBoundSelectAttrValue`)

## 5. Navigation and marks

- [x] 5.1 The status after a back within URL state, a failed and an aborted navigation is the one of the page on screen (`browser/test/pins.statusAfterBack.test.mjs`)
- [x] 5.2 A link inside a wholly kept element is marked on a first load and after a body swap, a region swap and a refresh (`browser/test/pins.keptLinkMarked.test.mjs`)
- [x] 5.3 A handler's `Set` of a followed key marks the links once the address is written (`browser/test/pins.handlerSetMarks.test.mjs`)
- [x] 5.4 The application's own `pushState` and `replaceState` mark nothing anew (`browser/test/pins.appHistoryMarks.test.mjs`)

## 6. Form paths

- [x] 6.1 A path of eight fields through form helpers is followed, one of nine is not (`internal/templgen` `TestPathCutOff`)

## 7. Docs

- [x] 7.1 `docs/urlstate.md` ("Seeding from the address without a render key", "What the generator says"), `docs/reactivity.md`, `docs/reference.md`, `docs/packages.md` and `docs/structure.md` describe `Peek` and the notes (no test: documentation)

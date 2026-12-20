# Tasks

## 1. A page's State survives a render-key navigation

- [x] 1.1 The counter and the open flag are kept over a pager link, the draft seeded from `q` starts again when `q` changes, no effect runs for a kept or a restarted value, another page starts fresh, under both drivers (`browser/test/navigate.keepState.test.mjs`: `a render-key navigation keeps the region's State, and starts again a State seeded from a key it changed`)
- [x] 1.2 The same on a page its view rendered (`browser/test/navigate.keepState.view.test.mjs`: `a view's render-key navigation keeps the region's State, and starts again a State seeded from a key it changed`)
- [x] 1.3 A `State` seeded from a peeked key starts again when that key changes and is kept when another does (`browser/test/navigate.keepState.test.mjs`: `a State seeded from a peeked render key starts again when that key changes, and is kept when another does`; `browser/test/navigate.keepState.view.test.mjs`: `a view's State seeded from a peeked render key ...`)
- [x] 1.4 A branch's or a row's `State` starts again, the top level's is kept, and a component value chosen by code keeps nothing, said once in development (`browser/test/navigate.keepState.places.test.mjs`)
- [x] 1.5 When the region's `State` calls moved nothing is kept, said once in development, and the same calls again keep (`browser/test/navigate.keepState.test.mjs`: `when the region's States moved nothing is kept, said once in development`; `browser/test/navigate.keepState.view.test.mjs`: `a view's region whose States moved keeps nothing, said once in development`)
- [x] 1.6 After `page.Set(2)` wrote the address, a link back to `?page=1` compares with the address as written (`browser/test/navigate.keepState.test.mjs`: `after a write of a render key to the address, a link back to the rendered value is a render-key navigation`)
- [x] 1.7 Open dialogs and popovers, focus and selection are kept by `id`, the scroll goes to the top unless `noscroll`, another page keeps none (`browser/test/navigate.keepState.carry.test.mjs`)
- [x] 1.8 A shard whose argument is a kept `State` asks once for its value (`browser/test/navigate.keepState.shard.test.mjs`)

## 2. Classes of seed, sites and member k

- [x] 2.1 Each `State` call is classified by its seed on the server and in the view, with its site (`internal/templgen` `TestStateSeedKeys`, `testdata/statekeys`)
- [x] 2.2 Each template structure that holds a `State`, a component call, the children or a component value says so to the render (`internal/templgen` `TestVaryingStructures`)
- [x] 2.3 A render with a render key lists the page region's `State` in member `k`, none without (`rx/ref` `TestSeedKeysMember`)
- [x] 2.4 Member `k` is read whole by both readers, or the table is refused (`internal/render` `TestKeepMemberRead`; `browser/test/navigate.keepState.table.test.mjs`: `member k is read whole, or the table refused`)
- [x] 2.5 `$.seed` marks a view's `State` (`browser/test/navigate.keepState.table.test.mjs`: `$.seed marks a view's State with its seed's keys and its site and returns it`)
- [x] 2.6 A `State` of no wire type is never kept (`browser/test/navigate.keepState.table.test.mjs`: `a State listed with the type "?" ...`)
- [x] 2.7 The view's list of the region's `State` equals the server's (`internal/coherence/pages` `TestPagesCoherence`, `/keepsites?page=2`)
- [x] 2.8 In a clicked-through page, the kept values are what a visitor expects and a fresh load starts them all again (`browser/e2e/freshload` `TestFreshLoad`, page `list`: its `check`, the steps `more`, `type a list note`, `open the panel`, `expand row 2`)

## 3. Peek

- [x] 3.1 A key peeked in a peeked receiver's argument is no render key, one read with `Get` in the receiver is (`internal/templgen` `TestRenderKeyPeek`, `TestRenderKeys`, `testdata/renderkeys/peek.templ`: `Peeked`, `renderkeys.golden`)
- [x] 3.2 A `Peek` in a function literal that markup or a block runs is refused with the use that runs it; one in a literal kept for later or in a page-level statement is not (`internal/templgen` `TestErrors` case `peek`, `testdata/errors/peek/errors`)
- [x] 3.3 The receiver of a `Peek` is translated as any expression and one the translation cannot capture is rejected (`internal/transpile` `TestPeek`: `peekReceiver`; `TestRejected`, `testdata/rejected/paths.go`)
- [x] 3.4 A `Derived` that reads state only through `Peek` warns with its own text (`internal/templgen` `TestRenderKeys`, `renderkeys.golden`)

## 4. The render keys note

- [x] 4.1 `templstack dev` prints the note on the first generation and then only when the package's render keys changed (`cmd/templstack` `TestDevRenderKeysNoteOnChange`)
- [x] 4.2 A package the run left unwritten gets no note (`cmd/templstack` `TestRenderKeysNoteOnlyWritten`)
- [x] 4.3 `templstack generate -mark` prints it once, after the marks (`cmd/templstack` `TestMarkRenderKeysNoteOnce`)

## 5. Docs

- [x] 5.1 `docs/urlstate.md` ("Render keys", "Seeding from the address without a render key", "What the generator says") and `docs/reactivity.md` describe the kept `State`, `Peek` and the note (no test: documentation)

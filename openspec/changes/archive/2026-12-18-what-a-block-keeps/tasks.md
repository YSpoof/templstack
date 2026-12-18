# Tasks

- [x] 1.1 An untouched row stays, a changed row is morphed, the render's absent attributes are removed, the listed ones kept with their whole value: `browser/test/runtime.blockKeep.test.mjs` (a), (b)
- [x] 1.2 A row Keep does not mark follows the render: `runtime.blockKeep.test.mjs` (b, unmarked)
- [x] 1.3 Marks follow rows on reorder; a new key is a new element: `runtime.blockKeep.test.mjs` (c), (d)
- [x] 1.4 A whole re-render keeps the listed attributes: `runtime.blockKeep.test.mjs` (e)
- [x] 1.5 `Keep()` whole on a row and on a container: `browser/test/runtime.blockKeepLimits.test.mjs` (f)
- [x] 1.6 Without a key or an id: not kept, development mode says so: `runtime.blockKeepLimits.test.mjs` (g)
- [x] 1.7 Rows without a key; an element removed and added again; an if branch: `runtime.blockKeepLimits.test.mjs` (h)
- [x] 1.8 The development check is not upset by the keep attribute: `runtime.blockKeepLimits.test.mjs` (i)
- [x] 1.9 The browser's markup equals the server's with `Keep`: the coherence step case `KeepRows` (`TestBlocksCoherence`, `internal/coherence/blocks/steps_test.go`)
- [x] 2.1 `docs/reactivity.md`, `docs/scripts.md`; `openspec validate --all --strict`

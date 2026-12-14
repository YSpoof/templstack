# Tasks

## 1. Generation

- [x] 1.1 `on.Mount(handler func(), options ...Option)` in `on/triggers.go`; `on/on_test.go` counts it among the triggers (verify: `PKGS=./on/ scripts/test.sh`)
- [x] 1.2 Trigger `mount` in `internal/templgen/triggers.go` with its option message; `mount` takes no options in `internal/render/options.go`; `rx/ref` marker test (verify: `PKGS='./internal/... ./rx/...' scripts/test.sh`)
- [x] 1.3 Golden `testdata/golden/mount` (two mount handlers, a ref, a procedure, a stream's `Each`) and error fixtures `testdata/errors/mount`, `testdata/errors/mountevent`; existing goldens unchanged (verify: `TestGolden`, `TestErrors`)

## 2. Runtime

- [x] 2.1 `mount` in `browser/triggers.js`: a microtask after the binding pass, a `WeakMap` of elements to the references that ran; `mount: []` in `browser/options.js`; `markers.json` entries (verify: shared marker tests in Go and node)
- [x] 2.2 Node tests `browser/test/runtime.mount.test.mjs`: first bind, kept row, new row, two handlers on one element, removed or released before the run, morph fallback, page bind after a navigation with a kept element, a second pass on the same node, focus through a ref (verify: `scripts/capped.sh node --test browser/test/runtime.mount.test.mjs`; mutations without the memory or the connection check fail them)
- [x] 2.3 End-to-end `browser/e2e/mount_e2e_test.go` with `browser/e2e/mountE2e.js`: a keyed list rendered again several times; added rows take focus once, later renders leave it in another field (verify: `scripts/e2e.sh -run TestMountInTheBrowser`; fails without the memory)

## 3. Docs and example

- [x] 3.1 `docs/reactivity.md` (Triggers: `on.Mount`; `on.Once` after a render), `docs/shards.md`, `docs/templates.md`, `docs/reference.md`
- [x] 3.2 `examples/triggers`: a field focused with `on.Mount`, regenerated with `templstack generate`; its test checks the marker (verify: `PKGS=./examples/triggers/ scripts/test.sh`)

## 4. Review findings

- [x] 4.1 Rebase on `43fd8412`; generated files and goldens regenerated (no change)
- [x] 4.2 Rows need a unique key: docs, doc comment, node test of keyed, unkeyed and repeated-key rows
- [x] 4.3 Focus after a navigation in place under both drivers (verify: `scripts/e2e.sh -run TestMount -count=2`); design risk reworded to what Chrome showed
- [x] 4.4 Docs: back and forward, back-forward cache, on or inside a kept element, golden tree cited, Dispatch from `on.Mount`, order against `templstack:shard`, the loop on replaced elements
- [x] 4.5 Tests: once-trigger beside a mount, focus after a restore without `moveBefore`, `mount/` invalid, no extra wait in `mountE2e.js` (verify: `scripts/capped.sh node --test browser/test/runtime.mount.test.mjs`; a synchronous mount fails six tests)

## 5. Checks

- [x] 5.1 `openspec validate add-mount-trigger --strict`
- [x] 5.2 Whole `scripts/test.sh -count=1`; touched Go packages under `-count=2 -shuffle=on`; `scripts/e2e.sh -run TestMount -count=2`

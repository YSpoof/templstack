# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. One unit builds the change, in order; each task is a
commit.

Files of other units touched here, by function: `ui/assets.go` (`Assets`:
one hook), `ui/render.go` (`Scripts`: one attribute), `browser/embed.go`
(the embed list), `browser/bind.js` (`readWorker`, one line),
`browser/runtime.js` (`modules`, the end of `boot`),
`internal/dev/watch.go` (`watchPattern`), `internal/dev/loop.go`
(`ignoreFunc`).

## 1. Server (owner: `ui/serviceworker.go`)

- [x] 1.1 Add `ui/serviceworker.go`: `Worker`, `ServiceWorker` (validation, the wrapper, the context value), the served worker (build line and the built-in body or `Source`), the build module (`encoding/json/v2`, deterministic), the remover served by `Assets` (hook in `ui/assets.go`), the attribute in `Scripts` (`ui/render.go`), development mode; verify `ui/serviceworker_test.go`: every scenario of "The wrapper switches the worker on", "Public files are checked when wrapping", "The served worker", "The build module", "Removal by deploy" (the Go side) and "Development mode" (the Go side), with `PKGS=./ui/... scripts/test.sh`

## 2. Browser (owner: `browser/workerCache.js`, `browser/workerRemove.js`, `browser/workerRegister.js`)

- [x] 2.1 Add `browser/workerCache.js` (`serve(scope, build)`) and `browser/workerRemove.js` (`remove(scope)`), embedded (`browser/embed.go`); verify `browser/workerCache.test.mjs` (which also tests the removing worker) with a fake worker scope (events, caches, fetch, registration): every scenario of "The built-in worker precaches the build", "removes other builds", "serves only listed files"
- [x] 2.2 Add `browser/workerRegister.js` (`register(view)`), `readWorker` (`browser/bind.js`), the entry in `modules` and the hook at the end of `boot` (`browser/runtime.js`); verify `browser/workerRegister.test.mjs` and a boot test with a fake `navigator.serviceWorker`: every scenario of "Registering the announced service worker"; `browser/embed.test.mjs` passes

## 3. Development loop (owner: `internal/dev`)

- [x] 3.1 Add `.js` to `watchPattern` and `ignoreFunc`; verify the loop's tests for an edited `serviceWorker.js` and an ignored one below `testdata/` (`PKGS=./internal/dev/... scripts/test.sh`)

## 4. Headless Chrome

- [x] 4.1 `browser/serviceworker_e2e_test.go` and driver `browser/serviceworkerE2e.js` with `realTimeResult`: the worker installs and precaches; with the server refusing runtime modules a navigation still boots the page from the cache; a late `RegisterScript` (second build) replaces `templstack-b1` by `templstack-b2`; serving without the wrapper unregisters it and empties the caches; verify `scripts/e2e.sh`
- [x] 4.2 The nonce policy of `examples/csp` around a page announcing the worker: record whether registration succeeds, and with `worker-src 'self'` added; write the result into the design (decision 10) and `docs/security.md`; verify `scripts/e2e.sh`

## 5. Examples

- [x] 5.1 `examples/serviceworker`: built-in worker, an icon and `manifest.webmanifest` from endpoints, both in `PublicFiles`, the manifest line in the layout, README, `serviceworker_test.go` (worker, build module lists, page attribute, manifest); line in `examples/README.md`; verify `CAP_MEM=4G scripts/capped.sh nice -n 3 go run ./cmd/templstack generate examples/serviceworker` leaves no diff and `PKGS=./examples/serviceworker/... scripts/test.sh`
- [x] 5.2 `examples/ownworker`: `serviceWorker.js` (the plugin's README worker, import path changed), embedded and wrapped, README, `ownworker_test.go`; line in `examples/README.md`; verify as 5.1

As built: the registration resolves the scope like the worker's URL,
against the runtime's origin (`serverUrl("/")`), so a `<base>` element cannot
move either. Also touched: `browser/testdata/protocol.json` (the attribute,
read by `browser/shared.test.mjs` and `ui/shared_test.go`),
`browser/embed.test.mjs` (`loadable`), `ui/exported_test.go` (the two
names), `internal/dev/loop_test.go`, `docs/dev.md`. The examples serve
`/icon` and `/manifest`: an endpoint's URL is its file's name. Chrome also
runs an author's worker that imports the build module
(`TestOwnServiceWorkerInTheBrowser`) and reports a registration that
`worker-src 'none'` blocks once, handled. The plugin's README worker in
`examples/ownworker` is written from its description, not copied.

## 6. Documentation and integration

- [x] 6.1 `docs/serviceworker.md`; `docs/reference.md` (paths, attribute, `ServiceWorker`, `Worker`); `docs/security.md` (a section); `docs/dev.md` (`.js` rebuilds); the README's status line; verify every name against the code
- [x] 6.2 Walk every scenario; verify `scripts/test.sh -count=1`, `scripts/e2e.sh`, `openspec validate --all --strict`, no source file above 800 lines

# Proposal

## Why

A page of this framework loads about forty small modules from
`/_templstack/`, each revalidated on every document load (`no-cache`, a 304
when unchanged), many of them in an import chain: on a slow mobile link the
chain costs several round trips before the page reacts. A service worker can
answer them from a cache with no request at all, and it is what a web
application needs to be installed and, later, to work offline. Applications
can not add one today without writing the worker, its registration and its
file lists by hand, and a worker written the usual way (cache-first by URL)
breaks this framework: its modules keep their names across builds, so an old
worker would serve the old runtime and the old `exprs.js` to a page of a new
build, the very mix the build check (`add-build-check`) exists to prevent.

## What Changes

- `ui.ServiceWorker(next, ui.Worker{...})` wraps the application's handler,
  as `ui.Rules` does, and switches a service worker on. Two levels:
  - the built-in worker, with no JavaScript by the author: it precaches the
    framework's files of this build, the built stylesheet and the
    application's static files listed in `PublicFiles`, serves those from
    the cache, deletes the caches of other builds, and never caches pages,
    procedure answers or anything else;
  - the author's own worker, `Worker.Source` (a module the author embeds,
    by convention `serviceWorker.js` beside `main.go`), which imports the
    generated build module with `version`, `buildFiles` and `publicFiles`,
    as in `vite-plugin-typed-sw`, plus `runtimeFiles` and `integrity`.
- The worker is served at `/_templstack/serviceWorker.js` with
  `Service-Worker-Allowed: /` and its scope is the whole site; the build
  module at `/_templstack/serviceWorkerBuild.js`. Both `no-cache`; the
  worker's bytes name the build, so every deploy updates it.
- The runtime registers the worker after `load` on pages that announce it
  (`data-templstack-worker` on the framework's script element): `type:
  'module'`, scope `/`, `updateViaCache: 'none'`, errors reported, never
  unhandled.
- Without the wrapper, `ui.Assets()` answers the worker's path with a worker
  that deletes the origin's caches and unregisters itself: removing the
  wrapper and deploying removes the worker from every visitor at their next
  page load. The same worker is the operator's kill switch.
- Development mode: the built-in worker is not registered (the remover is
  served in its place, which also clears a worker a production run left on
  the same `localhost` port); an author's worker is registered with empty
  file lists. `templstack dev` rebuilds on a change to a `.js` file.
- Documentation: `docs/serviceworker.md`; `docs/reference.md`,
  `docs/security.md`, `docs/dev.md`, the README's status line. Examples:
  `examples/serviceworker` (built-in, with a web manifest) and
  `examples/ownworker` (the author's worker).

Not in this change: an offline page, typed messages between page and worker,
push notifications and background sync, a helper for the web manifest's
`<link>`, a scope other than the whole site.

## Capabilities

### New Capabilities

- `service-worker`: the wrapper and its options, the served worker and build
  module, the built-in worker's caching rules, the removing worker,
  development mode.

### Modified Capabilities

- `browser-runtime`: registering the worker announced by the page.
- `dev-command`: a change to a `.js` file rebuilds.

## Impact

- Code: new `ui/serviceworker.go`; `ui/assets.go` (one hook: the remover);
  `ui/render.go` (`Scripts` writes the attribute); new
  `browser/workerCache.js`, `browser/workerRemove.js`,
  `browser/workerRegister.js`; `browser/embed.go` (the three names);
  `browser/runtime.js` (`modules` and a hook in `boot`); `browser/bind.js`
  (`readWorker`, one line); `internal/dev/watch.go` and `loop.go` (`.js`).
- No new dependency; no generator change; no regeneration of examples.
- Overlap: `browser/runtime.js` `bindShard` and `morph.js` are edited by the
  view-transition unit, `navigatePage.js` by the URL-state unit: this change
  touches `modules` and the end of `boot` only.

# Design

## Context

- `ui.Assets()` (`ui/assets.go`) serves every embedded module of `browser/`
  below `/_templstack/` under its own name, plus `exprs.js` and `pages.js`,
  all `text/javascript`, `no-cache` and a SHA-256 ETag. The names never
  change across builds. The stylesheet (`ui/styles.go`) is the one
  content-addressed file: `styles-HASH.css`, cached for a year.
- BUILD (`ui/build.go`, `currentBuild`) hashes those files and the running
  executable: every deploy of a new binary is a new build. A page names it
  on its script element (`data-templstack-build`) and in
  `X-Templstack-Page`; a runtime request of another build is answered 412
  and the page reloads once (`add-build-check`); navigation in place loads a
  page of another build as a document.
- `@ui.Scripts()` (`ui/render.go`) writes the framework's one script element;
  the runtime (`browser/runtime.js`, `boot`) reads announcements from it
  (`readBuild`, `readDev` in `browser/bind.js`) and loads optional modules
  through `modules`, by literal specifier.
- Applications have no static-file convention: their own files come from
  `//templstack:handler` endpoints (`examples/endpoints`) or a mux around
  `Handler()`. Wrappers around the generated handler are the pattern for
  site-wide features (`ui.Rules`, the policy wrapper of `examples/csp`,
  which puts a nonce in the request's context for `@ui.Scripts()`).
- Development mode (`render.Dev`, `TEMPLSTACK_DEV=1`): the dev loop rebuilds
  on `.templ`, `.go`, `.css`, `.mjs` and `go.mod` (`internal/dev`), the page
  reloads when the event stream names another process.

The two models (researched by the main agent): SvelteKit builds
`src/service-worker` into an unhashed `/service-worker.js`, registers it on
`load` as a module, and gives it `build`, `files`, `prerendered`, `version`;
its documented worker precaches the hashed build, caches every other 200 GET
network-first, and calls neither `skipWaiting` nor `clients.claim`. The
owner's `vite-plugin-typed-sw` 1.2.1 emits `/service-worker.js` with a
generated module of `buildFiles`, `publicFiles`, `version` (`"dev"` and
empty lists in development), registers with `registerSW({ immediate })`
after `load`, and its README worker precaches both lists into
`myapp-${version}`, deletes old caches, calls `skipWaiting` and
`clients.claim`, and serves the precached paths cache-first.

Status: every decision below was taken as recommended by this design (the
owner was away); alternatives are recorded with each.

## Goals / Non-Goals

**Goals:** a service worker with one Go call and no JavaScript; never a page
of one build with files of another; nothing private in a cache; removal and
a kill switch that need only a deploy; the plugin's README worker runs with
only its import path changed.

**Non-Goals:** an offline page (decision 12), typed messages between page and
worker (decision 13), push and background sync, a scope other than `/`,
precaching pages, a static-file convention.

## What an author writes

Built-in worker:

```go
func main() {
	h := ui.ServiceWorker(Handler(), ui.Worker{PublicFiles: []string{"/icon.svg", "/manifest.webmanifest"}})
	log.Fatal(http.ListenAndServe(*addr, h))
}
```

```templ
<head>
	<link rel="manifest" href="/manifest.webmanifest"/>
	@ui.Scripts()
</head>
```

The author's own worker, `serviceWorker.js` beside `main.go`:

```go
//go:embed serviceWorker.js
var worker string

h := ui.ServiceWorker(Handler(), ui.Worker{Source: worker, PublicFiles: []string{"/icon.svg"}})
```

```js
import { buildFiles, publicFiles, version } from "./serviceWorkerBuild.js";
// ... the plugin's README worker, unchanged
```

## Decisions

### 1. A wrapper, `ui.ServiceWorker(next, ui.Worker)` (decided)

```go
type Worker struct {
	PublicFiles []string // the application's own static files to precache
	Source      string   // the author's worker module; "" for the built-in one
}
func ServiceWorker(next http.Handler, w Worker) http.Handler
```

The wrapper answers the worker and the build module itself and passes every
other request to `next` with a context value that makes `@ui.Scripts()`
announce the worker. Both levels are the same call; `Source` picks the
level. `PublicFiles` is validated when `ServiceWorker` is called: each entry
a clean absolute path (`path.Clean` leaves it unchanged), no `//` start, of
the characters a URL path carries unescaped (letters, digits, `/`,
`-._~!$&'()*+,;=:@`: the worker compares it with `URL.pathname`, so no
query, fragment or escape), not below `/_templstack/`; anything else
panics with the entry, as `ui.Rules` does with a bad rule. `Source` must be
valid UTF-8.

Uses of each option: `PublicFiles` is `publicFiles` of both models (icons,
the manifest, fonts an endpoint serves); `Source` is level (b).

Rejected:
- A global call beside `Handler()` (`ui.ServiceWorker(w)` in `main`, like
  `TrustOrigin`): global state that tests of one binary share; a test could
  not serve one handler with the worker and one without.
- An option of `ui.Assets`: the generated handler calls `Assets()` without
  arguments; it would need a generator change and every example
  regenerated.
- Detection of a file by the generator, as `styles/app.css`: zero Go for
  level (b), but a generator change, a new generated file, and level (a)
  would still need a switch; a worker needs no compile step, so the author's
  `//go:embed` is enough and works without a route tree too.
- A component `@ui.ServiceWorker()` in the layout: registers, but someone
  still has to serve the files.

### 2. Where the worker is served (decided)

`/_templstack/serviceWorker.js`, with `Service-Worker-Allowed: /`,
registered with scope `/`. The build module is
`/_templstack/serviceWorkerBuild.js`, beside it, so the worker imports it as
`./serviceWorkerBuild.js`. The names follow the camelCase of the runtime's
modules.

Reason: the prefix belongs to the framework (`docs/routing.md`: never given
to a page), so no path of the author's URL space is taken and a page at
`/service-worker.js` stays possible; applications that mount `ui.Assets()`
themselves (`ui.Page`, no route tree) get the remover (decision 7) without
anything new; content can not plant a worker there, because only the
framework answers below the prefix. The header is needed because the
default maximum scope is the script's directory; browsers check it on
registration and on every update
(<https://w3c.github.io/ServiceWorker/#service-worker-script-response>), so
both the worker and the remover carry it.

Rejected: `/service-worker.js` at the root (the models' place; no header
needed, but the wrapper would claim a root path of the author's URL space,
and the remover in `ui.Assets` could not answer there).

### 3. The build module (decided)

```js
// Generated by templstack for build BUILD. DO NOT EDIT.
export const version = "BUILD";
export const buildFiles = ["/_templstack/styles-HASH.css"];
export const publicFiles = ["/icon.svg", "/manifest.webmanifest"];
export const runtimeFiles = ["/_templstack/appEvents.js", ..., "/_templstack/exprs.js", "/_templstack/pages.js", ...];
export const integrity = { "/_templstack/appEvents.js": "sha256-BASE64", ... };
```

- `version` is BUILD (`currentBuild`), in every mode.
- `buildFiles` are the build's files whose URL names their content, safe to
  serve from a cache to any page: today the stylesheet when the program has
  one. Reason: this is what `buildFiles` means in both models (Vite and
  SvelteKit hash every built file), so the plugin's README worker, which
  serves `buildFiles` cache-first by URL, is safe unchanged.
- `runtimeFiles` are the framework's files with fixed names: every embedded
  module, `exprs.js`, `pages.js`. They may be served from a cache only to a
  page of `version` (decision 4); a worker that serves them by URL alone
  would hand the old runtime to a page of a new build. Kept apart so no
  worker meets them by accident.
- `publicFiles` are `Worker.PublicFiles`, in the order given.
- `integrity` maps each file of `buildFiles` and `runtimeFiles` to its
  Subresource Integrity value, from the content the server holds, so a
  worker precaching them gets exactly this build's bytes even when a newer
  server answers meanwhile (`fetch(url, { integrity })`).
- In development mode every list is empty and `integrity` is `{}`, as in
  both models: files change on every edit and the stylesheet's name is not
  fingerprinted.
- JSON through `encoding/json/v2`, map keys sorted (`json.Deterministic`).

Rejected: the page patterns (`pages.js` has them; no worker of this change
needs them: no named use), SvelteKit's `prerendered` (no prerendering here),
`integrity` for `publicFiles` (the framework does not serve them).

### 4. The built-in worker (decided)

The worker served for level (a) is three lines that import the build module
and `serve` from `browser/workerCache.js`, a module of the runtime (served
and precached like the others), so its logic is tested in Node with a fake
worker scope. Cache name `templstack-VERSION`.

- **install**: fetch every file of `buildFiles` and `runtimeFiles` with
  `cache: 'no-cache'` and its `integrity`, and every `publicFiles` path with
  `cache: 'no-store'` and `credentials: 'omit'` (after review: a public file
  is the same for every visitor; one answered per visitor must not be
  cached; after the security audit: past the HTTP cache, which is not keyed
  by credentials, so a 304 cannot hand over a body stored with cookies),
  into the cache; a public file is refused when the
  answer is not 2xx, was redirected, names a build (`X-Templstack-Page`:
  a page), has `Cache-Control` with `no-store` or `private`, or `Vary` with
  `Cookie`, `Authorization` or `*`. Any failure fails the install, deletes the cache and is
  reported in the worker's console naming the path; the browser tries again
  at the next navigation. Then `skipWaiting()`.
- **activate**: delete every cache whose name starts with `templstack-` but
  this one (never other caches of the origin); enable navigation preload.
- **fetch**: only `GET`.
  - A navigation is answered with the preload response or the network, and
    when that answer's `X-Templstack-Page` is `version`, the navigation's
    `resultingClientId` joins the set of clients of this build (cleared when
    it reaches 256 entries; the set is in memory and empty after the worker
    restarts).
  - A same-origin request without query, without `Range` and with the
    cache mode `default` (after review: page code asking for a fresh copy
    gets one) for a path of
    `buildFiles` or `publicFiles` is answered from the cache, else the
    network; for a path of `runtimeFiles` only when its `clientId` is in the
    set. The lookup names the cache (`caches.match(path, { cacheName })`,
    after review): opening it would create it again when a request of the
    old worker is still running after the new one deleted it.
  - Nothing else is answered: the browser handles it as without a worker.
    So procedure calls, shard requests, streams (all `POST`), the
    navigation's page fetches and prefetches (`X-Templstack-Navigate`, not in
    any list), range requests and cross-origin requests never meet the
    worker's cache.

Why the client set makes it safe: after a deploy, a tab still controlled by
the old worker loads a new page (the build check's reload, or a navigation
that met a page of another build). The page comes from the network, never
from a cache, and names the new build; the old worker does not put the
client in its set, so the new page's modules come from the network. A
worker that lost its set only costs requests, never a mix. Pages being
never cached is what makes the build check's reload safe: the reload always
reaches the server.

Rejected:
- Cache-first by URL for every framework file (both models' worker): the
  mix above.
- A path per build (`/_templstack/BUILD/runtime.js`, immutable): fixes the
  mix for any worker and the HTTP cache too, but changes `@ui.Scripts()`,
  every page's head and the files other units are editing, and open pages of
  an old build would fail their lazy imports after a deploy: a change of its
  own.
- Network-first with the cache as fallback: no gain without an offline page.

**`skipWaiting` yes, `clients.claim` no.** With the client set an old and a
new worker never mix builds, so the new worker can take over at once: it
deletes the old cache, and pages of the old build (unknown to it) get their
files from the network, as without a worker. Waiting (SvelteKit) would keep
a long-lived tab's old worker in charge for days, serving no page of the new
build from the cache. `clients.claim` would gain nothing: an open page was
not loaded through the worker, so its client is not in the set.

**No `registration.update()` from the runtime on navigation in place.** A
page shown in place is of the same build (the navigation checks), so the
worker of that build is current; a page of another build loads as a
document, and a document load is where the browser checks for an update
itself. Polls and calls that meet a 412 reload the page, the same way.

### 5. Version, bytes, headers (decided)

- The served worker is `// templstack build BUILD` and a newline, then the
  built-in worker or `Source`: the bytes change with every build, as
  browsers compare them (the imported build module changes too, but byte
  checks of a module worker's imports are not relied upon).
- Worker and build module: `Content-Type: text/javascript; charset=utf-8`,
  `Cache-Control: no-cache`, an ETag (SHA-256), `X-Content-Type-Options:
  nosniff`, `GET` and `HEAD` only (405 else, as the other files). The worker
  (and the remover) add `Service-Worker-Allowed: /`. Registration uses
  `updateViaCache: 'none'`, so update checks of the worker and its imports
  skip the HTTP cache whatever a proxy adds.

### 6. Registration by the runtime (decided)

- `@ui.Scripts()` adds `data-templstack-worker` (empty) to the script element
  when the request carries the wrapper's context value and the worker is
  registered in this mode (decision 8).
- `boot` reads it (`readWorker`, `browser/bind.js`) at its end and only then
  loads `workerRegister.js` (in `modules`), so pages without a worker load
  nothing. A page without the runtime registers nothing.
- `register(view)` waits for the window's `load` event (or runs at once when
  the document is complete), then calls
  `navigator.serviceWorker.register("/_templstack/serviceWorker.js", { type:
  "module", scope: "/", updateViaCache: "none" })`. Without
  `navigator.serviceWorker` (an insecure origin other than localhost, an old
  browser) or when reading it throws (storage blocked) it does nothing. A
  rejection is reported once with `console.error("templstack: the service
  worker did not register", error)`; never unhandled. Navigation in place
  does not register again (it calls `start`, not `boot`).
- The page never calls `update()` (decision 4), so there is no update error
  to contain on the page side.

Rejected: registering at once (it competes with the page's own loading;
both models wait for `load`); an author's `registerSW` import (the author
writes no page JavaScript here).

### 7. Removal and the kill switch (decided)

Without the wrapper, `ui.Assets()` answers `/_templstack/serviceWorker.js`
with the remover: it calls `skipWaiting` on install, and on activate deletes
every cache of the origin, then unregisters itself. It imports
`workerRemove.js` and carries no build, so its bytes stay the same.

Why it works: a browser keeps an active worker when an update check fails
(a 404 does not unregister it:
<https://w3c.github.io/ServiceWorker/#update-algorithm>), so serving
nothing would leave the old worker for good; but the browser checks for an
update on every navigation to a page in scope, finds the remover (other
bytes), installs and activates it, and the remover leaves nothing. So:
remove the wrapper, deploy, and every visitor loses the worker and its
caches at their next page load. All caches, not only `templstack-` ones: an
author's worker names its caches freely (`myapp-${version}`), and a removed
worker must leave nothing behind (a prefix rule would leave an author's
caches, maybe with private pages). The cost, documented (after review): all
of the origin's Cache Storage goes, also what page scripts (templ pages may
carry any script), another worker or another application on the same host
wrote, and in development the caches of other projects on the same
`localhost` port; IndexedDB, local storage and cookies stay; it happens once
per browser that held the registration. The scope is the whole host, so the
worker controls other applications behind the same domain too.

The same is the kill switch for a buggy or compromised worker (decision 10).
`Clear-Site-Data: "cache", "storage"` on a response is the operator's last
resort: it unregisters every worker and clears storage, but also local and
session storage, and only on HTTPS or localhost
(<https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Clear-Site-Data>).

Rejected: the runtime unregistering on pages without the attribute (an
extra call on every page of every application, and nothing for visitors
whose next page has no runtime).

### 8. Development mode (decided)

- Built-in worker: not announced, so not registered; the wrapper passes
  `/_templstack/serviceWorker.js` on, so `ui.Assets()` answers the remover.
  Reason: with empty lists it would cache nothing and only intercept
  navigations; and a worker a production run left on the same
  `localhost:PORT` is replaced by the remover at the first page load.
  Testing the built-in worker on purpose: run without `TEMPLSTACK_DEV`
  (`go run .`).
- Author's worker: announced and registered, with empty lists and `version`
  = BUILD, which changes with every rebuild, so the browser installs the
  edited worker at the reload that follows the restart. Whether it
  activates at once is the author's `skipWaiting`. Reason: it is the code the
  author is developing.
- `templstack dev` rebuilds on a change to a `.js` file (the author's worker
  is embedded, so a change needs a new binary).

Rejected: the same rule for both (a built-in worker with empty lists is
noise); no worker at all in development with an opt-in (an option with no
use beyond what `go run .` gives).

### 9. The author's worker (decided)

`serviceWorker.js` beside `main.go` (beside `app.templ` in a route tree's
root package, which is `main` in the examples), embedded by the author:
the one JavaScript file an author writes, by choice. Name and place are a
convention, not a rule: `Source` is a string. The plugin's README worker
runs unchanged but for its import path (`./serviceWorkerBuild.js`): it
precaches `buildFiles` and `publicFiles`, both safe by URL (decision 3).

Documented traps: a worker that caches pages (SvelteKit's network-first
handler caches every 200 GET) stores signed-in pages; one that serves pages
from its cache first brings a page of the old build back after the build
check's reload, which then fails with 412 instead of reloading again (the
loop stop of `add-build-check`); one that serves `runtimeFiles` by URL mixes
builds after a deploy: copy the client set of `browser/workerCache.js`.
Navigation preload is a setting of the registration that the built-in
worker turns on and that stays on after a switch to the author's worker
(added after review): a worker that does not read `event.preloadResponse`
requests every page twice, so the guide says to read it or to call
`navigationPreload.disable()` in `activate`, and `examples/ownworker` does
the latter.

### 10. Safety (decided)

- Nothing private is cached by default: the built-in worker caches only the
  listed files, refuses public files that look private (decision 4), never
  caches a page, a `POST` answer, or anything not listed. `Set-Cookie` is
  unreadable to workers; public files are fetched without cookies (after
  review), so one that answers per visitor without saying so is cached as
  the anonymous answer, never a visitor's.
- The runtime's own requests pass untouched (decision 4).
- Only same-origin, non-range requests are answered from the cache; the
  cache holds no opaque response (only same-origin files are fetched).
- A worker can not be planted by content: it is served only by the
  framework at one fixed path below its prefix, and registration needs a
  script of the origin; the scope header is sent only there.
- A buggy or compromised worker controls every page of the origin until it
  is replaced (it can answer any request in scope); the remover and
  `Clear-Site-Data` replace it (decision 7). A deploy also replaces it at
  the next navigation, as the browser bypasses the HTTP cache for update
  checks at least every 24 hours and here always (`updateViaCache: 'none'`).
- Content security policy: registration is checked against `worker-src`,
  which falls back to `child-src`, `script-src`, `default-src`
  (<https://www.w3.org/TR/CSP3/#directive-worker-src>). Under the nonce
  policy of `examples/csp` (`script-src 'nonce-N' 'strict-dynamic'`,
  `default-src 'none'`, sent with every answer, the worker's too) headless
  Chrome registers and installs the worker as it is: `'strict-dynamic'`
  admits a script request no parser made, which a registration is, and the
  worker's imports and precache fetches pass `script-src` and
  `connect-src 'self'` (task 4.2, `browser/serviceworker_e2e_test.go`).
  `worker-src 'self'` changes nothing; `worker-src 'none'` blocks it, with
  one violation and the runtime's one console report. Firefox and Safari
  were not tested; the documentation recommends `worker-src 'self'` as the
  explicit line.

### 11. The web manifest (decided)

One line in the layout, `<link rel="manifest" href="/manifest.webmanifest"/>`,
documented and shown in `examples/serviceworker`; the application serves
the file (an endpoint) and may list it in `PublicFiles`. No helper: the head
belongs to the author, and a helper would add an option for one line.

### 12. Offline page (follow-up)

Not in this change. An offline page precached by name has to be rendered at
install, with the visitor's cookies, so it could hold a signed-in name; it
needs its own rules (rendered without the session, its build in the client
set so its runtime works offline). The client set of decision 4 is where it
fits later.

### 13. Messages between page and worker (non-goal)

Neither model has them. A later change could offer typed calls to the
worker in the manner of procedures: a Go declaration names a message and its
argument and result types, the generator writes the page side (a handler
calls it like a procedure, with `Pending` and `Failed`) and a typed table
the author's worker imports, carried by `postMessage` over a
`MessageChannel` with the same JSON encoding as procedure calls. It needs a
use first (push subscription state, a sync queue), which this change does
not have.

### 14. Documentation and examples (decided)

- `docs/serviceworker.md`, a guide of its own like `docs/styles.md`: both
  levels, the manifest line, updates and the build check, development,
  removal, the traps; `docs/reference.md` (paths, attribute, API),
  `docs/security.md` (a section), `docs/dev.md` (`.js` rebuilds), the
  README's status line.
- `examples/serviceworker`: the built-in worker, an icon and a manifest
  served by endpoints and listed in `PublicFiles`, the manifest line.
- `examples/ownworker`: the author's worker, the plugin's README worker with
  its import path changed. Two examples rather than a section: each shows
  one thing, as `examples/README.md` asks.

### 15. Tests (decided)

Go (`ui/serviceworker_test.go`): the worker and build module of both levels
(content, headers, `HEAD`, 304, 405), the build line and the version follow
a late `RegisterScript`, lists and integrity, development mode, the remover
without the wrapper, the attribute only under the wrapper, validation
panics. Node: `browser/workerCache.test.mjs` (install and its refusals,
activate, the fetch rules including the client set, range, query,
cross-origin, `POST`; the removing worker is tested there too),
`browser/workerRegister.test.mjs` (after `load`, options, no
`serviceWorker`, a throwing getter, a rejection reported). Headless Chrome
(`browser/serviceworker_e2e_test.go`, `realTimeResult`): the worker installs
and precaches, a page loads its runtime from the cache while the server
refuses those files, after a deploy the page's call is answered 412 and
the reload, loaded through the old worker, has the new build's `exprs.js`
(added after review: it fails when the old worker serves its own), a second
build replaces the cache, removing the wrapper unregisters it and empties
the caches; and the nonce policy.

## Risks / Trade-offs

- [Every navigation starts the worker] → navigation preload runs the page
  request in parallel with the worker's start.
- [The client set is lost when the browser stops the worker] → later
  requests of that page go to the network: slower, never wrong.
- [A precache failure (one bad public file) means no worker] → reported in
  the worker's console with the path; the browser retries at each
  navigation.
- [`Service-Worker-Allowed` stripped by a proxy] → registration fails and is
  reported; nothing else breaks.
- [Every deploy re-downloads every precached file] → about forty small
  files; the build changes with the binary by design (`add-build-check`).

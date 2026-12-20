# Service worker

A service worker keeps files in the browser, so a page loads without asking
the server for them; it is also what a browser needs to install a site as an
application. The framework serves one and registers it, with no JavaScript
written: wrap the handler with the route tree's generated `ServiceWorker`
(`ui.ServiceWorker` in a program without route trees). An application that
wants more writes its own worker, the one JavaScript file it then holds.

## The built-in worker

```go
func main() {
	h := ServiceWorker(Handler(), ui.Worker{PublicFiles: []string{"/icon", "/manifest"}})
	server := &http.Server{Addr: *addr, Handler: ui.Hosts(h, *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
```

`ServiceWorker` is generated beside `Handler()` in the root package of every
route tree: its build module lists that tree's own `exprs.js` and `pages.js`
and nothing of another tree, and it answers its two files before `next`, so a
sign-in middleware inside `next` does not hide them
(`ui/internal/treetest`: `TestTreeServiceWorker`). A listener is its own
origin, so one worker serves one tree. `ui.ServiceWorker(next, ui.Worker{...})`
is the wrapper of a program without route trees, which wraps a handler it
mounts by hand; in a program with a route tree it panics, naming the trees'
wrappers.

Every page rendered under the wrapper announces the worker on the
framework's script element, and the runtime registers it after the page has
loaded, for the whole site (scope `/`). The worker:

- precaches the framework's files of this build (the runtime's modules,
  `exprs.js` and `pages.js` under their content names), the stylesheet of `@ui.Styles()` and each path in
  `PublicFiles`, into the cache `templstack-BUILD`;
- serves those files from that cache;
- never caches anything else: pages, procedure answers, shard renders,
  streams and every other request go to the server as without a worker;
- deletes the caches of older builds, and no other cache of the site.

`PublicFiles` are your own static files, served by your endpoints or a mux
around the handler: icons, the web manifest, fonts. Each is a clean
absolute path, such as `/icon` or `/fonts/inter.woff2`, below no
`/_templstack/`; anything else panics when `ServiceWorker` is called. Files
of a `ui.Files` set (`docs/files.md`) are listed by the address the page
loads them from, which names their content:

```go
ServiceWorker(Handler(), ui.Worker{PublicFiles: []string{
	assets.Static.URL("icon.svg"), assets.Static.URL("app.webmanifest"),
}})
```

Such an address is accepted when the file's name holds only ASCII letters,
digits and `-._~!$&'()*+,;=:@`. The
worker fetches them without cookies, so a listed file must be the same for
every visitor and must not depend on who is signed in: a per-visitor answer
would stay in that browser after sign-out until the next deploy. It refuses
to precache a listed path whose answer is not a plain public file: a status
other than 2xx, a redirect, a page of the framework, `Cache-Control:
no-store` or `private`, `Vary` naming `Cookie`, `Authorization` or `*`. Then it does not
install at all and its console names the path. A listed file is fetched
again with every new build; one that changes without a deploy is served old
until the next.

`Network` lists the few pages whose answers reset the site: one sent with
`Clear-Site-Data` (see Removing the worker), a sign-out that clears
storage. The worker answers no request to them, so the browser makes it as
without a worker:

```go
ServiceWorker(Handler(), ui.Worker{Network: []string{"/cleanup"}})
```

Each entry is an exact path under the rules of `PublicFiles`, no pattern;
it matches the address in both slash forms (`/cleanup` and `/cleanup/`,
`docs/routing.md`, Trailing slash), whatever its query. The browser's
navigation preload of a listed page, which the worker leaves unused, is
answered `204` by the wrapper before your handler, so the page runs once,
for the browser's own request; with your own worker and navigation preload
on, the same holds, with nothing to do.

`examples/service_worker` shows it.

## The web manifest

The manifest is one line in the head of the layout, beside `@ui.Scripts()`:

```templ
<link rel="manifest" href="/manifest"/>
```

Serve the file with an endpoint (`Content-Type: application/manifest+json`)
and list it in `PublicFiles`, or keep it in a `ui.Files` set beside its
icons (`app.webmanifest` is sent with that type), write
`href={ assets.Static.URL("app.webmanifest") }` and list that address: the
icons the manifest names by relative paths resolve in the set's hashed
directory. The head is yours.

## Updates and deploys

Every build has its own worker: the worker's first line names the build, so
its bytes change with every new executable, and browsers install a worker
whose bytes changed. The browser looks for a new one at every document load
(the worker and the build module are revalidated on every use, and the
registration asks for no HTTP cache). The new worker precaches the new
build, takes over at once (`skipWaiting`) and deletes the old cache.

The runtime's files are listed at the URLs pages load them from, in the
runtime directory `/_templstack/runtime-HASH/` (`docs/reference.md`). HASH
names the framework's modules: a deploy that keeps the framework keeps it,
and a cache could hand the old modules to a page of a new framework. The
built-in worker serves the modules only to a page whose answer named the
worker's own build; a page of a newer build, loaded while the old worker
still runs, gets them from the server. `exprs.js` and `pages.js` are listed
as build files, under the names that hold their content (`exprs-X.js`), so
a page of a new build asks for names the old worker does not hold. Pages are never cached, so the reload of a
stale page (`docs/security.md`, Requests of an older page) always reaches
the server.

A deploy that upgrades the framework changes HASH, and the server holds
only the new directory; one that changes the application's templates or
pages changes the names of `exprs.js` or `pages.js`. Behind a load balancer
that sends each request anywhere, a page of one version may ask the other
version for its files and get 404s while both run: deploy with session
affinity, or switch every instance at once. A page whose `runtime.js` or one of its
static imports is gone stays plain HTML: links load documents, forms submit
as without JavaScript, and the next document load gets the new runtime. A
page whose `exprs.js`, `pages.js` or `navigate.js` is gone reloads once into
the new runtime (`docs/navigation.md`).

With or without a worker, a page names `exprs.js` and `pages.js` by their
content, and a browser keeps them for a year. A page of the old build that
starts after a deploy (a tab opened before it, a page back from the
browser's history) asks for its old names. When the browser holds them, the
page starts with its own code, and its first request to the server is
answered 412 and reloads it (`docs/security.md`, Requests of an older page);
when it does not, the server answers 404 and the page reloads once into the
new build. A tab reloads at most once a minute for gone files, and past
that the page stays plain HTML; at most twice a minute for 412s, and past
that its requests fail as `stale page`. The console says why.

## Development

Under `templstack dev` the built-in worker is not registered: files change
on every edit. A worker an earlier production run left on the same
`localhost` port removes itself at the first page load (see Removing the
worker). To try the worker, run the program without `TEMPLSTACK_DEV`:
`go run .`.

An author's worker is registered under `templstack dev`, with empty file
lists, and a change to a `.js` file rebuilds the program. Each rebuild is a
new build, so the reload after it installs the edited worker; it takes over
at once only when it calls `skipWaiting`.

## Your own worker

```go
//go:embed serviceWorker.js
var worker string

h := ServiceWorker(Handler(), ui.Worker{Source: worker, PublicFiles: []string{"/icon"}})
```

`serviceWorker.js` beside `main.go` is a convention; `Source` is the module's
text. It is served as `/_templstack/serviceWorker.js` after a first line
naming the build, and imports the build module beside it:

```js
import { buildFiles, publicFiles, network, runtimeFiles, integrity, version } from "./serviceWorkerBuild.js";
```

| Name | Value |
| --- | --- |
| `version` | the build |
| `buildFiles` | files whose URL names their content: the stylesheet, `exprs-X.js` and `pages-X.js` |
| `publicFiles` | `PublicFiles`, in order |
| `network` | `Network`, in order, also under `templstack dev` |
| `runtimeFiles` | the framework's modules, at `/_templstack/runtime-HASH/NAME`: same names in every build of one framework version |
| `integrity` | by URL of `buildFiles` and `runtimeFiles`: `sha256-...` of this build's content |

Under `templstack dev` the lists of files are empty. The names are those of
`vite-plugin-typed-sw`, `network` aside, and its README worker runs with
the import path changed (`examples/own_worker`, which also turns navigation
preload off: see below). Your worker must not call `respondWith` for a path
of `network`, in either slash form, as `browser/workerCache.js` does.

What to keep away from:

- Caching pages. A page holds what the visitor may see: a signed-in name,
  their data. A worker that caches every 200 answer (SvelteKit's documented
  one does) keeps it in the browser after sign-out.
- Serving pages from a cache first. After a deploy the stale-page check
  reloads the page; a cached old page comes back, its next request is
  refused again, and the runtime stops reloading: the page fails until the
  cache is gone.
- Serving `runtimeFiles` from a cache by URL. After a deploy an old worker
  hands the old runtime to a new page. Serve them only to pages of
  `version`, as `browser/workerCache.js` does with the navigation's
  `X-Templstack-Page`, or leave them to the network.
- Navigation preload left on. It is a setting of the registration: the
  built-in worker turns it on, and it stays on when the application
  switches to its own worker. A worker that never reads
  `event.preloadResponse` then has every navigation requested twice (once
  by the preload, once by its own `fetch`). Read `event.preloadResponse`,
  or call `self.registration.navigationPreload?.disable()` in `activate`,
  as `examples/own_worker` does.
- Precaching `runtimeFiles` without their `integrity`: a server deployed
  again during the install would fill the cache with the next build's files.

### Messages from the page

A handler sends your worker a string with `ui.PostToWorker(message)`: a
statement in a handler, a trigger or an `Effect` function, the message any
string expression. The worker receives it as the `data` of a `message`
event. The browser waits until the worker is active, so a page's `on.Mount`
reaches it on the first load too, before the worker controls the page;
without service workers (a page that is not a secure context) nothing
happens. The built-in worker ignores messages.

```templ
<main { on.Mount(func() { ui.PostToWorker("warm:" + section) })... }>
```

```js
self.addEventListener("message", (event) => {
  if (typeof event.data === "string" && event.data.startsWith("warm:")) {
    // ... fetch and cache what the section needs
  }
});
```

Any script of the page can post to the worker too, so treat a message as a
request, not as an order: check it as the worker would check a URL. An
answer back to the page goes by the worker's own means, a
`BroadcastChannel` or `client.postMessage`, which only a page's own script
reads (`browser/e2e/postworker_e2e_test.go`).

## Removing the worker

Remove the `ServiceWorker` wrapper and deploy. Without the wrapper,
`/_templstack/serviceWorker.js` serves a worker that deletes every cache of
the site and unregisters itself; each visitor's browser finds it at their
next page load. Serving nothing would not do: a browser keeps its worker
when the update check fails.

Every cache means all of the origin's Cache Storage, not only the
framework's: also what page scripts, another worker or another application
on the same host (scheme, name and port) wrote there, and in development
the caches of other projects run earlier on the same `localhost` port. A
prefix rule would leave an author's worker's caches, maybe with pages,
behind. IndexedDB, local and session storage and cookies are not touched.
It happens once per browser that held a registration of this path; a
browser that never had one never loads it.

The worker's scope is the whole host: it controls every path of the origin,
also those of other applications served behind the same domain and port.
Give the application a host of its own before switching the worker on.

The same is the way out of a broken worker. As a last resort, an answer
with `Clear-Site-Data: "cache", "storage"` unregisters every worker of the
site, but also clears its local and session storage, and works only over
HTTPS and on `localhost`. The page that answers with it must be listed in
`Network`: otherwise the worker answers its navigation, the answer stops
the worker, and the tab never finishes loading. A prefetch of the page, by
the runtime or by the browser, would already clear the site, and a
navigation in place would end the page the runtime keeps: send the header
to a document load only, never when `ui.IsNavigation(r)` or
`ui.IsPrefetch(r)` is true (`docs/navigation.md`,
`docs/middlewareruns.md`), and link to the page with
`data-templstack-reload`, which the runtime neither follows in place nor
fetches ahead. The runtime registers the worker after every document load,
and a navigation to the page that starts while that registration runs gets
the worker installed again after the clearing: send the visitor there by a
link they follow, never by a script that leaves a page as it loads.

## Not there

An offline page, messages from the worker to the page's handlers (the page
to the worker is there: `ui.PostToWorker`), push notifications and
background sync, a scope other than the whole site.

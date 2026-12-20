# service-worker Specification

## Purpose

Lets an application add a service worker with one Go call: a built-in
worker that caches the framework's files of the current build and the
application's listed static files, or the author's own worker fed with the
build's file lists; and removes it again with a deploy.

## Requirements

### Requirement: The wrapper switches the worker on
`ui.ServiceWorker(next, ui.Worker{...})`, or in a program with route trees the
generated `ServiceWorker(next, ui.Worker{...})` of the tree `next` serves,
SHALL return a handler that answers `/_templstack/serviceWorker.js` and
`/_templstack/serviceWorkerBuild.js` itself and passes every other request to
`next`. Pages rendered under it SHALL announce the worker
(`data-templstack-worker`) when it is registered in the current mode; others
SHALL NOT.

#### Scenario: Built-in worker
- **WHEN** `ui.ServiceWorker(Handler(), ui.Worker{})` serves `GET /_templstack/serviceWorker.js`
- **THEN** the answer is the built-in worker, status 200

#### Scenario: Page announces the worker
- **WHEN** a page is rendered through that handler outside development mode
- **THEN** its script element carries `data-templstack-worker`

#### Scenario: No wrapper, no announcement
- **WHEN** a page is rendered by `Handler()` alone
- **THEN** its script element carries no `data-templstack-worker`

#### Scenario: Wrapper of a tree behind a sign-in
- **WHEN** a program serves `web.ServiceWorker(requireLogin(web.Handler()), ui.Worker{})` and a signed-out visitor's browser requests the build module
- **THEN** the wrapper answers it with status 200

#### Scenario: Wrapper of another tree's handler
- **WHEN** a program serves `web.ServiceWorker(lan.Handler(), ui.Worker{})` and a request reaches `lan.Handler()` through it
- **THEN** that request answers 500, one error naming both trees is logged, and every later request through the wrapper, its build module included, answers 500

#### Scenario: Program-wide wrapper in a tree program
- **WHEN** a program with route tree `web` calls `ui.ServiceWorker(web.Handler(), ui.Worker{})`
- **THEN** the call panics, naming `web.ServiceWorker`

### Requirement: Public files are checked when wrapping
Each entry of `Worker.PublicFiles` and of `Worker.Network` SHALL be a clean
absolute path of letters, digits, `/` and `-._~!$&'()*+,;=:@` (the characters
a URL path carries unescaped, so no query or fragment), without a leading
`//` and not below `/_templstack/`; `ServiceWorker`, at start-up, SHALL panic
naming the list and the first entry that is not. `Source` SHALL be valid
UTF-8.

#### Scenario: Framework path listed
- **WHEN** `PublicFiles` holds `/_templstack/runtime.js`
- **THEN** `ServiceWorker` panics with a message naming `/_templstack/runtime.js`

#### Scenario: Unclean path listed
- **WHEN** `PublicFiles` holds `/a/../icon.svg` or `icon.svg`
- **THEN** `ServiceWorker` panics naming the entry

#### Scenario: A bad entry of the network list
- **WHEN** `Network` holds `/_templstack/call/app.save`, or `/cleanup` followed by `/cleanup/`, or `cleanup`, or `/cleanup?all=1`
- **THEN** `ServiceWorker` panics, the message naming `Network` and the entry with its reason: `below /_templstack/`, `not a clean path` for `/cleanup/`, `not an absolute path`, `only letters` (`ui` `TestServiceWorkerRefuses`)

#### Scenario: A bad entry of a tree's list
- **WHEN** the generated `lan.ServiceWorker` of a route tree is called with `Network` holding `/cleanup/`
- **THEN** it panics with a message containing `lan.ServiceWorker: Network: "/cleanup/": not a clean path` (`ui/internal/treetest` `TestTreeServiceWorkerNetwork`)

### Requirement: The served worker
The worker SHALL be served with `Content-Type: text/javascript;
charset=utf-8`, `Cache-Control: no-cache`, an ETag, `X-Content-Type-Options:
nosniff` and `Service-Worker-Allowed: /`, for `GET` and `HEAD` only (405
otherwise), and its body SHALL start with the line `// templstack build
BUILD`, BUILD being the current build, followed by the built-in worker or,
when `Worker.Source` is set, by `Source` unchanged.

#### Scenario: Author's worker
- **WHEN** the wrapper has `Source: "self.x = 1;\n"` and the worker is requested
- **THEN** the body is `// templstack build BUILD` and a newline, then `self.x = 1;` and a newline

#### Scenario: New build, new bytes
- **WHEN** the build changes (a late `RegisterScript`) and the worker is requested again
- **THEN** the first line names the new build and the ETag differs

#### Scenario: Revalidation
- **WHEN** the worker is requested with `If-None-Match` holding its ETag
- **THEN** the answer is 304

### Requirement: The build module
`/_templstack/serviceWorkerBuild.js` SHALL be served with the worker's
headers but `Service-Worker-Allowed` and export `version` (the build),
`buildFiles` (the fingerprinted stylesheet, then the tree's `exprs.js` and
`pages.js` by content name), `publicFiles` (`Worker.PublicFiles` in order),
`network` (`Worker.Network` in order, an empty list when none is given),
`runtimeFiles` (the embedded modules, sorted) and `integrity` (`sha256-`
and the base64 SHA-256 by URL), nothing of another tree. The generated
`ServiceWorker` of a route tree SHALL carry its `Network` into its build
module alike.

#### Scenario: Lists of a program with a stylesheet
- **WHEN** the program has a stylesheet and `PublicFiles: ["/icon.svg"]`
- **THEN** `buildFiles` is `["/_templstack/styles-HASH.css", "/_templstack/runtime-HASH/exprs-X.js", "/_templstack/runtime-HASH/pages-Y.js"]`, `publicFiles` is `["/icon.svg"]`, `runtimeFiles` holds `/_templstack/runtime-HASH/runtime.js` and no `exprs` or `pages` file, and `integrity["/_templstack/runtime-HASH/runtime.js"]` matches the served `runtime.js`

#### Scenario: The network list
- **WHEN** the wrapper has `Network: ["/cleanup", "/account/sign-out"]` and the build module is requested
- **THEN** `network` is `["/cleanup", "/account/sign-out"]`, in that order (`ui` `TestServiceWorkerBuildModule`)

#### Scenario: No network list
- **WHEN** the wrapper has no stylesheet, no `PublicFiles` and no `Network`
- **THEN** the module holds `export const publicFiles = [];` and `export const network = [];`, lists and not `null` (`ui` `TestServiceWorkerBuildModuleEmpty`)

#### Scenario: Wrapper of one tree
- **WHEN** `lan.ServiceWorker(lan.Handler(), ui.Worker{})` serves the build module
- **THEN** `integrity` of `exprs.js` and `pages.js` matches what `lan.Handler()` serves, and no hash of `web`'s files appears

#### Scenario: A tree's wrapper carries the network list
- **WHEN** `lan.ServiceWorker(lan.Handler(), ui.Worker{Network: []string{"/cleanup"}})` serves the build module, in production and in development mode
- **THEN** the module holds the line `export const network = ["/cleanup"];` in both modes (`ui/internal/treetest` `TestTreeServiceWorkerNetwork`)

#### Scenario: Page of an older build during a deploy
- **WHEN** a page of build `b1` boots through the `b1` worker after the server moved to `b2`
- **THEN** it gets `b1`'s `exprs.js` from the cache, as before this change

#### Scenario: New build, new names
- **WHEN** a table is registered and the build module is served again
- **THEN** it lists the new `exprs-X.js` with its integrity, and not the old name

### Requirement: The build module in development
In development mode the three lists of files of the build module (`buildFiles`,
`publicFiles`, `runtimeFiles`) SHALL be empty, `integrity` SHALL be empty and
`version` SHALL still be the current build. `network` SHALL list `Worker.Network`
as in production: it caches nothing, and an author's worker needs it there too.

#### Scenario: Development mode
- **WHEN** the build module is requested with `TEMPLSTACK_DEV=1`
- **THEN** `version` is the current build and `buildFiles`, `publicFiles`, `runtimeFiles` are empty

#### Scenario: The network list in development
- **WHEN** the wrapper has `PublicFiles: ["/icon.svg"]` and `Network: ["/cleanup"]` and the build module is requested with `TEMPLSTACK_DEV=1`
- **THEN** `network` is `["/cleanup"]` and `publicFiles` is empty (`ui` `TestServiceWorkerDevelopment`)

### Requirement: The built-in worker precaches the build
On install the built-in worker SHALL put every file of `buildFiles` and
`runtimeFiles`, fetched with its `integrity`, and every file of
`publicFiles`, fetched without credentials, into the cache
`templstack-VERSION`, then call `skipWaiting`. Any failure SHALL fail the
install, delete that cache and be reported naming the path.

#### Scenario: Install
- **WHEN** the built-in worker of build `b1` installs
- **THEN** the cache `templstack-b1` holds `/_templstack/runtime-HASH/runtime.js` and every listed public file, and the worker skips waiting

#### Scenario: Compressed answers
- **WHEN** the server answers the runtime's files gzip-compressed during the install
- **THEN** every integrity check passes, the install succeeds, and the cache holds the uncompressed content

#### Scenario: A per-visitor file listed
- **WHEN** `PublicFiles` lists `/avatar`, which answers per signed-in visitor
- **THEN** the worker fetches it without cookies, so the cache holds the anonymous answer

### Requirement: Public files that look private are refused
A public file SHALL be refused, failing the install, when its answer is not
2xx, was redirected, carries `X-Templstack-Page`, has `Cache-Control` with
`no-store` or `private`, or `Vary` with `Cookie`, `Authorization` or `*`.

#### Scenario: A page listed as a public file
- **WHEN** `PublicFiles` lists `/` and the page answers with `X-Templstack-Page`
- **THEN** the install fails, no cache `templstack-b1` remains, and the console names `/`

### Requirement: The built-in worker removes other builds
On activate the built-in worker SHALL delete every cache whose name starts
with `templstack-` except its own, SHALL leave other caches, and SHALL
enable navigation preload where the browser has it. It SHALL NOT call
`clients.claim`.

#### Scenario: Second build
- **WHEN** the worker of build `b2` activates while caches `templstack-b1` and `other` exist
- **THEN** `templstack-b1` is deleted and `other` stays

### Requirement: The built-in worker passes navigations
The built-in worker SHALL answer only `GET` requests. A navigation SHALL be
answered with the preload response or the network, never from a cache;
when that answer's `X-Templstack-Page` names the worker's version, the
navigation's resulting client SHALL be remembered as a client of this build.
A navigation to a path of `network` SHALL NOT be answered at all, and no
client SHALL be remembered for it.

#### Scenario: Navigation
- **WHEN** a navigation passes the worker of build `b1` and the page answers with `X-Templstack-Page: b1`
- **THEN** the answer is the network's and its resulting client is remembered

#### Scenario: A navigation to a network path
- **WHEN** a navigation to `/cleanup`, `/cleanup/`, `/cleanup?next=%2F` or `/cleanup/?a=1` passes the worker of build `b1`, whose `network` lists `/cleanup`
- **THEN** the worker does not answer it, nothing is fetched by the worker and no client is remembered (`browser/test/workerCache.test.mjs`: `a path of the network list is left to the browser, in both slash forms and with any query`)

### Requirement: The built-in worker serves only listed files
A same-origin `GET` without query, without `Range` and with the cache mode
`default` SHALL be answered from the cache (the network when missing) when
its path is in `buildFiles`
or `publicFiles`, or in `runtimeFiles` and its client is a remembered
client of this build. Every other request SHALL NOT be answered by the
worker.

#### Scenario: Page of this build
- **WHEN** a navigation's answer names build `b1` and that page requests `/_templstack/runtime-HASH/runtime.js` from the `b1` worker
- **THEN** the module comes from the cache

#### Scenario: Page of a newer build
- **WHEN** after a deploy the `b1` worker passes a navigation whose answer names `b2`, and that page requests `/_templstack/runtime-HASH/runtime.js`
- **THEN** the worker does not answer and the module comes from the network

#### Scenario: Plain path
- **WHEN** page code requests `/_templstack/runtime.js` from the `b1` worker
- **THEN** the worker does not answer it

#### Scenario: Runtime request
- **WHEN** a page posts a procedure call, a shard request or a stream read, or fetches a page with `X-Templstack-Navigate: 1`
- **THEN** the worker does not answer it

#### Scenario: Fresh copy asked for
- **WHEN** page code fetches a listed public file with `cache: "no-cache"`
- **THEN** the worker does not answer it

#### Scenario: Range request
- **WHEN** a request for a listed public file carries `Range: bytes=0-9`
- **THEN** the worker does not answer it

### Requirement: Removal by deploy
Without the wrapper, `ui.Assets()` SHALL answer
`/_templstack/serviceWorker.js` with a worker that skips waiting on install
and, on activate, deletes every cache of the origin and unregisters its
registration, with the served worker's headers; and
`/_templstack/serviceWorkerBuild.js` with 404.

#### Scenario: Wrapper removed
- **WHEN** a browser holds the worker of a previous deploy and the new program serves `Handler()` without the wrapper
- **THEN** at the next page load the registration is gone and the origin has no caches

### Requirement: Development mode
With `TEMPLSTACK_DEV=1` the built-in worker SHALL NOT be announced and the
wrapper SHALL pass `/_templstack/serviceWorker.js` on, so the removing
worker is served; an author's worker SHALL be announced and served.

#### Scenario: Production worker on a reused port
- **WHEN** a worker registered by a production run on `localhost:8080` meets a development run of the built-in level on the same port
- **THEN** the next page load replaces it with the removing worker, which unregisters

#### Scenario: Author's worker in development
- **WHEN** an author's worker is wrapped and the page is rendered with `TEMPLSTACK_DEV=1`
- **THEN** the page announces the worker and the build module's lists are empty

### Requirement: No worker on an origin that is not secure
The browser runtime SHALL skip the worker's registration, without an error,
when the page's browser offers no service workers, as on a plain HTTP origin
other than `localhost`.

#### Scenario: Page on plain HTTP
- **WHEN** a page announcing the worker boots in a context without `navigator.serviceWorker`
- **THEN** no registration is attempted and nothing is reported

### Requirement: Runtime files at the URLs pages load
The URLs of `runtimeFiles` and the keys of `integrity` for the runtime's
files SHALL be those in the runtime directory,
`/_templstack/runtime-HASH/NAME`, the URLs that pages rendered with
`ui.Scripts()` load them from; the plain paths SHALL NOT be listed.

#### Scenario: URLs the page loads
- **WHEN** a page under the worker is rendered
- **THEN** its script element's `src` is one of the `runtimeFiles`

#### Scenario: No plain path listed
- **WHEN** the build module is requested outside development mode
- **THEN** no entry of `runtimeFiles` is `/_templstack/runtime.js` or another plain path

#### Scenario: Preloaded modules
- **WHEN** a page under the worker of its build is loaded
- **THEN** every preload link's URL is one of the `runtimeFiles`, and the worker answers it from its cache

### Requirement: Messages from the page to the own worker
A handler SHALL be able to send a string to the application's own worker
(`ui.Worker{Source}`) with `ui.PostToWorker`, which the worker receives
as the `data` of a `message` event. The built-in worker SHALL ignore such
messages.

#### Scenario: Worker answers
- **WHEN** a page's handler calls `ui.PostToWorker("ping")` and the own worker answers each `message` with a broadcast of `pong:` and the data
- **THEN** the page hears `pong:ping`

### Requirement: The wrapper's own files refuse another host in development
`ServiceWorker` answers `serviceWorker.js` (the author's `Source`) and
`serviceWorkerBuild.js` itself, before the handler it wraps. In development mode
it SHALL run the host check `Assets` runs for every file below `AssetsPath` for
these two files too, so a page of another site under a name that resolves to the
development server (DNS rebinding) reads neither the author's worker nor the build
identity: `403` for a host name that is not local, `200` for a local host.

#### Scenario: A rebinding host
- **WHEN** `/_templstack/serviceWorker.js` and `/_templstack/serviceWorkerBuild.js` are requested in development with the host `rebind.example:8080`, then with a local host
- **THEN** the first two answers are `403` and hold neither the build nor the worker's source, and the second two are `200` (`ui` `TestServiceWorkerRefusesDevHost`)

### Requirement: The built-in worker leaves network paths to the browser
`ui.Worker.Network` SHALL list the paths of the few pages whose answers reset
the site (a page answering with `Clear-Site-Data`, a sign-out that clears
storage), each an exact path, no pattern. The built-in worker SHALL NOT call
`respondWith` for a `GET` request, a navigation or any other, whose path is
listed, so the browser makes the request as without a worker, whatever the
query and in both slash forms of the path (`/cleanup` and `/cleanup/`); a
path that is only a prefix of a listed one, or longer, or another, SHALL be
answered as any other. The worker SHALL match the path decoded
(`decodeURIComponent`, `%2F` too), as the server reads it, since a `ServeMux`
serves `/clean%75p` as `/cleanup`; a path with a malformed escape SHALL match
nothing. The browser's navigation preload of a listed page goes unused, so the
wrapper (`ServiceWorker`, also of a route tree, in production and in
development mode) SHALL answer a `GET` or `HEAD` request carrying
`Service-Worker-Navigation-Preload` to a listed path, in either slash form,
with any query and by the decoded path, with `204`, no body, `Cache-Control:
no-store` and `Vary: Service-Worker-Navigation-Preload`, without calling the
application, so that the page runs once, for the browser's own request; the
same request to any other path, any other method and the browser's own request
to a listed path SHALL reach the application. An author's worker reads the
list as `network` of the build module and keeps to the same rule. A page whose
answer carries `Clear-Site-Data: "storage"` SHALL therefore finish loading in
a tab the built-in worker controls, run once, and the worker be gone after it.

#### Scenario: Both slash forms and any query
- **WHEN** the worker of build `b1`, with `network` listing `/cleanup` and `/account/sign-out`, gets a navigation and a `GET` of a client of this build for `/cleanup`, `/cleanup/`, `/cleanup?next=%2F` and `/cleanup/?a=1`, and a navigation to `/account/sign-out/`
- **THEN** none is answered by the worker, and the worker fetches nothing (`browser/test/workerCache.test.mjs`: `a path of the network list is left to the browser, in both slash forms and with any query`)

#### Scenario: Exact paths only
- **WHEN** the same worker gets navigations to `/cleanup/more`, `/cleanups`, `/account` and `/`
- **THEN** each is answered by the worker, from the network (`browser/test/workerCache.test.mjs`: `a path of the network list is left to the browser, in both slash forms and with any query`)

#### Scenario: A decoded path
- **WHEN** the same worker gets navigations to `/clean%75p`, `/cleanup%2F`, `/%63leanup/` and `/account%2Fsign-out`, and to `/clean%zzup` and `/cleanup%zz`
- **THEN** the first four are left to the browser, and the last two, whose escapes are malformed, are answered by the worker (`browser/test/workerCache.test.mjs`: `a path of the network list is matched decoded, as the server reads it`)

#### Scenario: The preload of a listed page
- **WHEN** a wrapper with `Network: ["/cleanup"]` gets `GET` and `HEAD` requests carrying `Service-Worker-Navigation-Preload: true` for `/cleanup`, `/cleanup/`, `/cleanup?token=1`, `/clean%75p` and `/cleanup%2F`, in production and in development mode
- **THEN** each answer is `204` with an empty body, `Cache-Control: no-store` and `Vary: Service-Worker-Navigation-Preload`, and the application ran for none (`ui` `TestServiceWorkerNetworkPreload`)

#### Scenario: What still reaches the application
- **WHEN** the same wrapper gets `GET /cleanup` without the header, `GET /` and `GET /cleanup/more` with it, and `POST /cleanup` with it
- **THEN** the application runs once for each (`ui` `TestServiceWorkerNetworkPreload`)

#### Scenario: A route tree's wrapper
- **WHEN** a route tree's `ServiceWorker` has `Network: ["/t/plain"]` and gets the preload for `/t/plain`, `/t/plain/` and `/t/plain?token=1`, then `/t/plain` without the header and `/t/scripts` with it, in production and in development mode
- **THEN** the three preloads are answered `204` without the tree's handler, and the other two reach it once each (`ui/internal/treetest` `TestTreeServiceWorkerNetworkPreload`)

#### Scenario: A page that clears the site
- **WHEN** headless Chrome loads `/`, where the built-in worker with `Network: ["/cleanup"]` installs and takes control of the reloaded page, and that page navigates to `/cleanup`, which the server redirects to `/cleanup/`, answered with `Clear-Site-Data: "cache", "storage"`
- **THEN** the page at `/cleanup/` loads and shows its text, its handler ran once, and no registration is left (`browser/e2e` `TestServiceWorkerLeavesNetworkPages`)

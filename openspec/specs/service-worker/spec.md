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
Each entry of `Worker.PublicFiles` SHALL be a clean absolute path of
letters, digits, `/` and `-._~!$&'()*+,;=:@` (the characters a URL path
carries unescaped, so no query or fragment), without a leading `//` and not
below `/_templstack/`; `ServiceWorker` SHALL panic naming the first entry
that is not. `Source` SHALL be valid UTF-8.

#### Scenario: Framework path listed
- **WHEN** `PublicFiles` holds `/_templstack/runtime.js`
- **THEN** `ServiceWorker` panics with a message naming `/_templstack/runtime.js`

#### Scenario: Unclean path listed
- **WHEN** `PublicFiles` holds `/a/../icon.svg` or `icon.svg`
- **THEN** `ServiceWorker` panics naming the entry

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
`runtimeFiles` (the embedded modules, sorted) and `integrity` (`sha256-`
and the base64 SHA-256 by URL), nothing of another tree.

#### Scenario: Lists of a program with a stylesheet
- **WHEN** the program has a stylesheet and `PublicFiles: ["/icon.svg"]`
- **THEN** `buildFiles` is `["/_templstack/styles-HASH.css", "/_templstack/runtime-HASH/exprs-X.js", "/_templstack/runtime-HASH/pages-Y.js"]`, `publicFiles` is `["/icon.svg"]`, `runtimeFiles` holds `/_templstack/runtime-HASH/runtime.js` and no `exprs` or `pages` file, and `integrity["/_templstack/runtime-HASH/runtime.js"]` matches the served `runtime.js`

#### Scenario: Wrapper of one tree
- **WHEN** `lan.ServiceWorker(lan.Handler(), ui.Worker{})` serves the build module
- **THEN** `integrity` of `exprs.js` and `pages.js` matches what `lan.Handler()` serves, and no hash of `web`'s files appears

#### Scenario: Page of an older build during a deploy
- **WHEN** a page of build `b1` boots through the `b1` worker after the server moved to `b2`
- **THEN** it gets `b1`'s `exprs.js` from the cache, as before this change

#### Scenario: New build, new names
- **WHEN** a table is registered and the build module is served again
- **THEN** it lists the new `exprs-X.js` with its integrity, and not the old name

### Requirement: The build module in development
In development mode the three lists of the build module SHALL be empty,
`integrity` SHALL be empty and `version` SHALL still be the current build.

#### Scenario: Development mode
- **WHEN** the build module is requested with `TEMPLSTACK_DEV=1`
- **THEN** `version` is the current build and `buildFiles`, `publicFiles`, `runtimeFiles` are empty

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

#### Scenario: Navigation
- **WHEN** a navigation passes the worker of build `b1` and the page answers with `X-Templstack-Page: b1`
- **THEN** the answer is the network's and its resulting client is remembered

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

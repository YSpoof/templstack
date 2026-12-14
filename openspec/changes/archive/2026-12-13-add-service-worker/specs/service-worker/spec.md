# Spec Delta

## Purpose

Lets an application add a service worker with one Go call: a built-in
worker that caches the framework's files of the current build and the
application's listed static files, or the author's own worker fed with the
build's file lists; and removes it again with a deploy.

## ADDED Requirements

### Requirement: The wrapper switches the worker on
`ui.ServiceWorker(next, ui.Worker{...})` SHALL return a handler that answers
`/_templstack/serviceWorker.js` and `/_templstack/serviceWorkerBuild.js`
itself and passes every other request to `next`. Pages rendered under it
SHALL announce the worker on the framework's script element
(`data-templstack-worker`) when it is registered in the current mode; pages
rendered without it SHALL NOT.

#### Scenario: Built-in worker
- **WHEN** `ui.ServiceWorker(Handler(), ui.Worker{})` serves `GET /_templstack/serviceWorker.js`
- **THEN** the answer is the built-in worker, status 200

#### Scenario: Page announces the worker
- **WHEN** a page is rendered through that handler outside development mode
- **THEN** its script element carries `data-templstack-worker`

#### Scenario: No wrapper, no announcement
- **WHEN** a page is rendered by `Handler()` alone
- **THEN** its script element carries no `data-templstack-worker`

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
headers but `Service-Worker-Allowed`, and SHALL export `version` (the
current build), `buildFiles` (the fingerprinted stylesheet's URL when the
program has one), `publicFiles` (`Worker.PublicFiles` in order),
`runtimeFiles` (every embedded runtime module, `exprs.js` and `pages.js`,
sorted) and `integrity` (`sha256-` and the base64 SHA-256 of the served
content, by URL of `buildFiles` and `runtimeFiles`).

#### Scenario: Lists of a program with a stylesheet
- **WHEN** the program has a stylesheet and `PublicFiles: ["/icon.svg"]`
- **THEN** `buildFiles` is `["/_templstack/styles-HASH.css"]`, `publicFiles` is `["/icon.svg"]`, `runtimeFiles` holds `/_templstack/runtime.js` and `/_templstack/exprs.js`, and `integrity["/_templstack/runtime.js"]` matches the served `runtime.js`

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
- **THEN** the cache `templstack-b1` holds `/_templstack/runtime.js` and every listed public file, and the worker skips waiting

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
- **WHEN** a navigation's answer names build `b1` and that page requests `/_templstack/runtime.js` from the `b1` worker
- **THEN** the module comes from the cache

#### Scenario: Page of a newer build
- **WHEN** after a deploy the `b1` worker passes a navigation whose answer names `b2`, and that page requests `/_templstack/runtime.js`
- **THEN** the worker does not answer and the module comes from the network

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

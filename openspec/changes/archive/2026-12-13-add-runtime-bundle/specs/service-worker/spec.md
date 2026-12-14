# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: The build module
`/_templstack/serviceWorkerBuild.js` SHALL be served with the worker's
headers but `Service-Worker-Allowed`, and SHALL export `version` (the
current build), `buildFiles` (the fingerprinted stylesheet's URL when the
program has one), `publicFiles` (`Worker.PublicFiles` in order),
`runtimeFiles` (every embedded runtime module, `exprs.js` and `pages.js` of
the wrapper's tree, sorted) and `integrity` (`sha256-` and the base64
SHA-256 of their content, by URL), and nothing of another tree.

#### Scenario: Lists of a program with a stylesheet
- **WHEN** the program has a stylesheet and `PublicFiles: ["/icon.svg"]`
- **THEN** `buildFiles` is `["/_templstack/styles-HASH.css"]`, `publicFiles` is `["/icon.svg"]`, `runtimeFiles` holds `/_templstack/runtime-HASH/runtime.js` and `/_templstack/runtime-HASH/exprs.js`, and `integrity["/_templstack/runtime-HASH/runtime.js"]` matches the served `runtime.js`

#### Scenario: Wrapper of one tree
- **WHEN** `lan.ServiceWorker(lan.Handler(), ui.Worker{})` serves the build module
- **THEN** `integrity` of `exprs.js` and `pages.js` matches what `lan.Handler()` serves, and no hash of `web`'s files appears

#### Scenario: Page of an older build during a deploy
- **WHEN** a page of build `b1` boots through the `b1` worker after the server moved to `b2`
- **THEN** it gets `b1`'s `exprs.js` from the cache, as before this change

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

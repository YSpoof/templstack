## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: The built-in worker leaves network paths to the browser
`ui.Worker.Network` SHALL list the paths of the few pages whose answers reset
the site (a page answering with `Clear-Site-Data`, a sign-out that clears
storage), each an exact path, no pattern. The built-in worker SHALL NOT call
`respondWith` for a `GET` request, a navigation or any other, whose path is
listed, so the browser makes the request as without a worker, whatever the
query and in both slash forms of the path (`/cleanup` and `/cleanup/`); a
path that is only a prefix of a listed one, or longer, or another, SHALL be
answered as any other. An author's worker reads the list as `network` of the
build module and keeps to the same rule. A page whose answer carries
`Clear-Site-Data: "storage"` SHALL therefore finish loading in a tab the
built-in worker controls, and the worker be gone after it.

#### Scenario: Both slash forms and any query
- **WHEN** the worker of build `b1`, with `network` listing `/cleanup` and `/account/sign-out`, gets a navigation and a `GET` of a client of this build for `/cleanup`, `/cleanup/`, `/cleanup?next=%2F` and `/cleanup/?a=1`, and a navigation to `/account/sign-out/`
- **THEN** none is answered by the worker, and the worker fetches nothing (`browser/test/workerCache.test.mjs`: `a path of the network list is left to the browser, in both slash forms and with any query`)

#### Scenario: Exact paths only
- **WHEN** the same worker gets navigations to `/cleanup/more`, `/cleanups`, `/account` and `/`
- **THEN** each is answered by the worker, from the network (`browser/test/workerCache.test.mjs`: `a path of the network list is left to the browser, in both slash forms and with any query`)

#### Scenario: A page that clears the site
- **WHEN** headless Chrome loads `/`, where the built-in worker with `Network: ["/cleanup"]` installs and takes control of the reloaded page, and that page navigates to `/cleanup`, which the server redirects to `/cleanup/`, answered with `Clear-Site-Data: "cache", "storage"`
- **THEN** the page at `/cleanup/` loads and shows its text, and no registration is left (`browser/e2e` `TestServiceWorkerLeavesNetworkPages`)

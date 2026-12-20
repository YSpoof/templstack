## MODIFIED Requirements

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

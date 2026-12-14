# Spec Delta

## MODIFIED Requirements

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
- **THEN** `buildFiles` is `["/_templstack/styles-HASH.css"]`, `publicFiles` is `["/icon.svg"]`, `runtimeFiles` holds `/_templstack/runtime.js` and `/_templstack/exprs.js`, and `integrity["/_templstack/runtime.js"]` matches the served `runtime.js`

#### Scenario: Wrapper of one tree
- **WHEN** `lan.ServiceWorker(lan.Handler(), ui.Worker{})` serves the build module
- **THEN** `integrity` of `exprs.js` and `pages.js` matches what `lan.Handler()` serves, and no hash of `web`'s files appears

#### Scenario: Page of an older build during a deploy
- **WHEN** a page of build `b1` boots through the `b1` worker after the server moved to `b2`
- **THEN** it gets `b1`'s `exprs.js` from the cache, as before this change

## ADDED Requirements

### Requirement: No worker on an origin that is not secure
The browser runtime SHALL skip the worker's registration, without an error,
when the page's browser offers no service workers, as on a plain HTTP origin
other than `localhost`.

#### Scenario: Page on plain HTTP
- **WHEN** a page announcing the worker boots in a context without `navigator.serviceWorker`
- **THEN** no registration is attempted and nothing is reported

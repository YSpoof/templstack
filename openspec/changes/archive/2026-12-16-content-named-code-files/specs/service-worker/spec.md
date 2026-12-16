## MODIFIED Requirements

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

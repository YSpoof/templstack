## MODIFIED Requirements

### Requirement: Runtime directory named by content
`ui.Assets()` SHALL also serve every runtime module, `exprs.js` and
`pages.js` at `/_templstack/runtime-HASH/NAME`, HASH being 24 hexadecimal
digits over the embedded modules, the same in every mode. A module SHALL be
cached for a year (immutable); `exprs.js` and `pages.js` SHALL be those of
the plain path, `no-cache`; `exprs-X.js` and `pages-X.js` SHALL be those
files when X starts the SHA-256 of the bytes sent, cached like a module,
else 404 with `no-store`.

#### Scenario: Module in the directory
- **WHEN** `/_templstack/runtime-HASH/dom.js` is requested with the current HASH
- **THEN** the answer is the served `dom.js` with the immutable cache header and an ETag

#### Scenario: Expressions in the directory
- **WHEN** `/_templstack/runtime-HASH/exprs.js` is requested
- **THEN** the answer equals that of `/_templstack/exprs.js` through the same handler, with `Cache-Control: no-cache`

#### Scenario: Expressions by their content name
- **WHEN** `/_templstack/runtime-HASH/exprs-X.js` is requested, X naming the handler's `exprs.js`
- **THEN** the answer is that file with the immutable cache header, and the SHA-256 of its decoded body starts with X

#### Scenario: Name of other content
- **WHEN** `exprs-X.js` is requested with an X of an older table, of another tree, in upper case, of 23 or 25 digits, or spelled with a percent-escape
- **THEN** the answer is 404 with `Cache-Control: no-store` and no ETag

#### Scenario: Table registered while requests arrive
- **WHEN** tables are registered while `exprs-X.js` is requested under names read from earlier and later tables
- **THEN** every 200 answer carries the bytes whose SHA-256 starts with the X it was asked for

#### Scenario: Same runtime, new build
- **WHEN** a program is rebuilt with other Go code or another expression table and the same framework version
- **THEN** HASH stays the same and the build value changes

#### Scenario: Development mode
- **WHEN** the same program runs with `TEMPLSTACK_DEV=1`
- **THEN** HASH and the served module bodies equal those of production mode

#### Scenario: Second visit
- **WHEN** a browser loads a page of the program a second time, the runtime and the build unchanged
- **THEN** it sends no request for a runtime module, `exprs.js` or `pages.js`

### Requirement: Preload links for the start-up modules
For a request without `X-Templstack-Navigate: 1`, `ui.Scripts()` SHALL
write before its script element a `modulepreload` link in the runtime
directory per start-up module but `runtime.js` (the static imports of
`runtime.js`, then the navigation module's graph, breadth-first), then one
each for `exprs.js` and `pages.js` under the names the page loads them by.
Each link SHALL carry the render's nonce, if any, and no `crossorigin`.

#### Scenario: Links of a page
- **WHEN** a page with `@ui.Scripts()` is rendered for a request without `X-Templstack-Navigate: 1`
- **THEN** one preload link per module of the start-up graph but `runtime.js` precedes the script element, each in the runtime directory, among them `dom.js` and `navigate.js`, then `exprs-X.js` and `pages-X.js`, and no link to the plain `exprs.js` or `pages.js`

#### Scenario: Modules not preloaded
- **WHEN** the same page is rendered, in any mode
- **THEN** no link names `runtime.js`, `dev.js`, `debug.js`, `workerRegister.js`, `workerCache.js` or `workerRemove.js`

#### Scenario: Nonce
- **WHEN** the page is rendered with a templ nonce
- **THEN** every preload link carries the same `nonce` attribute as the script element

#### Scenario: Strict policy
- **WHEN** the page is served under `script-src 'nonce-N' 'strict-dynamic'`
- **THEN** the browser fetches every preloaded module without a policy violation

#### Scenario: Head digest
- **WHEN** two pages of one build differ only in their preload links' nonces
- **THEN** their head digests are equal

#### Scenario: Preload and import are one request
- **WHEN** a browser with an empty cache loads a page with its preload links
- **THEN** the server gets one request for `exprs-X.js` and one for `pages-X.js`

## ADDED Requirements

### Requirement: Pages name the code files by their content
In a render for a request whose handler serves `exprs.js` and `pages.js` (a
tree's handler, or any handler without trees), the script element SHALL
end with `data-templstack-exprs="exprs-X.js"` and
`data-templstack-pages="pages-Y.js"`, the content names of those files.
Elsewhere it SHALL carry neither, and the links SHALL name the plain files.

#### Scenario: Page of a program
- **WHEN** a page with `@ui.Scripts()` is rendered, in any mode
- **THEN** its script element names the current files by their content, and a navigation answer keeps the attributes and the head digest

#### Scenario: Equal on every page of a build
- **WHEN** two pages of one layout chain whose regions differ are rendered
- **THEN** both carry the same attributes, and their head and frame digests are equal

#### Scenario: Page outside the tree's handler
- **WHEN** a `ui.Page` mounted outside every tree's handler, or a render without a request, writes `@ui.Scripts()`
- **THEN** the script element carries neither attribute and the links name `runtime-HASH/exprs.js` and `runtime-HASH/pages.js`

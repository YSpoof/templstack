# Spec Delta

## MODIFIED Requirements

### Requirement: Browser files
`ui.Assets()` SHALL return an HTTP handler, to be mounted at `/_templstack/`, that
serves the browser runtime and the JavaScript of every reactive expression
compiled into the program. `ui.Scripts()` SHALL be a component that renders
the script element loading them. Responses SHALL carry a validator so
unchanged files are not downloaded again.

#### Scenario: Page loads the runtime
- **WHEN** a page includes `@ui.Scripts()` and the handler is mounted
- **THEN** the browser loads the runtime from the runtime directory and the page becomes interactive

#### Scenario: Unchanged file
- **WHEN** the browser asks again with the validator it received
- **THEN** the response is 304 without a body

#### Scenario: Plain path
- **WHEN** `/_templstack/runtime.js` or another module is requested at its plain path
- **THEN** it is served with the body of the runtime directory, `Cache-Control: no-cache` and an ETag

#### Scenario: Page that loads the plain path
- **WHEN** a page's own script element loads `/_templstack/runtime.js` with the token and build attributes
- **THEN** the runtime starts from the plain path and binds the page, as before this change

## ADDED Requirements

### Requirement: Compressed framework files
A `GET` or `HEAD` of a runtime module, `exprs.js`, `pages.js` or the
stylesheet, at any of their paths, whose `Accept-Encoding` names `gzip` or
`*` with a weight other than 0, SHALL be answered gzip-compressed with
`Content-Encoding: gzip` and the compressed length, when that is shorter
than the file. Its ETag SHALL be the SHA-256 of the compressed bytes. Every
answer of these files SHALL carry `Vary: Accept-Encoding`.

#### Scenario: Browser accepts gzip
- **WHEN** `/_templstack/runtime-HASH/runtime.js` is requested with `Accept-Encoding: gzip, deflate, br`
- **THEN** the body is the served `runtime.js` gzip-compressed, with `Content-Encoding: gzip`, `Vary: Accept-Encoding` and `Content-Length` of the compressed body

#### Scenario: Gzip refused
- **WHEN** the same file is requested with `Accept-Encoding: gzip;q=0` or without the header
- **THEN** the body is the file as is, with `Vary: Accept-Encoding` and no `Content-Encoding`

#### Scenario: ETag of the compressed bytes
- **WHEN** the file is served compressed
- **THEN** its ETag is the quoted hexadecimal SHA-256 of the compressed body, and differs from the uncompressed answer's

#### Scenario: Revalidation of the compressed file
- **WHEN** `/_templstack/runtime.js` is requested with gzip accepted and `If-None-Match` holding the compressed answer's ETag
- **THEN** the answer is 304

#### Scenario: Both validators listed
- **WHEN** the file is requested with `If-None-Match` listing the ETags of both answers, once with gzip accepted and once without
- **THEN** both answers are 304

#### Scenario: Validator of the other encoding
- **WHEN** the file is requested without gzip and `If-None-Match` holds only the compressed answer's ETag
- **THEN** the answer is 200 with the file as is

#### Scenario: HEAD
- **WHEN** the file is requested with `HEAD` and gzip accepted
- **THEN** the headers are those of the compressed `GET`, without a body

#### Scenario: Range
- **WHEN** the file is requested with gzip accepted and `Range: bytes=0-9`
- **THEN** the answer is 206 with the first ten bytes of the compressed body

#### Scenario: Tiny file
- **WHEN** `pages.js` is `export default null;` and is requested with gzip accepted
- **THEN** it is sent uncompressed, as gzip would make it longer

#### Scenario: Stylesheet
- **WHEN** `/_templstack/styles-HASH.css` is requested with gzip accepted
- **THEN** it is sent gzip-compressed with the immutable cache header

#### Scenario: Worker files
- **WHEN** `/_templstack/serviceWorker.js` or `/_templstack/serviceWorkerBuild.js` is requested with gzip accepted
- **THEN** it is sent uncompressed, as before this change

### Requirement: Runtime directory named by content
`ui.Assets()` SHALL also serve every runtime module, `exprs.js` and
`pages.js` at `/_templstack/runtime-HASH/NAME`, HASH being 24 hexadecimal
digits of a SHA-256 over the names and contents of the embedded modules,
the same in every mode. There a module SHALL carry
`Cache-Control: public, max-age=31536000, immutable`; `exprs.js` and
`pages.js` SHALL be those of the plain path, with `no-cache`.

#### Scenario: Module in the directory
- **WHEN** `/_templstack/runtime-HASH/dom.js` is requested with the current HASH
- **THEN** the answer is the served `dom.js` with the immutable cache header and an ETag

#### Scenario: Expressions in the directory
- **WHEN** `/_templstack/runtime-HASH/exprs.js` is requested
- **THEN** the answer equals that of `/_templstack/exprs.js` through the same handler, with `Cache-Control: no-cache`

#### Scenario: Same runtime, new build
- **WHEN** a program is rebuilt with other Go code or another expression table and the same framework version
- **THEN** HASH stays the same and the build value changes

#### Scenario: Development mode
- **WHEN** the same program runs with `TEMPLSTACK_DEV=1`
- **THEN** HASH and the served module bodies equal those of production mode

#### Scenario: Second visit
- **WHEN** a browser loads a page of the program a second time, the runtime unchanged
- **THEN** it sends no request for a runtime module, and at most one each for `exprs.js` and `pages.js`

### Requirement: Missing hashed names are never cached
A request below `/_templstack/` that names another runtime HASH, a deeper
path or an unknown name in the runtime directory, or a stylesheet hash that
is not the current one, SHALL be answered 404 with `Cache-Control:
no-store`, so no cache keeps the 404 of a name a newer server will serve.

#### Scenario: Old or future runtime
- **WHEN** a request names a HASH that is not the current runtime's
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: Unknown name in the directory
- **WHEN** `/_templstack/runtime-HASH/none.js` or `/_templstack/runtime-HASH/a/dom.js` is requested with the current HASH
- **THEN** the answer is 404 with `Cache-Control: no-store`

#### Scenario: Old stylesheet
- **WHEN** a request names a stylesheet hash that is not the current one
- **THEN** the answer is 404 with `Cache-Control: no-store`

### Requirement: The script element names the runtime directory
The script element of `ui.Scripts()` SHALL load
`/_templstack/runtime-HASH/runtime.js`, with the current HASH, in every mode.
Its other attributes SHALL stay as they are.

#### Scenario: Script element
- **WHEN** a page with `@ui.Scripts()` is rendered
- **THEN** its script element starts with `<script type="module" src="/_templstack/runtime-HASH/runtime.js"`

#### Scenario: Token found
- **WHEN** the runtime loaded from the directory starts on a page with a token
- **THEN** it reads the token from its own script element and binds the page

#### Scenario: Runtime of another version missing
- **WHEN** a page's script element names a HASH the server does not serve, and its runtime cannot load
- **THEN** the page stays plain HTML, its links load documents, and the next document load gets the served runtime

### Requirement: Preload links for the start-up modules
`ui.Scripts()` SHALL write, before its script element, one `<link
rel="modulepreload" href="URL">` in the runtime directory for each module
other than `runtime.js` of the start-up graph: the modules `runtime.js`
imports statically, directly or not, then `exprs.js`, `pages.js` and the
static graph of the navigation module, breadth-first. Each link SHALL carry
the render's nonce when it has one, and no `crossorigin` attribute.

#### Scenario: Links of a page
- **WHEN** a page with `@ui.Scripts()` is rendered
- **THEN** one preload link per module of the start-up graph but `runtime.js` precedes the script element, each in the runtime directory, among them `dom.js`, `exprs.js`, `pages.js` and `navigate.js`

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

### Requirement: Preload list follows the import graph
The preload list SHALL be computed once from the import and
re-export statements of the embedded modules, ignoring comments, starting
at `runtime.js` and the modules its start-up imports by name. Outside
development mode and without a service worker, a page SHALL request at
start exactly `runtime.js` and the preloaded modules.

#### Scenario: Module added to the graph
- **WHEN** a framework change adds a static import of a new embedded module to `bind.js`
- **THEN** the new module appears in the preload links without another change

#### Scenario: Import in a comment
- **WHEN** a module holds the comment line `// import { x } from "./ghost.js";`
- **THEN** no link names `ghost.js`

#### Scenario: Loaded equals preloaded
- **WHEN** a page is loaded in a browser outside development mode and without a service worker
- **THEN** the modules it requests at start are `runtime.js` and the preloaded ones, none more and none fewer

#### Scenario: Development mode or a worker
- **WHEN** the page is in development mode or under a service worker
- **THEN** it also loads `dev.js` or `workerRegister.js`, which are not preloaded

## MODIFIED Requirements

### Requirement: Content types
The `Content-Type` SHALL come from a fixed table of extensions in the
framework, the same on every host and never read from the host's own types,
and be `application/octet-stream` for any other, an extension the host
registers included; the content SHALL never be sniffed, and every answer
SHALL carry `X-Content-Type-Options: nosniff`. A `.md` file SHALL be sent as
`text/markdown; charset=utf-8` and a `.csv` file as `text/csv;
charset=utf-8`. A `.html` or `.htm` file SHALL be sent as `text/plain;
charset=utf-8`. An `.svg` or `.xml` file SHALL carry a policy that runs no
script ("SVG and XML files run no script as a document").

#### Scenario: Known and unknown extensions
- **WHEN** the set serves `app.js`, `logo.png`, `page.html` and `data.bin`
- **THEN** their types are `text/javascript; charset=utf-8`, `image/png`, `text/plain; charset=utf-8` and `application/octet-stream`

#### Scenario: The same on every host
- **WHEN** the host registers `.zzhost` as `text/x-zzhost` and the set serves `notes.md`, `rows.csv`, `a.txt`, `a.json`, `app.webmanifest`, `a.wasm`, `a.js.map`, `a.svg`, `a.avif`, `a.webp`, `a.woff2`, `favicon.ico`, `a.xml`, `a.pdf`, `LICENSE` and `a.zzhost`
- **THEN** their types are `text/markdown; charset=utf-8`, `text/csv; charset=utf-8`, `text/plain; charset=utf-8`, `application/json`, `application/manifest+json`, `application/wasm`, `application/json`, `image/svg+xml`, `image/avif`, `image/webp`, `font/woff2`, `image/x-icon`, `application/xml`, `application/pdf`, `application/octet-stream` and `application/octet-stream`, each with `nosniff` (`ui` `TestFilesContentTypesFixed`)

## ADDED Requirements

### Requirement: A query names no version
A plain address (`PATH + name`) with a query, `?v=1` or `?v=` and a hash,
SHALL be answered as without it, with `Cache-Control: no-cache`: a query
SHALL NOT make the answer immutable, so a wrong or stale value never pins a
file in a cache. A hashed address SHALL keep its answer with any query.

#### Scenario: A query on a plain address
- **WHEN** a request asks `/static/app.js?v=1` or `/static/img/logo.png?v=` and 24 `a`
- **THEN** each answers 200 with `Cache-Control: no-cache`

#### Scenario: A query on a hashed address
- **WHEN** a request asks `URL("app.js") + "?v=1"`
- **THEN** it answers 200 with `Cache-Control: public, max-age=31536000, immutable` (`ui` `TestFilesQueryNoVersion`)

### Requirement: A set behind an application's host rule
A set SHALL be an `http.Handler` that an application's host rule goes around,
as around the mux that holds it: a request the rule refuses SHALL never reach
the set.

#### Scenario: ui.HostsFunc around a mux with a set
- **WHEN** `ui.HostsFunc` allows `console.lan:8081` only, around a mux that holds `ui.Files("/static/", files)`, and `/static/app.js` is asked with that host, with `evil.example:8081` and with no host
- **THEN** the answers are 200, 403 and 403 (`ui` `TestFilesBehindHostRule`)

### Requirement: SVG and XML files run no script as a document
Every answer for a file of the types `image/svg+xml` and `application/xml`,
that is every `.svg` and `.xml` file in any letter case, SHALL carry
`Content-Security-Policy: script-src 'none'`, on GET, HEAD, 304, range and
gzip answers, at the hashed and the plain address, in production and
development mode, whether the file is held in memory or streamed. The set
SHALL add it beside a `Content-Security-Policy` the application already set
on the response, never replace it. No other type SHALL carry it, HTML sent as
text/plain included. An image, a CSS `url(...)` and the `<use href>` of a
sprite SHALL work as before.

#### Scenario: Every kind of answer
- **WHEN** a request asks `icons.svg`, `img/DOC.SVG`, `feed.xml` or the streamed `big.svg` by its plain and its hashed address, as GET, GET with `Accept-Encoding: gzip`, HEAD, GET with the ETag in `If-None-Match` and GET with `Range: bytes=0-3`, in production and development mode
- **THEN** the answer holds exactly the one value `script-src 'none'`, with status 200, 304 for the ETag, 206 for the range; where development mode gives a streamed file no ETag the revalidating request answers 200 (`ui` `TestFilesNoScriptDocuments`)

#### Scenario: Other types
- **WHEN** a request asks `logo.png`, `app.js`, `app.css`, `data.json`, `notes.md`, `page.html` or `site.webmanifest`
- **THEN** the answer is 200 and carries no `Content-Security-Policy` (`TestFilesNoScriptDocuments`)

#### Scenario: Beside the application's policy
- **WHEN** an application sets `Content-Security-Policy: default-src 'self'` before the set serves, and a request asks `icons.svg` by its hashed address, `/static/feed.xml`, `logo.png` or `/static/app.js`
- **THEN** the answers hold both values for the first two and the application's alone for the others (`ui` `TestFilesNoScriptBesideApplicationPolicy`)

#### Scenario: The browser's side
- **WHEN** headless Chrome loads a page with a sprite as `<img>`, a CSS background and a `<use>`, and an SVG with a `<script>` and an `onload` handler in an `<object>`, an `<embed>` and an `<iframe>`, opens that SVG and an XML file with an XHTML script directly, and loads the same files served without the policy
- **THEN** the sprite draws in all three, the active SVG and the XML file run no script in any place, and the files without the policy do (`examples/files` `TestFilesNoScriptInTheBrowser`: written, not run when this change was written)

## MODIFIED Requirements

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

#### Scenario: Answers that carry no file
- **WHEN** a request asks a missing `.svg` or `.xml` (also `HEAD`), another hash, another spelling of a name, a path outside the set, a directory or the set's path, or posts, puts or deletes an SVG, in production and development mode
- **THEN** the answers are 404 or 405 without a `Content-Security-Policy` (`ui` `TestFilesNoScriptOtherAnswers`)

#### Scenario: A range the file cannot satisfy
- **WHEN** a request asks a range past the end of a held SVG, a held XML file or a streamed SVG, or of an image
- **THEN** the 416 carries `script-src 'none'` for the first three and none for the image (`ui` `TestFilesNoScriptOtherAnswers`)

#### Scenario: Names that only look like documents
- **WHEN** the set serves `a.svgz`, `a.xhtml`, `a.xsl`, `a.rdf`, `a.mht`, `a.svg.bak`, `a.svg.`, `svg`, `a.svg.html`, `a.xml.txt`, `a.html.svg`, `a.xml.svg`, `a.SvG`, `a.XML`, `a.svg.xml` and `dir/.hidden`
- **THEN** each is typed by its last extension (`application/octet-stream` for the first eight, `text/plain; charset=utf-8` for the next two, SVG or XML for the next five) with `nosniff`, only the last five carry the policy, and the dot file answers 404 (`ui` `TestFilesDocumentLookalikes`)

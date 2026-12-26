# application-files Specification

## Purpose

Lets an application serve its own public files (scripts, stylesheets,
images, fonts, audio) under a path of its choice with a content
fingerprint and long caching, and gives their addresses to templates and
to the service worker.

## Requirements

### Requirement: A set of files at a path
`ui.Files(path, fsys)` SHALL return a file set mounted at `path`, which
SHALL start and end with `/`, not be `/` alone, be in its canonical
spelling with no character that needs a percent-escape, and not lie under
the framework's own path `/_templstack/`. Any other `path` SHALL panic with
a message that names it.

#### Scenario: Valid path
- **WHEN** a program calls `ui.Files("/static/", fsys)`
- **THEN** it gets a set and nothing panics

#### Scenario: Invalid paths
- **WHEN** a program calls `ui.Files` with `/`, `static/`, `/static`, `/a//b/`, `/a/../b/`, `/my files/` or `/_templstack/x/`
- **THEN** the call panics with a message that holds the path

### Requirement: Fingerprinted address
Outside development mode, `URL(name)` SHALL return `PATH + HASH + "/" + E`,
where HASH is the set's hash and E is `name` with every byte
percent-escaped in upper case except ASCII letters, digits and
`-._~!$&'()*+,;=:@[]/`: the spelling browsers give a relative reference.
One hash SHALL serve the whole set, so a relative address between two
files of the set resolves to the other file's fingerprinted address.

#### Scenario: Module and relative import
- **WHEN** the set holds `app.js` and `util.js` and a page writes `URL("app.js")`
- **THEN** the address is `/static/HASH/app.js` and `./util.js` resolved against it is `/static/HASH/util.js`, which answers 200

#### Scenario: Escaped names
- **WHEN** the set holds `image (1).png`, `x[1].js` and `é.css`
- **THEN** `URL` returns `/static/HASH/image%20(1).png`, `/static/HASH/x[1].js` and `/static/HASH/%C3%A9.css`, and each answers 200

#### Scenario: Reference from a stylesheet
- **WHEN** a stylesheet of the set holds `url("image (1).png")` and a browser loads it
- **THEN** the browser requests the address `URL("image (1).png")` gives, which answers 200

### Requirement: The set's hash
HASH SHALL be 24 lowercase hexadecimal digits: the first 12 bytes of a
SHA-256 over the name and ETag of every file the set serves, in name
order, each ETag the SHA-256 of the file's content. The files SHALL be read
once, at the first `URL` call or request, each in one streamed pass, so a
large file is never held whole in memory for hashing.

#### Scenario: Content changes the hash
- **WHEN** one file's content or one file's name differs between two sets
- **THEN** their hashes differ

#### Scenario: Equal content, equal hash
- **WHEN** two sets at the same path hold the same names with the same content
- **THEN** their addresses are equal

### Requirement: Names an address refuses
`URL(name)` SHALL panic, with a message naming the set's path and `name`,
when `name` is empty, absolute, has an empty, `.`, `..` or dot-starting
segment, holds `%`, `\`, `^`, `` ` ``, `{`, `|`, `}`, a control character
or invalid UTF-8, starts with a segment of 24 lowercase hexadecimal digits,
or names no regular file of the set. A page whose render calls it so SHALL
fail as a render failure: logged, answered 500, the name not in the page.

#### Scenario: Missing file in a page
- **WHEN** a page's template writes `URL("missing.js")`
- **THEN** the page answers 500 with the error page, and the log holds the set's path and `missing.js`

### Requirement: Fingerprinted answers
A GET or HEAD of `PATH + HASH + "/" + name` with the current HASH and a
served file SHALL answer 200 with `Cache-Control: public, max-age=31536000,
immutable`, an `ETag`, `X-Content-Type-Options: nosniff` and the file's
`Content-Type`. A HEAD SHALL carry no body.

#### Scenario: Current hash
- **WHEN** a browser requests the address `URL("app.js")` returned
- **THEN** the answer is 200 with the immutable Cache-Control, an ETag and nosniff

### Requirement: Another hash answers 404
A request of `PATH + H + "/" + name` where H is 24 lowercase hexadecimal
digits other than the current HASH SHALL answer 404 with `Cache-Control:
no-store`, so no cache keeps the answer of an address a newer server
serves.

#### Scenario: Address of an earlier deploy
- **WHEN** a request names a hash of 24 hexadecimal digits that is not the set's
- **THEN** the answer is 404 with `Cache-Control: no-store`

### Requirement: Plain answers
A GET or HEAD of `PATH + name` for a served file SHALL answer 200 with
`Cache-Control: no-cache`, an `ETag` and `X-Content-Type-Options: nosniff`,
and 304 to a request whose `If-None-Match` holds that ETag.

#### Scenario: Revalidated file
- **WHEN** a request of `/static/app.js` carries the ETag of the previous answer in `If-None-Match`
- **THEN** the answer is 304

### Requirement: Requests refused with 404
The set SHALL answer 404 with `Cache-Control: no-store` to a request
outside its path, for its path alone, for a name that names no regular
file or names it in another letter case, for a name `URL` refuses, and for
a path spelled otherwise than `URL` writes it, as sent on the request line
(an escaped slash, an escape where none is needed or a raw byte where one
is, a lowercase escape).

#### Scenario: Path attacks
- **WHEN** requests name `/static/../go.mod`, `/static/a%2Fb.js`, `/static/a%5Cb.js`, `/static/a%00.js`, `/static/.env`, `/static//app.js`, `/static/app.js/`, `/static/dir/`, `/static/dir`, `/static/APP.js` or `/static/é.css` with raw bytes
- **THEN** each answer is 404 with `Cache-Control: no-store`

### Requirement: Methods
A request with a method other than GET and HEAD inside the set's path
SHALL answer 405 with `Allow: GET, HEAD`.

#### Scenario: POST
- **WHEN** a POST or OPTIONS reaches `/static/app.js`
- **THEN** the answer is 405 with `Allow: GET, HEAD`

### Requirement: Content types
The `Content-Type` SHALL come from a fixed table of extensions in the
framework, the same on every host and never read from the host's own types,
and be `application/octet-stream` for any other, an extension the host
registers included; the content SHALL never be sniffed, and every answer
SHALL carry `X-Content-Type-Options: nosniff`. The extension SHALL count in
any letter case. A `.md` file SHALL be sent as `text/markdown; charset=utf-8`
and a `.csv` file as `text/csv; charset=utf-8`. A `.html` or `.htm` file
SHALL be sent as `text/plain; charset=utf-8`. An `.svg` or `.xml` file SHALL
carry a policy that runs no script ("SVG and XML files run no script as a
document").

A `.ics` file SHALL be sent as `text/calendar; charset=utf-8`, a `.yaml` file
as `application/yaml`, a `.flac` file as `audio/flac` and a `.m4a` file as
`audio/mp4`.

A `.yml` file SHALL be sent as `application/yaml`, a `.vtt` file as
`text/vtt; charset=utf-8`, an `.opus` file as `audio/ogg`, an `.aac` file as
`audio/aac`, a `.mov` file as `video/quicktime` and a `.zip` file as
`application/zip`.

#### Scenario: Known and unknown extensions
- **WHEN** the set serves `app.js`, `logo.png`, `page.html` and `data.bin`
- **THEN** their types are `text/javascript; charset=utf-8`, `image/png`, `text/plain; charset=utf-8` and `application/octet-stream`

#### Scenario: The same on every host
- **WHEN** the host registers `.zzhost` as `text/x-zzhost` and the set serves `notes.md`, `rows.csv`, `a.txt`, `a.json`, `app.webmanifest`, `a.wasm`, `a.js.map`, `a.svg`, `a.avif`, `a.webp`, `a.woff2`, `favicon.ico`, `a.xml`, `a.pdf`, `LICENSE` and `a.zzhost`
- **THEN** their types are `text/markdown; charset=utf-8`, `text/csv; charset=utf-8`, `text/plain; charset=utf-8`, `application/json`, `application/manifest+json`, `application/wasm`, `application/json`, `image/svg+xml`, `image/avif`, `image/webp`, `font/woff2`, `image/x-icon`, `application/xml`, `application/pdf`, `application/octet-stream` and `application/octet-stream`, each with `nosniff` (`ui` `TestFilesContentTypesFixed`)

#### Scenario: Calendars, YAML, FLAC and M4A
- **WHEN** a request that accepts gzip asks the hashed address of `cal.ics`, `conf.yaml`, `song.flac`, `song.m4a`, `SONG.FLAC` or `CAL.ICS`, each of 1000 bytes, and then asks `Range: bytes=0-9` of the audio files
- **THEN** their types are `text/calendar; charset=utf-8`, `application/yaml`, `audio/flac`, `audio/mp4`, `audio/flac` and `text/calendar; charset=utf-8`, each a 200 with `nosniff` and no `Content-Security-Policy`; the calendars and the YAML file are gzip-compressed; the audio files are not, and each range answers 206 with the first ten bytes and `Content-Range: bytes 0-9/1000` (`ui` `TestFilesExtraTypes`)

#### Scenario: Short YAML names, subtitles, further audio, video and archives
- **WHEN** a request that accepts gzip asks the hashed address of `conf.yml`, `subs.vtt`, `voice.opus`, `song.aac`, `clip.mov` or `pack.zip`, each of 1000 bytes, and then asks `Range: bytes=0-9` of the last four
- **THEN** their types are `application/yaml`, `text/vtt; charset=utf-8`, `audio/ogg`, `audio/aac`, `video/quicktime` and `application/zip`, each a 200 with `nosniff` and no `Content-Security-Policy`; the first two are gzip-compressed; the last four are not, and each range answers 206 with the first ten bytes and `Content-Range: bytes 0-9/1000` (`ui` `TestFilesExtraTypes`)

### Requirement: Text files compressed
Files of the text types (scripts, stylesheets, JSON, web manifests, source
maps, SVG, plain text, Markdown, CSV, XML, HTML, WebAssembly, iCalendar, YAML,
WebVTT) of at most 4 MiB SHALL be held in memory and sent gzip-compressed to a
request that accepts gzip when that is shorter, with `Vary: Accept-Encoding`
and the ETag of the bytes sent. Their
compressions SHALL take turns with those of the framework's files: the
program runs at most one of them at a time.

#### Scenario: Gzip
- **WHEN** a request that accepts gzip asks for a large stylesheet of the set
- **THEN** the answer carries `Content-Encoding: gzip`, `Vary: Accept-Encoding` and an ETag other than that of the uncompressed answer

### Requirement: Binary files streamed
Files of other types and larger text files SHALL be sent from the file
system on every request, never read whole into memory and never
compressed, with the ETag of the hash pass, range requests answered with
206, and no `Last-Modified`.

#### Scenario: Range of an audio file
- **WHEN** a request with `Range: bytes=0-9` asks for `song.mp3`
- **THEN** the answer is 206 with the file's first ten bytes

### Requirement: A set that cannot be read
When the hash pass fails (a file it cannot read, a file that does not seek,
a first-level entry named by 24 lowercase hexadecimal digits), every `URL`
call SHALL panic with the error, and every request SHALL answer 500 with
`Cache-Control: no-store`, the error logged once. A named pipe or another
file that is not regular SHALL be skipped without being opened.

#### Scenario: Listing fails
- **WHEN** the file system's listing fails at the first request
- **THEN** that request and the next answer 500, and the error is logged once

### Requirement: Development mode
In development mode (`TEMPLSTACK_DEV=1`), `URL` SHALL return the plain
address, after checking that the name is a regular file of the set; every
200 SHALL carry `Cache-Control: no-cache`; files SHALL be read on every
request with no hash pass, found only as production finds them (by the
exact names of each directory's listing, not below a symbolic link to a
directory); every hashed address SHALL answer 404; a request for a host
name development mode does not serve SHALL get 403.

#### Scenario: Edited file
- **WHEN** a file of a set over the source directory changes while the program runs in development mode
- **THEN** the next request answers the new content

### Requirement: Mounted at another path
In development mode, the first request that reaches a set outside its
path SHALL log one line that names the set's path and the request's path,
so a set mounted at a path other than its own is found.

#### Scenario: Wrong mount
- **WHEN** a set made with `/static/` is mounted at `/assets/` and a request reaches it in development mode
- **THEN** the request answers 404 and one line is logged

### Requirement: Module script of an application file
`ui.Script(src)` SHALL write `<script type="module" src="SRC">` with the
render's nonce when it has one, SRC escaped as an attribute. It SHALL fail
the render, writing nothing, for a `src` that is not a path of the site.
The nonce SHALL NOT change the head digest.

#### Scenario: With a nonce
- **WHEN** the context carries the nonce `N` and a page writes `ui.Script(files.URL("app.js"))`
- **THEN** the element carries `nonce="N"`

#### Scenario: A refused address
- **WHEN** `src` is `javascript:alert(1)`, `//host/a.js` or `https://host/a.js`
- **THEN** the render fails and nothing is written

#### Scenario: Two nonces
- **WHEN** two renders of a page with the same script have different nonces
- **THEN** their head digests are equal

### Requirement: Files that generated browser code names
Generated code that writes `SET.URL("name")` SHALL register each pair at start-up
(`ui/gen` `RegisterFile(id, set, name, at)`), where `at` is the template
position, and the registration SHALL panic, naming `at`, for a file the set does
not have (`app.templ:9:2: ui.Files("/filetest/").URL("missing.png"): no such file
in the set`) and for a name the set refuses (`a segment starts with a dot`), in
production and in development, and for a set still `nil` (`ui/gen: RegisterFile:
at: the set of "logo.png" is nil at package initialization: create it where its
variable is declared (var Static = ui.Files(...)) to name its files in the
browser, or return the URL from a resource`) and for an identity that names
another file (`ui/gen: RegisterFile: at: the identity ID of "app.css" names
another file already: two packages of one name declare sets under one variable
name; rename one`); the same pair registered again SHALL not panic. The server
SHALL write the addresses, as the set's `URL` gives them in production and in
development, into each module of generated code that names files, before the
code runs, `export default ($.files({"ID": "/static/HASH/logo.png"}), VALUE);`:
the expression table `exprs.js`, a view's module, and a guarded package's code
module. A module SHALL list the files its own code names, sorted by identity, and
no other file of the set, and a file only a guarded package's code names SHALL be
in that package's code module and not in `exprs.js`, which any visitor fetches.
A module whose code names no file SHALL be served unchanged, also when a string
of the code holds the text of the call. An identity no package registered SHALL
panic when the module is written: `the generated code names the file ID, which no
package registered: generate every package in one run (templstack generate ./...)`.

#### Scenario: Registration checks the file
- **WHEN** a pair names a missing file, a name with a leading dot, an identity of another file, a set that is `nil`, and the same pair twice
- **THEN** each of the first four panics with its message and the template's position, the last does not (`ui` `TestRegisterFile`)

#### Scenario: The expression table
- **WHEN** two expressions name `logo.png` and `a b/c.webp` and `logo.png`, in production and in development
- **THEN** `exprs.js` writes `$.files` with those two identities and their addresses, `app.css` of the same set not listed, and the address of the name with a space escaped (`ui` `TestFilesInModules`)

#### Scenario: Code that names none, and an unknown identity
- **WHEN** a table's code holds a string with the text of the call, and another table names an identity no package registered
- **THEN** the first is served unchanged and the second panics with `which no package registered` (`ui` `TestFilesInModules`)

#### Scenario: A view's module
- **WHEN** a view's source names a file
- **THEN** its module exports `($.files({"ID": ADDRESS}), SOURCE)` (`ui` `TestFilesInViewModule`)

#### Scenario: A guarded package
- **WHEN** a guarded package's code names one file and the root package's code another
- **THEN** the guarded package's code module holds the first and `exprs.js` the second alone (`ui` `TestFilesOfGuardedCode`)

#### Scenario: The browser's table
- **WHEN** modules call `$.files` and the code calls `$.file`
- **THEN** the identity gives the address registered, a later address of an identity replaces an earlier, and an identity no module registered throws `the file ID is not registered` (`browser/test/exprFiles.test.mjs`)

### Requirement: Generated code that names an unregistered file stops the program at start
A view or an expression table that names a file of a set no package registered
(the code of another program) SHALL stop the program at start-up: `Assets` SHALL
check the registered code when a tree's `Handler` builds its parts and panic,
naming the view's page or the table, the file's identity and `templstack generate
./...`, so no request meets the panic of the module's text. Code registered after
start-up keeps the text's own panic.

#### Scenario: A view and a table
- **WHEN** a view registered for `uiFileTest.Stray` names the file `f11e0000000000aa`, then a table `f11e00aa` names it, and `Assets()` builds
- **THEN** each panics with a message that names the page or the table, the file and `templstack generate ./...`; with them forgotten `Assets()` does not panic (`ui` `TestUnregisteredFileStopsAtStart`)

### Requirement: A handle is registered once
`gen.RegisterHandles` SHALL panic, naming the name, `ui/gen: RegisterHandles: NAME is
registered twice`, when a name is registered again with another variable, so code
outside a package cannot put its own procedure or form in the place of the
package's, which the blocks and views of other packages read through `gen.Handle`.
The same variable registered again SHALL be kept.

#### Scenario: Twice
- **WHEN** a name is registered with a variable, again with the same, and again with another
- **THEN** the second is kept, the third panics with the message above, and `gen.Handle` gives the first (`ui/gen` `TestRegisterHandlesTwice`)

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

#### Scenario: Answers that carry no file
- **WHEN** a request asks a missing `.svg` or `.xml` (also `HEAD`), another hash, another spelling of a name, a path outside the set, a directory or the set's path, or posts, puts or deletes an SVG, in production and development mode
- **THEN** the answers are 404 or 405 without a `Content-Security-Policy` (`ui` `TestFilesNoScriptOtherAnswers`)

#### Scenario: A range the file cannot satisfy
- **WHEN** a request asks a range past the end of a held SVG, a held XML file or a streamed SVG, or of an image
- **THEN** the 416 carries `script-src 'none'` for the first three and none for the image (`ui` `TestFilesNoScriptOtherAnswers`)

#### Scenario: Names that only look like documents
- **WHEN** the set serves `a.svgz`, `a.xhtml`, `a.xsl`, `a.rdf`, `a.mht`, `a.svg.bak`, `a.svg.`, `svg`, `a.svg.html`, `a.xml.txt`, `a.html.svg`, `a.xml.svg`, `a.SvG`, `a.XML`, `a.svg.xml` and `dir/.hidden`
- **THEN** each is typed by its last extension (`application/octet-stream` for the first eight, `text/plain; charset=utf-8` for the next two, SVG or XML for the next five) with `nosniff`, only the last five carry the policy, and the dot file answers 404 (`ui` `TestFilesDocumentLookalikes`)

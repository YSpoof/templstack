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
framework, the same on every host, and be `application/octet-stream` for
any other; the content SHALL never be sniffed, and every answer SHALL carry
`X-Content-Type-Options: nosniff`. A `.html` or `.htm` file SHALL be sent
as `text/plain; charset=utf-8`. An `.svg` or `.xml` file opened as a
document can run script on the site: a set is for files the application
ships, never for uploads.

#### Scenario: Known and unknown extensions
- **WHEN** the set serves `app.js`, `logo.png`, `page.html` and `data.bin`
- **THEN** their types are `text/javascript; charset=utf-8`, `image/png`, `text/plain; charset=utf-8` and `application/octet-stream`

### Requirement: Text files compressed
Files of the text types (scripts, stylesheets, JSON, web manifests, source
maps, SVG, plain text, XML, HTML, WebAssembly) of at most 4 MiB SHALL be
held in memory and sent gzip-compressed to a request that accepts gzip when that is
shorter, with `Vary: Accept-Encoding` and the ETag of the bytes sent.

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

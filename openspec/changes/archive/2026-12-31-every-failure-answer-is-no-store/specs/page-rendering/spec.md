## MODIFIED Requirements

### Requirement: Compressed framework files
A `GET` or `HEAD` of a runtime module, `exprs.js`, `pages.js` or the
stylesheet, at any of their paths, whose `Accept-Encoding` names `gzip` or
`*` with a weight other than 0, SHALL be answered gzip-compressed with
`Content-Encoding: gzip` and the compressed length, when that is shorter
than the file. Its ETag SHALL be the SHA-256 of the compressed bytes. Every
answer of these files SHALL carry `Vary: Accept-Encoding`.

The framework SHALL compress each of its files at most once, when it is
first asked for with gzip, and SHALL run at most one compression at a time
in the whole program; requests for other files not yet compressed wait their
turn, and the compressed bytes and ETags are those of a compression run
alone. The runtime's modules SHALL be served from the program's own embedded
bytes: the program keeps no uncompressed copy of them on the heap, only
their compressed copies.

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

#### Scenario: Every module asked for at once
- **WHEN** every module that has a compressed copy is requested twice with gzip accepted, all requests at the same time, none compressed before
- **THEN** no two compressions run at a time, each module is compressed once, both answers for a module are equal, and each is a 200 whose body decompresses to the module, with the ETag a compression of that module alone gives

#### Scenario: Bytes of a compression run alone
- **WHEN** every module, an empty file, a file of one byte, 100 KiB of noise, a text of 1 MiB and a short text after it are compressed one after another
- **THEN** each compressed copy is byte for byte what a gzip writer of its own writes at the best level, with the SHA-256 of those bytes as its ETag, and a file that this would not shorten has none

#### Scenario: No uncompressed copy kept
- **WHEN** every module has been sent as it is and with gzip accepted, and the start-up import graph has been read
- **THEN** what stays on the heap for the modules is their compressed copies, no copy of their content

#### Scenario: Answers as from bytes held in memory
- **WHEN** each module is requested without gzip with `GET` and `HEAD`, whole, by ranges, with `If-Range`, `If-None-Match` and `If-Match`
- **THEN** status, headers and body are those `http.ServeContent` gives for the module's bytes held in memory, the ETag being the SHA-256 of the embedded file, but that a refused precondition or range carries `Cache-Control: no-store` ("Every failure answer is no-store" of `routing`) (`ui` `TestEmbeddedAssetsAnswerAsHeldBytes`)
